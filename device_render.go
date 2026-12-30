package wmf

import (
	"errors"
	"image/color"
	"math"
)

// RenderBackend plays WMF drawing records onto a RenderDevice
// (SVG / raster / PDF / HTML canvas).
type RenderBackend struct {
	dev          RenderDevice
	own          bool // BeginPage/EndPage owned by this backend
	maxW, maxH   float64
	pageW, pageH float64
	result       []byte
	skipBeginEnd bool // embed into an already-open page
	err          error

	// 剪裁同步状态（P4）：记录上次下发给设备的剪裁指针，便于 RESTOREDC/SAVEDC 后重新同步。
	clipSet     bool
	clipApplied *p4Region
}

// RenderOption configures a RenderBackend.
type RenderOption func(*RenderBackend)

// WithRenderMaxWidth caps output width (device pixels / CSS px for SVG).
func WithRenderMaxWidth(w float64) RenderOption {
	return func(b *RenderBackend) { b.maxW = w }
}

// WithRenderMaxHeight caps output height.
func WithRenderMaxHeight(h float64) RenderOption {
	return func(b *RenderBackend) { b.maxH = h }
}

// NewRenderBackend wraps an existing RenderDevice for embedded playback
// (caller owns BeginPage/EndPage).
func NewRenderBackend(dev RenderDevice, opts ...RenderOption) *RenderBackend {
	b := &RenderBackend{dev: dev, skipBeginEnd: true}
	for _, opt := range opts {
		opt(b)
	}
	return b
}

// NewSVGBackend creates a backend that owns a SVGDevice.
func NewSVGBackend(opts ...RenderOption) *RenderBackend {
	b := &RenderBackend{own: true, maxW: 720, maxH: 720}
	for _, opt := range opts {
		opt(b)
	}
	return b
}

// Bytes returns SVG (or other format) bytes after playback when own==true.
func (b *RenderBackend) Bytes() []byte { return b.result }

// Err returns the first semantic error that could not be expressed by the
// underlying RenderDevice (for example a hatched fill on a device without
// HatchFillDevice support).
func (b *RenderBackend) Err() error { return b.err }

func (b *RenderBackend) fail(err error) {
	if err != nil && b.err == nil {
		b.err = err
	}
}

func (b *RenderBackend) SetMaxWidth(w float64)  { b.maxW = w }
func (b *RenderBackend) SetMaxHeight(h float64) { b.maxH = h }
func (b *RenderBackend) GetMaxWidth() float64 {
	if b.maxW <= 0 {
		return 720
	}
	return b.maxW
}
func (b *RenderBackend) GetMaxHeight() float64 {
	if b.maxH <= 0 {
		return 720
	}
	return b.maxH
}

func (b *RenderBackend) deviceBegin(w *WMF) {
	rawW := w.dc.ww
	if rawW < 0 {
		rawW = -rawW
	}
	rawH := w.dc.wh
	if rawH < 0 {
		rawH = -rawH
	}
	if rawW < 1 {
		rawW = 1
	}
	if rawH < 1 {
		rawH = 1
	}
	b.pageW = float64(rawW)
	b.pageH = float64(rawH)

	maxW := b.GetMaxWidth()
	maxH := b.GetMaxHeight()
	outW, outH := b.pageW, b.pageH
	ratio := b.pageW / b.pageH
	bound := maxW / maxH
	if ratio > bound {
		outW = maxW
		outH = outW / ratio
	} else {
		outH = maxH
		outW = outH * ratio
	}
	if outW > b.pageW {
		outW = b.pageW
	}
	if outH > b.pageH {
		outH = b.pageH
	}

	dpi := 72.0
	if b.pageW > 0 {
		dpi = 72.0 * outW / b.pageW
	}
	if dpi < 1 {
		dpi = 72
	}

	if b.own && !b.skipBeginEnd {
		// WMF 回放只取 Bytes("svg")，不使用 SnapshotBackdrop，因此无需维护像素镜像页。
		b.dev = NewSVGDeviceNoBackdrop()
		b.dev.BeginPage(b.pageW, b.pageH, dpi)
		b.clipSet = false
		b.clipApplied = nil
	}
	if b.dev == nil {
		return
	}
	// WMF absolute coords are Y-down; RenderDevice is Y-up.
	b.dev.Concat(1, 0, 0, -1, 0, b.pageH)
	// 在 Concat 翻转已建立之后无条件补发当前剪裁状态：复用的外部设备可能保留上一页的剪裁，
	// 而 w.dc.clip == nil 时也必须向设备下发 ClearClip。
	b.clipSet = false
	b.clipApplied = nil
	if b.own && w.dc.clip == nil {
		// 自有 SVG 设备在 BeginPage 已清空剪裁定义。
		b.clipSet = true
	} else {
		b.syncClip(w)
	}
}

func (b *RenderBackend) deviceEnd() {
	if b.dev == nil {
		return
	}
	if b.own && !b.skipBeginEnd {
		b.dev.EndPage()
		if data, err := b.dev.Bytes("svg"); err == nil {
			b.result = data
		}
	}
}

// applyPen configures the stroke state from the DC pen. It returns false for
// PS_NULL (and other pens that draw nothing). Width.X <= 0 yields a one-unit
// cosmetic hairline; positive widths are scaled by the canvas fit factor.
func (b *RenderBackend) applyPen(w *WMF) bool {
	if !p3PenVisible(w.dc.pen.PenStyle) {
		return false
	}
	lw := p3PenWidth(w, &w.dc)
	if lw <= 0 {
		return false
	}
	c := w.dc.pen.ColorRef
	b.dev.SetStrokeRGB(float64(c.Red)/255, float64(c.Green)/255, float64(c.Blue)/255)
	b.dev.SetLineWidth(lw)
	b.dev.SetLineCap(p3LineCapCode(w.dc.pen.PenStyle))
	b.dev.SetLineJoin(p3LineJoinCode(w.dc.pen.PenStyle))
	if dash := p3PenDashPattern(w.dc.pen.PenStyle, lw); len(dash) > 0 {
		b.dev.SetDash(dash, 0)
	} else {
		b.dev.SetDash(nil, 0)
	}
	return true
}

// applyBrush configures the fill state from the DC brush and reports whether
// a fill must be painted. BS_SOLID uses the brush colour, BS_HATCHED is handed
// to devices implementing HatchFillDevice (otherwise an explicit error is
// recorded), and BS_PATTERN/BS_DIBPATTERN/unknown styles fall back to a default
// solid black brush. BS_NULL paints nothing.
func (b *RenderBackend) applyBrush(w *WMF) bool {
	switch p3ClassifyBrush(w.dc.brush.BrushStyle) {
	case p3BrushNone:
		return false
	case p3BrushSolid:
		c := w.dc.brush.ColorRef
		b.dev.SetFillRGB(float64(c.Red)/255, float64(c.Green)/255, float64(c.Blue)/255)
		return true
	case p3BrushHatch:
		hd, ok := b.dev.(HatchFillDevice)
		if !ok {
			b.fail(errors.New("wmf: BS_HATCHED brush requires a renderer implementing HatchFillDevice; refusing to degrade hatched fill to a solid colour"))
			return false
		}
		r, g, bl := p3BrushForeground(&w.dc)
		hd.SetHatchFill(w.dc.brush.BrushHatch,
			color.RGBA{R: r, G: g, B: bl, A: 255},
			p3BrushBackground(&w.dc),
			p3BrushOpaque(&w.dc))
		return true
	default:
		b.dev.SetFillRGB(0, 0, 0)
		return true
	}
}

func (b *RenderBackend) evenOdd(w *WMF) bool {
	return w.dc.polyfillmode != WINDING
}

func (b *RenderBackend) paintPath(w *WMF, closed bool) {
	doFill := closed && b.applyBrush(w)
	doStroke := b.applyPen(w)
	switch {
	case doFill && doStroke:
		b.dev.FillStroke(b.evenOdd(w))
	case doFill:
		b.dev.Fill(b.evenOdd(w))
	case doStroke:
		b.dev.Stroke()
	default:
		b.dev.EndPath()
	}
}

func (b *RenderBackend) absRect(w *WMF, left, top, right, bottom int16) (x, y, ww, hh float64) {
	x1 := w.toAbsoluteX(float64(left))
	y1 := w.toAbsoluteY(float64(top))
	x2 := w.toAbsoluteX(float64(right))
	y2 := w.toAbsoluteY(float64(bottom))
	x, y = math.Min(x1, x2), math.Min(y1, y2)
	ww, hh = math.Abs(x2-x1), math.Abs(y2-y1)
	return
}

func (b *RenderBackend) addPolyline(w *WMF, pts []p3Point) {
	if len(pts) == 0 {
		return
	}
	b.dev.MoveTo(pts[0][0], pts[0][1])
	for _, p := range pts[1:] {
		b.dev.LineTo(p[0], p[1])
	}
}

func (b *RenderBackend) drawEllipse(w *WMF, record META_ELLIPSE_Record) {
	if b.dev == nil || !b.syncClip(w) {
		return
	}
	x, y, ww, hh := b.absRect(w, record.LeftRect, record.TopRect, record.RightRect, record.BottomRect)
	if ww < 1 || hh < 1 {
		return
	}
	b.ellipsePath(x, y, ww, hh)
	b.paintPath(w, true)
}

func (b *RenderBackend) ellipsePath(x, y, ww, hh float64) {
	cx, cy := x+ww/2, y+hh/2
	rx, ry := ww/2, hh/2
	const k = 0.5522847498
	b.dev.MoveTo(cx+rx, cy)
	b.dev.CurveTo(cx+rx, cy+ry*k, cx+rx*k, cy+ry, cx, cy+ry)
	b.dev.CurveTo(cx-rx*k, cy+ry, cx-rx, cy+ry*k, cx-rx, cy)
	b.dev.CurveTo(cx-rx, cy-ry*k, cx-rx*k, cy-ry, cx, cy-ry)
	b.dev.CurveTo(cx+rx*k, cy-ry, cx+rx, cy-ry*k, cx+rx, cy)
	b.dev.ClosePath()
}

func (b *RenderBackend) drawLine(w *WMF, record META_LINETO_Record) {
	if b.dev == nil {
		return
	}
	x1 := w.toAbsoluteX(w.dc.currentX)
	y1 := w.toAbsoluteY(w.dc.currentY)
	x2 := w.toAbsoluteX(float64(record.X))
	y2 := w.toAbsoluteY(float64(record.Y))
	w.dc.currentX = float64(record.X)
	w.dc.currentY = float64(record.Y)
	if !b.syncClip(w) || !b.applyPen(w) {
		return
	}
	b.dev.MoveTo(x1, y1)
	b.dev.LineTo(x2, y2)
	b.dev.Stroke()
}

func (b *RenderBackend) polyline(w *WMF, record META_POLYLINE_Record) {
	if b.dev == nil || len(record.APoints) < 2 {
		return
	}
	if !b.syncClip(w) || !b.applyPen(w) {
		return
	}
	pts := make([]p3Point, 0, len(record.APoints))
	for _, p := range record.APoints {
		pts = append(pts, p3Point{w.toAbsoluteX(float64(p.X)), w.toAbsoluteY(float64(p.Y))})
	}
	b.addPolyline(w, pts)
	b.dev.Stroke()
}

func (b *RenderBackend) drawPolygon(w *WMF, record META_POLYGON_Record) {
	if b.dev == nil || len(record.APoints) < 2 || !b.syncClip(w) {
		return
	}
	pts := make([]p3Point, 0, len(record.APoints))
	for _, p := range record.APoints {
		pts = append(pts, p3Point{w.toAbsoluteX(float64(p.X)), w.toAbsoluteY(float64(p.Y))})
	}
	ring := p3CleanPoints(pts, true)
	if len(ring) < 3 {
		return
	}
	b.addPolyline(w, ring)
	b.dev.ClosePath()
	b.paintPath(w, true)
}

func (b *RenderBackend) drawPolypolygon(w *WMF, record META_POLYPOLYGON_Record) {
	if b.dev == nil || !b.syncClip(w) {
		return
	}
	subpaths := 0
	for _, pts := range record.PolyPolygon.aPoints {
		if len(pts) < 2 {
			continue
		}
		ring := make([]p3Point, 0, len(pts))
		for _, p := range pts {
			ring = append(ring, p3Point{w.toAbsoluteX(float64(p.X)), w.toAbsoluteY(float64(p.Y))})
		}
		ring = p3CleanPoints(ring, true)
		if len(ring) < 3 {
			continue
		}
		b.addPolyline(w, ring)
		b.dev.ClosePath()
		subpaths++
	}
	if subpaths == 0 {
		return
	}
	b.paintPath(w, true)
}

func (b *RenderBackend) drawRectangle(w *WMF, record META_RECTANGLE_Record) {
	if b.dev == nil || !b.syncClip(w) {
		return
	}
	x, y, ww, hh := b.absRect(w, record.LeftRect, record.TopRect, record.RightRect, record.BottomRect)
	b.dev.Rect(x, y, ww, hh)
	b.paintPath(w, true)
}

func (b *RenderBackend) drawRoundRect(w *WMF, record META_ROUNDRECT_Record) {
	if b.dev == nil || !b.syncClip(w) {
		return
	}
	x, y, ww, hh := b.absRect(w, record.LeftRect, record.TopRect, record.RightRect, record.BottomRect)
	rx := math.Abs(w.toAbsoluteX(float64(record.Width))-w.toAbsoluteX(0)) / 2
	ry := math.Abs(w.toAbsoluteY(float64(record.Height))-w.toAbsoluteY(0)) / 2
	if rx > ww/2 {
		rx = ww / 2
	}
	if ry > hh/2 {
		ry = hh / 2
	}
	if rx < 0.5 && ry < 0.5 {
		b.dev.Rect(x, y, ww, hh)
		b.paintPath(w, true)
		return
	}
	const k = 0.5522847498
	b.dev.MoveTo(x+rx, y)
	b.dev.LineTo(x+ww-rx, y)
	b.dev.CurveTo(x+ww-rx+rx*k, y, x+ww, y+ry-ry*k, x+ww, y+ry)
	b.dev.LineTo(x+ww, y+hh-ry)
	b.dev.CurveTo(x+ww, y+hh-ry+ry*k, x+ww-rx+rx*k, y+hh, x+ww-rx, y+hh)
	b.dev.LineTo(x+rx, y+hh)
	b.dev.CurveTo(x+rx-rx*k, y+hh, x, y+hh-ry+ry*k, x, y+hh-ry)
	b.dev.LineTo(x, y+ry)
	b.dev.CurveTo(x, y+ry-ry*k, x+rx-rx*k, y, x+rx, y)
	b.dev.ClosePath()
	b.paintPath(w, true)
}

func (b *RenderBackend) drawArcPath(w *WMF, left, top, right, bottom, x1, y1, x2, y2 int16, kind int) {
	if b.dev == nil || !b.syncClip(w) {
		return
	}
	g, ok := p3ArcGeometry(w, left, top, right, bottom, x1, y1, x2, y2)
	if !ok {
		return
	}
	b.addPolyline(w, g.points())
	switch kind {
	case 1: // chord
		b.dev.ClosePath()
		b.paintPath(w, true)
	case 2: // pie
		b.dev.LineTo(g.cx, g.cy)
		b.dev.ClosePath()
		b.paintPath(w, true)
	default: // open arc
		if b.applyPen(w) {
			b.dev.Stroke()
		} else {
			b.dev.EndPath()
		}
	}
}

func (b *RenderBackend) drawArc(w *WMF, record META_ARC_Record) {
	b.drawArcPath(w, record.LeftRect, record.TopRect, record.RightRect, record.BottomRect,
		record.XStartArc, record.YStartArc, record.XEndArc, record.YEndArc, 0)
}

func (b *RenderBackend) drawChord(w *WMF, record META_CHORD_Record) {
	b.drawArcPath(w, record.LeftRect, record.TopRect, record.RightRect, record.BottomRect,
		record.XRadial1, record.YRadial1, record.XRadial2, record.YRadial2, 1)
}

func (b *RenderBackend) drawPie(w *WMF, record META_PIE_Record) {
	b.drawArcPath(w, record.LeftRect, record.TopRect, record.RightRect, record.BottomRect,
		record.XRadial1, record.YRadial1, record.XRadial2, record.YRadial2, 2)
}

func (b *RenderBackend) drawPixel(w *WMF, record META_SETPIXEL_Record) {
	if b.dev == nil || !b.syncClip(w) {
		return
	}
	x := w.toAbsoluteX(float64(record.X))
	y := w.toAbsoluteY(float64(record.Y))
	ext := w.scale
	if ext < 1 {
		ext = 1
	}
	c := record.ColorRef
	b.dev.SetFillRGB(float64(c.Red)/255, float64(c.Green)/255, float64(c.Blue)/255)
	b.dev.Rect(x, y, ext, ext)
	b.dev.Fill(false)
}

func (b *RenderBackend) patBlt(w *WMF, record META_PATBLT_Record) {
	if b.dev == nil || !b.syncClip(w) {
		return
	}
	x1 := w.toAbsoluteX(float64(record.XLeft))
	y1 := w.toAbsoluteY(float64(record.YLeft))
	x2 := w.toAbsoluteX(float64(record.XLeft) + float64(record.Width))
	y2 := w.toAbsoluteY(float64(record.YLeft) + float64(record.Height))
	x, y := math.Min(x1, x2), math.Min(y1, y2)
	ww, hh := math.Abs(x2-x1), math.Abs(y2-y1)
	switch record.RasterOperation {
	case ropBLACKNESS:
		b.dev.SetFillRGB(0, 0, 0)
	case ropWHITENESS:
		b.dev.SetFillRGB(1, 1, 1)
	default:
		// The ROP consumes the current brush pattern: BS_NULL paints nothing.
		if !b.applyBrush(w) {
			return
		}
	}
	b.dev.Rect(x, y, ww, hh)
	b.dev.Fill(false)
}

func (b *RenderBackend) bmpDraw(w *WMF, record META_STRETCHDIB_Record) {
	if b.dev == nil || !b.syncClip(w) {
		return
	}
	img, err := record.Bitmap()
	if err != nil || img == nil {
		return
	}
	x := w.toAbsoluteX(float64(record.xDst))
	y := w.toAbsoluteY(float64(record.yDst))
	x2 := w.toAbsoluteX(float64(record.xDst) + float64(record.DestWidth))
	y2 := w.toAbsoluteY(float64(record.yDst) + float64(record.DestHeight))
	ww, hh := math.Abs(x2-x), math.Abs(y2-y)
	if x2 < x {
		x = x2
	}
	if y2 < y {
		y = y2
	}
	b.dev.DrawImage(img, ww, 0, 0, hh, x, y)
}

func (b *RenderBackend) drawText(w *WMF, text META_EXTTEXTOUT_Record) {
	if b.dev == nil || text.String == "" || !b.syncClip(w) {
		return
	}
	rx := float64(text.X)
	ry := float64(text.Y)
	if w.dc.textAlignMode&TA_UPDATECP > 0 {
		rx = w.dc.currentX
		ry = w.dc.currentY
	}
	x := w.toAbsoluteX(rx)
	y := w.toAbsoluteY(ry)
	fh := math.Abs(float64(w.dc.font.Height))
	if fh < 1 {
		fh = 12
	}
	tc := textColorRGBA(w.dc)
	name := w.dc.font.GetName()
	if name == "" {
		name = "Microsoft YaHei"
	}
	bold := w.dc.font.Weight >= 600
	italic := w.dc.font.Italic == 1

	// Advance per character when Dx present; otherwise paint whole string.
	if len(text.Dx) > 0 {
		rs := []rune(text.String)
		for i, ch := range rs {
			if i > 0 && i-1 < len(text.Dx) {
				x += float64(text.Dx[i-1])
			}
			b.drawTextAt(string(ch), name, fh, tc, bold, italic, x, y)
		}
		return
	}
	b.drawTextAt(text.String, name, fh, tc, bold, italic, x, y)
}

func (b *RenderBackend) drawTextAt(s, font string, size float64, fill color.RGBA, bold, italic bool, x, y float64) {
	if sd, ok := b.dev.(StyledTextDevice); ok {
		// After FlipPageY: text matrix uses negative Y scale so glyphs stay upright.
		sd.DrawTextStyled(s, size, fill, font, bold, italic, size, 0, 0, -size, x, y)
		return
	}
	b.dev.DrawText(s, size, fill, size, 0, 0, -size, x, y)
}

// RenderToSVG replays a WMF into the module's standalone SVG device and returns SVG bytes.
func RenderToSVG(data []byte, maxW, maxH float64) ([]byte, error) {
	b := NewSVGBackend(WithRenderMaxWidth(maxW), WithRenderMaxHeight(maxH))
	_, err := NewWMF(data, WithDevice(b))
	if err != nil {
		return nil, err
	}
	if err := b.Err(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// PlayOnDevice plays a WMF onto an already-open RenderDevice page.
// Coordinates are placed in a top-left Y-down space of size (pageW x pageH)
// derived from the metafile window; caller should have begun the page.
func PlayOnDevice(data []byte, dev RenderDevice, maxW, maxH float64) error {
	b := NewRenderBackend(dev, WithRenderMaxWidth(maxW), WithRenderMaxHeight(maxH))
	// Still apply Y-flip in deviceBegin; do not Begin/End page.
	b.skipBeginEnd = true
	b.own = false
	_, err := NewWMF(data, WithDevice(b))
	if err != nil {
		return err
	}
	return b.Err()
}
