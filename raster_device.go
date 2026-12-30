package wmf

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"sort"

	xdraw "golang.org/x/image/draw"
)

// RasterDevice renders WMF playback into an RGBA image (pure Go).
type RasterDevice struct {
	img    *image.RGBA
	maxW   float64
	maxH   float64
	width  int
	height int

	// 剪裁状态缓存（P4）：指针变化即视为剪裁变更。
	clip        *p4Region
	clipApplied *p4Region
	clipSet     bool
}

func NewRasterDevice(maxW, maxH float64) *RasterDevice {
	if maxW <= 0 {
		maxW = 2048
	}
	if maxH <= 0 {
		maxH = 2048
	}
	return &RasterDevice{maxW: maxW, maxH: maxH}
}

func (d *RasterDevice) Image() image.Image { return d.img }

func (d *RasterDevice) SetMaxWidth(w float64)  { d.maxW = w }
func (d *RasterDevice) SetMaxHeight(h float64) { d.maxH = h }
func (d *RasterDevice) GetMaxWidth() float64   { return d.maxW }
func (d *RasterDevice) GetMaxHeight() float64  { return d.maxH }

func (d *RasterDevice) deviceBegin(w *WMF) {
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
	wi, hi := int(rawW), int(rawH)
	// 画布与几何必须用同一个比值（见 fitScale）：只缩不放。
	if s := fitScale(float64(rawW), float64(rawH), d.maxW, d.maxH); s > 0 && s != 1 {
		wi = int(math.Round(float64(rawW) * s))
		hi = int(math.Round(float64(rawH) * s))
	}
	if wi < 1 {
		wi = 1
	}
	if hi < 1 {
		hi = 1
	}
	d.width, d.height = wi, hi
	d.img = image.NewRGBA(image.Rect(0, 0, wi, hi))
	d.clip = nil
	d.clipApplied = nil
	d.clipSet = false
	draw.Draw(d.img, d.img.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
}

// UsesFitScale 告知 NewWMF：本设备的画布由 maxW/maxH 决定，几何要同比缩放。
func (d *RasterDevice) UsesFitScale() bool { return true }

func (d *RasterDevice) deviceEnd() {}

// useClip 把 DC 当前剪裁同步到光栅设备；为 nil 表示不剪裁。
func (d *RasterDevice) useClip(w *WMF) {
	clip := w.dc.clip
	if d.clipSet && d.clipApplied == clip {
		return
	}
	d.clipSet = true
	d.clipApplied = clip
	d.clip = clip
}

// clipAllows 按像素中心判断该像素是否在剪裁区域内。
func (d *RasterDevice) clipAllows(x, y int) bool {
	if d.clip == nil {
		return true
	}
	return d.clip.containsPoint(float64(x)+0.5, float64(y)+0.5)
}

// absPoints converts record points from logical units to device pixels.
func (d *RasterDevice) absPoints(w *WMF, pts []PointS) []p3Point {
	out := make([]p3Point, len(pts))
	for i, p := range pts {
		out[i] = p3Point{w.toAbsoluteX(float64(p.X)), w.toAbsoluteY(float64(p.Y))}
	}
	return out
}

func p3FloatPoints(pts []p3Point) [][2]float64 {
	out := make([][2]float64, len(pts))
	for i, p := range pts {
		out[i] = [2]float64{p[0], p[1]}
	}
	return out
}

// fillRings fills a path made of one or more closed rings with the current
// brush. It honours BS_NULL, BS_SOLID, BS_HATCHED (foreground/background and
// OPAQUE/TRANSPARENT) and the DC fill rule (ALTERNATE / WINDING).
func (d *RasterDevice) fillRings(w *WMF, rings [][]p3Point, evenOdd bool) {
	if d.img == nil {
		return
	}
	paint, ok := p3RasterPaint(&w.dc)
	if !ok {
		return
	}
	polys := make([][][2]float64, 0, len(rings))
	for _, ring := range rings {
		if len(ring) < 3 {
			continue
		}
		polys = append(polys, p3FloatPoints(ring))
	}
	if len(polys) == 0 {
		return
	}
	d.fillPolygons(w, polys, paint, evenOdd)
}

func (d *RasterDevice) ellipseRing(w *WMF, left, top, right, bottom int16) []p3Point {
	x1 := w.toAbsoluteX(float64(left))
	y1 := w.toAbsoluteY(float64(top))
	x2 := w.toAbsoluteX(float64(right))
	y2 := w.toAbsoluteY(float64(bottom))
	x, y := math.Min(x1, x2), math.Min(y1, y2)
	ww, hh := math.Abs(x2-x1), math.Abs(y2-y1)
	if ww < 1 || hh < 1 {
		return nil
	}
	return p3EllipsePoints(x+ww/2, y+hh/2, ww/2, hh/2)
}

func (d *RasterDevice) drawEllipse(w *WMF, record META_ELLIPSE_Record) {
	d.useClip(w)
	if d.img == nil {
		return
	}
	ring := p3CleanPoints(d.ellipseRing(w, record.LeftRect, record.TopRect, record.RightRect, record.BottomRect), true)
	if len(ring) < 3 {
		return
	}
	d.fillRings(w, [][]p3Point{ring}, p3PolygonEvenOdd(&w.dc))
	d.strokePath(w, ring, true)
}

func (d *RasterDevice) drawLine(w *WMF, record META_LINETO_Record) {
	d.useClip(w)
	x1 := w.toAbsoluteX(w.dc.currentX)
	y1 := w.toAbsoluteY(w.dc.currentY)
	x2 := w.toAbsoluteX(float64(record.X))
	y2 := w.toAbsoluteY(float64(record.Y))
	d.strokePath(w, []p3Point{{x1, y1}, {x2, y2}}, false)
	w.dc.currentX = float64(record.X)
	w.dc.currentY = float64(record.Y)
}

func (d *RasterDevice) polyline(w *WMF, record META_POLYLINE_Record) {
	d.useClip(w)
	if len(record.APoints) < 2 {
		return
	}
	d.strokePath(w, d.absPoints(w, record.APoints), false)
}

func (d *RasterDevice) drawPolygon(w *WMF, record META_POLYGON_Record) {
	d.useClip(w)
	if len(record.APoints) < 3 {
		return
	}
	ring := p3CleanPoints(d.absPoints(w, record.APoints), true)
	if len(ring) < 3 {
		return
	}
	d.fillRings(w, [][]p3Point{ring}, p3PolygonEvenOdd(&w.dc))
	d.strokePath(w, ring, true)
}

func (d *RasterDevice) drawPolypolygon(w *WMF, record META_POLYPOLYGON_Record) {
	d.useClip(w)
	var rings [][]p3Point
	for _, pts := range record.PolyPolygon.aPoints {
		if len(pts) < 3 {
			continue
		}
		ring := p3CleanPoints(d.absPoints(w, pts), true)
		if len(ring) < 3 {
			continue
		}
		rings = append(rings, ring)
	}
	if len(rings) == 0 {
		return
	}
	// All sub-polygons of one META_POLYPOLYGON form a single path: in ALTERNATE
	// (even-odd) mode overlapping sub-polygons must cancel out, not union.
	d.fillRings(w, rings, p3PolygonEvenOdd(&w.dc))
	for _, ring := range rings {
		d.strokePath(w, ring, true)
	}
}

// fillPolygons rasterises one or more closed sub-polygons with a scanline fill
// at pixel centres, honouring the fill rule (even-odd or nonzero) and an
// arbitrary paint (solid colour or 8x8 hatch pattern).
func (d *RasterDevice) fillPolygons(w *WMF, polys [][][2]float64, paint p3Paint, evenOdd bool) {
	if d.img == nil {
		return
	}
	b := d.img.Bounds()
	minY, maxY := math.Inf(1), math.Inf(-1)
	for _, poly := range polys {
		if len(poly) < 3 {
			continue
		}
		for _, p := range poly {
			if p[1] < minY {
				minY = p[1]
			}
			if p[1] > maxY {
				maxY = p[1]
			}
		}
	}
	if math.IsInf(minY, 1) || math.IsInf(maxY, -1) {
		return
	}
	y0 := int(math.Floor(minY))
	y1 := int(math.Ceil(maxY))
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if y1 > b.Max.Y-1 {
		y1 = b.Max.Y - 1
	}
	type crossing struct {
		x   float64
		dir int
	}
	xs := make([]crossing, 0, 16)
	for y := y0; y <= y1; y++ {
		yc := float64(y) + 0.5
		xs = xs[:0]
		for _, poly := range polys {
			n := len(poly)
			if n < 3 {
				continue
			}
			for i := 0; i < n; i++ {
				a := poly[i]
				bb := poly[(i+1)%n]
				ay, by := a[1], bb[1]
				if ay == by {
					continue
				}
				lo, hi := ay, by
				if lo > hi {
					lo, hi = hi, lo
				}
				if yc < lo || yc >= hi {
					continue
				}
				t := (yc - ay) / (by - ay)
				dir := 1
				if by < ay {
					dir = -1
				}
				xs = append(xs, crossing{x: a[0] + t*(bb[0]-a[0]), dir: dir})
			}
		}
		if len(xs) < 2 {
			continue
		}
		sort.Slice(xs, func(i, j int) bool { return xs[i].x < xs[j].x })
		if evenOdd {
			for i := 0; i+1 < len(xs); i += 2 {
				d.fillSpan(y, xs[i].x, xs[i+1].x, paint, b)
			}
			continue
		}
		wind := 0
		for i := 0; i+1 < len(xs); i++ {
			wind += xs[i].dir
			if wind != 0 {
				d.fillSpan(y, xs[i].x, xs[i+1].x, paint, b)
			}
		}
	}
}

// fillSpan paints pixels whose centre lies in [xa, xb) on row y.
func (d *RasterDevice) fillSpan(y int, xa, xb float64, paint p3Paint, b image.Rectangle) {
	if xb <= xa {
		return
	}
	from := int(math.Ceil(xa - 0.5))
	to := int(math.Ceil(xb-0.5)) - 1
	if from < b.Min.X {
		from = b.Min.X
	}
	if to > b.Max.X-1 {
		to = b.Max.X - 1
	}
	for x := from; x <= to; x++ {
		if !d.clipAllows(x, y) {
			continue
		}
		if c, ok := paint.pixel(x, y); ok {
			d.img.SetRGBA(x, y, c)
		}
	}
}

// blitRect paints an axis-aligned device rectangle with paint.
func (d *RasterDevice) blitRect(x0, y0, x1, y1 float64, paint p3Paint) {
	if d.img == nil || x1 <= x0 || y1 <= y0 {
		return
	}
	b := d.img.Bounds()
	px0 := int(math.Ceil(x0 - 0.5))
	px1 := int(math.Ceil(x1-0.5)) - 1
	py0 := int(math.Ceil(y0 - 0.5))
	py1 := int(math.Ceil(y1-0.5)) - 1
	if px0 < b.Min.X {
		px0 = b.Min.X
	}
	if px1 > b.Max.X-1 {
		px1 = b.Max.X - 1
	}
	if py0 < b.Min.Y {
		py0 = b.Min.Y
	}
	if py1 > b.Max.Y-1 {
		py1 = b.Max.Y - 1
	}
	for y := py0; y <= py1; y++ {
		for x := px0; x <= px1; x++ {
			if !d.clipAllows(x, y) {
				continue
			}
			if c, ok := paint.pixel(x, y); ok {
				d.img.SetRGBA(x, y, c)
			}
		}
	}
}

func (d *RasterDevice) drawRectangle(w *WMF, record META_RECTANGLE_Record) {
	d.useClip(w)
	if d.img == nil {
		return
	}
	x1 := w.toAbsoluteX(float64(record.LeftRect))
	y1 := w.toAbsoluteY(float64(record.TopRect))
	x2 := w.toAbsoluteX(float64(record.RightRect))
	y2 := w.toAbsoluteY(float64(record.BottomRect))
	// Flattened-EPS converters (the decorative xls banners are "MSPS Premamble"
	// output) open with a hollow rectangle that spans the whole picture frame.
	// GDI only manages to put a hairline on the last row/column of the canvas,
	// which Excel/WPS do not draw at all; keep the frame record a no-op.
	if d.isFrameRect(w, x1, y1, x2, y2) {
		return
	}
	x, y := math.Min(x1, x2), math.Min(y1, y2)
	ww, hh := math.Abs(x2-x1), math.Abs(y2-y1)
	ring := p3RectRing(x, y, ww, hh)
	d.fillRings(w, [][]p3Point{ring}, false)
	d.strokePath(w, ring, true)
}

// isFrameRect reports whether the rectangle has a hollow brush and covers the
// entire canvas, i.e. it only declares the picture frame and paints nothing.
func (d *RasterDevice) isFrameRect(w *WMF, x1, y1, x2, y2 float64) bool {
	if d.img == nil || w.dc.brush.BrushStyle != BS_NULL {
		return false
	}
	b := d.img.Bounds()
	const tol = 1.5
	minX, maxX := math.Min(x1, x2), math.Max(x1, x2)
	minY, maxY := math.Min(y1, y2), math.Max(y1, y2)
	return minX <= float64(b.Min.X)+tol && minY <= float64(b.Min.Y)+tol &&
		maxX >= float64(b.Max.X)-tol && maxY >= float64(b.Max.Y)-tol
}

func (d *RasterDevice) drawRoundRect(w *WMF, record META_ROUNDRECT_Record) {
	d.useClip(w)
	if d.img == nil {
		return
	}
	x1 := w.toAbsoluteX(float64(record.LeftRect))
	y1 := w.toAbsoluteY(float64(record.TopRect))
	x2 := w.toAbsoluteX(float64(record.RightRect))
	y2 := w.toAbsoluteY(float64(record.BottomRect))
	x, y := math.Min(x1, x2), math.Min(y1, y2)
	ww, hh := math.Abs(x2-x1), math.Abs(y2-y1)
	if ww < 1 || hh < 1 {
		return
	}
	rx := math.Abs(w.toAbsoluteX(float64(record.Width))-w.toAbsoluteX(0)) / 2
	ry := math.Abs(w.toAbsoluteY(float64(record.Height))-w.toAbsoluteY(0)) / 2
	ring := p3CleanPoints(p3EnsureOrientation(p3RoundRectPoints(x, y, ww, hh, rx, ry)), true)
	if len(ring) < 3 {
		return
	}
	d.fillRings(w, [][]p3Point{ring}, p3PolygonEvenOdd(&w.dc))
	d.strokePath(w, ring, true)
}

type p3ArcGeom struct {
	cx, cy, rx, ry float64
	a0, delta      float64
	steps          int
}

// p3ArcGeometry resolves the bounding ellipse and the counter-clockwise
// (device space) sweep between two radial endpoints.
func p3ArcGeometry(w *WMF, left, top, right, bottom, xs, ys, xe, ye int16) (p3ArcGeom, bool) {
	x1 := w.toAbsoluteX(float64(left))
	y1 := w.toAbsoluteY(float64(top))
	x2 := w.toAbsoluteX(float64(right))
	y2 := w.toAbsoluteY(float64(bottom))
	x, y := math.Min(x1, x2), math.Min(y1, y2)
	ww, hh := math.Abs(x2-x1), math.Abs(y2-y1)
	if ww < 1 || hh < 1 {
		return p3ArcGeom{}, false
	}
	g := p3ArcGeom{cx: x + ww/2, cy: y + hh/2, rx: ww / 2, ry: hh / 2}
	sx := w.toAbsoluteX(float64(xs))
	sy := w.toAbsoluteY(float64(ys))
	ex := w.toAbsoluteX(float64(xe))
	ey := w.toAbsoluteY(float64(ye))
	g.a0, g.delta, g.steps = p3ArcSpan(g.cx, g.cy, g.rx, g.ry, sx, sy, ex, ey)
	return g, true
}

func (g p3ArcGeom) points() []p3Point {
	return p3ArcPoints(g.cx, g.cy, g.rx, g.ry, g.a0, g.delta, g.steps)
}

func (d *RasterDevice) drawArc(w *WMF, record META_ARC_Record) {
	d.useClip(w)
	if d.img == nil {
		return
	}
	g, ok := p3ArcGeometry(w, record.LeftRect, record.TopRect, record.RightRect, record.BottomRect,
		record.XStartArc, record.YStartArc, record.XEndArc, record.YEndArc)
	if !ok {
		return
	}
	// An open arc is a stroke-only figure: the brush is ignored.
	d.strokePath(w, g.points(), false)
}

func (d *RasterDevice) drawChord(w *WMF, record META_CHORD_Record) {
	d.useClip(w)
	if d.img == nil {
		return
	}
	g, ok := p3ArcGeometry(w, record.LeftRect, record.TopRect, record.RightRect, record.BottomRect,
		record.XRadial1, record.YRadial1, record.XRadial2, record.YRadial2)
	if !ok {
		return
	}
	ring := p3CleanPoints(g.points(), true)
	if len(ring) < 3 {
		return
	}
	d.fillRings(w, [][]p3Point{ring}, p3PolygonEvenOdd(&w.dc))
	d.strokePath(w, ring, true)
}

func (d *RasterDevice) drawPie(w *WMF, record META_PIE_Record) {
	d.useClip(w)
	if d.img == nil {
		return
	}
	g, ok := p3ArcGeometry(w, record.LeftRect, record.TopRect, record.RightRect, record.BottomRect,
		record.XRadial1, record.YRadial1, record.XRadial2, record.YRadial2)
	if !ok {
		return
	}
	pts := append(g.points(), p3Point{g.cx, g.cy})
	ring := p3CleanPoints(pts, true)
	if len(ring) < 3 {
		return
	}
	d.fillRings(w, [][]p3Point{ring}, p3PolygonEvenOdd(&w.dc))
	d.strokePath(w, ring, true)
}

func (d *RasterDevice) drawPixel(w *WMF, record META_SETPIXEL_Record) {
	d.useClip(w)
	if d.img == nil {
		return
	}
	x := w.toAbsoluteX(float64(record.X))
	y := w.toAbsoluteY(float64(record.Y))
	ext := w.scale
	if ext < 1 {
		ext = 1
	}
	d.fillRect(x, y, x+ext, y+ext, colorRefToRGBA(record.ColorRef))
}

func (d *RasterDevice) patBlt(w *WMF, record META_PATBLT_Record) {
	d.useClip(w)
	if d.img == nil {
		return
	}
	x1 := w.toAbsoluteX(float64(record.XLeft))
	y1 := w.toAbsoluteY(float64(record.YLeft))
	x2 := w.toAbsoluteX(float64(record.XLeft) + float64(record.Width))
	y2 := w.toAbsoluteY(float64(record.YLeft) + float64(record.Height))
	minX, maxX := math.Min(x1, x2), math.Max(x1, x2)
	minY, maxY := math.Min(y1, y2), math.Max(y1, y2)
	switch record.RasterOperation {
	case ropBLACKNESS:
		d.blitRect(minX, minY, maxX, maxY, p3SolidPaint(color.RGBA{A: 255}))
	case ropWHITENESS:
		d.blitRect(minX, minY, maxX, maxY, p3SolidPaint(color.RGBA{R: 255, G: 255, B: 255, A: 255}))
	default:
		// PATCOPY (and other ROPs that consume the pattern) paint the current
		// brush; a BS_NULL brush makes the operation a no-op.
		paint, ok := p3RasterPaint(&w.dc)
		if !ok {
			return
		}
		d.blitRect(minX, minY, maxX, maxY, paint)
	}
}

func (d *RasterDevice) bmpDraw(w *WMF, record META_STRETCHDIB_Record) {
	d.useClip(w)
	src, err := record.Bitmap()
	if err != nil || src == nil || d.img == nil {
		return
	}
	// STRETCHDIB 的目的矩阵是设备坐标（不是窗口坐标），所以直接用记录值，
	// 只需跟随画布缩放比。
	s := w.scale
	if s <= 0 {
		s = 1
	}
	dst := image.Rect(
		int(math.Round(float64(record.xDst)*s)),
		int(math.Round(float64(record.yDst)*s)),
		int(math.Round(float64(record.xDst+record.DestWidth)*s)),
		int(math.Round(float64(record.yDst+record.DestHeight)*s)),
	)
	if d.clip == nil {
		xdraw.BiLinear.Scale(d.img, dst, src, src.Bounds(), xdraw.Over, nil)
		return
	}
	// 有剪裁时先把整个目标矩形缩放到临时图，再按剪裁逐像素混合到输出。
	dst = dst.Intersect(d.img.Bounds())
	if dst.Empty() {
		return
	}
	tmp := image.NewRGBA(image.Rect(0, 0, dst.Dx(), dst.Dy()))
	// 临时图原点对齐目标矩形，因此采样相位保持不变。
	xdraw.BiLinear.Scale(tmp, tmp.Bounds(), src, src.Bounds(), xdraw.Over, nil)
	for y := dst.Min.Y; y < dst.Max.Y; y++ {
		for x := dst.Min.X; x < dst.Max.X; x++ {
			if !d.clipAllows(x, y) {
				continue
			}
			sc := tmp.RGBAAt(x-dst.Min.X, y-dst.Min.Y)
			if sc.A == 0 {
				continue
			}
			bg := d.img.RGBAAt(x, y)
			if sc.A == 255 {
				d.img.SetRGBA(x, y, sc)
				continue
			}
			a := uint32(sc.A)
			ia := 255 - a
			blend := func(s, t uint8) uint8 {
				return uint8((uint32(s)*a + uint32(t)*ia + 127) / 255)
			}
			d.img.SetRGBA(x, y, color.RGBA{blend(sc.R, bg.R), blend(sc.G, bg.G), blend(sc.B, bg.B), uint8((a*255 + uint32(bg.A)*ia + 127) / 255)})
		}
	}
}

func (d *RasterDevice) drawText(w *WMF, record META_EXTTEXTOUT_Record) {
	d.useClip(w)
	if d.img == nil || record.String == "" {
		return
	}
	rx := float64(record.X)
	ry := float64(record.Y)
	if w.dc.textAlignMode&TA_UPDATECP > 0 {
		rx = w.dc.currentX
		ry = w.dc.currentY
	}
	x := w.toAbsoluteX(rx)
	y := w.toAbsoluteY(ry)
	tc := textColorRGBA(w.dc)
	fh := math.Abs(float64(w.dc.font.Height))
	if fh < 1 {
		fh = 12
	}
	fw := fh * 0.55
	if w.dc.font.Width != 0 {
		fw = math.Abs(float64(w.dc.font.Width))
	}
	// 字形尺寸也是设备单位，必须跟随画布缩放比，否则与已缩放的坐标不匹配。
	if w.scale > 0 && w.scale != 1 {
		fh *= w.scale
		fw *= w.scale
	}
	for i, ch := range record.String {
		if i > 0 {
			if len(record.Dx) > i-1 && record.Dx[i-1] > 0 {
				x += float64(record.Dx[i-1]) * w.scale
			} else {
				x += fw
			}
		}
		if ch == ' ' || ch == '\t' {
			continue
		}
		d.fillRect(x, y-fh, x+fw, y, tc)
	}
}

func (d *RasterDevice) fillRect(x1, y1, x2, y2 float64, c color.RGBA) {
	if d.img == nil {
		return
	}
	x0, x3 := int(math.Min(x1, x2)), int(math.Max(x1, x2))
	y0, y3 := int(math.Min(y1, y2)), int(math.Max(y1, y2))
	r := image.Rect(x0, y0, x3, y3).Intersect(d.img.Bounds())
	if r.Empty() {
		return
	}
	if d.clip == nil {
		draw.Draw(d.img, r, &image.Uniform{C: c}, image.Point{}, draw.Over)
		return
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if d.clipAllows(x, y) {
				d.img.SetRGBA(x, y, c)
			}
		}
	}
}

// strokePath draws a polyline (or closed ring) with the current pen. Dashes
// split the outline into visible runs; each run is expanded into convex
// coverage primitives (segment quadrilaterals, cap discs / square extensions
// and join wedges) which are rasterised together with the nonzero rule so the
// union is painted exactly once, even for BS_HATCHED pens' colours.
func (d *RasterDevice) strokePath(w *WMF, pts []p3Point, closed bool) {
	if d.img == nil || len(pts) == 0 {
		return
	}
	if !p3PenVisible(w.dc.pen.PenStyle) {
		return
	}
	width := p3PenWidth(w, &w.dc)
	if width <= 0 {
		return
	}
	clean := p3CleanPoints(pts, closed)
	if len(clean) < 2 {
		return
	}
	style := w.dc.pen.PenStyle
	runs := p3DashRuns(clean, closed, p3PenDashPattern(style, width))
	if len(runs) == 0 {
		return
	}
	c := colorRefToRGBA(w.dc.pen.ColorRef)
	capCode := p3LineCapCode(style)
	joinCode := p3LineJoinCode(style)
	var prims [][][2]float64
	for _, run := range runs {
		wrap := closed && len(runs) == 1 && len(run) > 2 && p3SamePoint(run[0], run[len(run)-1])
		prims = append(prims, p3StrokeRunPrimitives(run, width, capCode, joinCode, wrap)...)
	}
	if len(prims) == 0 {
		return
	}
	// 单个 WINDING 通道：所有图元同向，并集区域内每像素只写一次。
	d.fillPolygons(w, prims, p3SolidPaint(c), false)
}

// p3StrokeRunPrimitives expands one visible run into positively oriented
// convex coverage polygons.
func p3StrokeRunPrimitives(run []p3Point, width float64, capCode, joinCode int, closed bool) [][][2]float64 {
	pts := p3CleanPoints(run, closed)
	n := len(pts)
	// 闭合环至少需要三个不同顶点，否则只是来回一条线段的退化路径，不产生连接。
	if n < 2 || (closed && n < 3) {
		return nil
	}
	segs := p3Segments(pts, closed)
	if len(segs) == 0 {
		return nil
	}
	var prims [][][2]float64
	add := func(poly []p3Point) {
		if len(poly) < 3 {
			return
		}
		prims = append(prims, p3FloatPoints(p3EnsureOrientation(poly)))
	}
	hw := width / 2
	for si, seg := range segs {
		a, b := seg[0], seg[1]
		dx, dy := b[0]-a[0], b[1]-a[1]
		l := math.Hypot(dx, dy)
		if l < 1e-12 {
			continue
		}
		ux, uy := dx/l, dy/l
		nx, ny := -uy*hw, ux*hw
		var extA, extB float64
		if capCode == 2 && !closed {
			if si == 0 {
				extA = hw
			}
			if si == len(segs)-1 {
				extB = hw
			}
		}
		a2 := p3Point{a[0] - ux*extA, a[1] - uy*extA}
		b2 := p3Point{b[0] + ux*extB, b[1] + uy*extB}
		add([]p3Point{
			{a2[0] + nx, a2[1] + ny},
			{b2[0] + nx, b2[1] + ny},
			{b2[0] - nx, b2[1] - ny},
			{a2[0] - nx, a2[1] - ny},
		})
		if capCode == 1 && !closed {
			if si == 0 {
				add(p3CirclePoints(a[0], a[1], hw))
			}
			if si == len(segs)-1 {
				add(p3CirclePoints(b[0], b[1], hw))
			}
		}
	}
	joinAt := func(prev, cur, next p3Point) {
		switch joinCode {
		case 1: // round
			add(p3CirclePoints(cur[0], cur[1], hw))
		case 0: // miter
			if m, ok := p3MiterJoin(prev, cur, next, hw); ok {
				add(m)
			} else {
				add(p3CirclePoints(cur[0], cur[1], hw))
			}
		default: // bevel
			if m, ok := p3BevelJoin(prev, cur, next, hw); ok {
				add(m)
			} else {
				add(p3CirclePoints(cur[0], cur[1], hw))
			}
		}
	}
	if closed {
		for i := 0; i < n; i++ {
			joinAt(pts[(i-1+n)%n], pts[i], pts[(i+1)%n])
		}
	} else {
		for i := 1; i+1 < n; i++ {
			joinAt(pts[i-1], pts[i], pts[i+1])
		}
	}
	return prims
}

// p3JoinOuter returns the two outer corners of the stroke rectangles at a
// bend, the unit directions of both segments and their cross product.
func p3JoinOuter(prev, cur, next p3Point, hw float64) (p1, p2, u1, u2 p3Point, cross float64, ok bool) {
	d1x, d1y := cur[0]-prev[0], cur[1]-prev[1]
	d2x, d2y := next[0]-cur[0], next[1]-cur[1]
	l1, l2 := math.Hypot(d1x, d1y), math.Hypot(d2x, d2y)
	if l1 < 1e-12 || l2 < 1e-12 {
		return
	}
	u1 = p3Point{d1x / l1, d1y / l1}
	u2 = p3Point{d2x / l2, d2y / l2}
	cross = u1[0]*u2[1] - u1[1]*u2[0]
	if math.Abs(cross) < 1e-9 {
		return
	}
	s := -1.0
	if cross < 0 {
		s = 1.0
	}
	// 左法线 (-dy, dx)；外角位于转向的反侧。
	p1 = p3Point{cur[0] + s*hw*(-u1[1]), cur[1] + s*hw*u1[0]}
	p2 = p3Point{cur[0] + s*hw*(-u2[1]), cur[1] + s*hw*u2[0]}
	ok = true
	return
}

func p3BevelJoin(prev, cur, next p3Point, hw float64) ([]p3Point, bool) {
	p1, p2, _, _, _, ok := p3JoinOuter(prev, cur, next, hw)
	if !ok {
		return nil, false
	}
	return []p3Point{cur, p1, p2}, true
}

const p3MiterLimit = 10.0

func p3MiterJoin(prev, cur, next p3Point, hw float64) ([]p3Point, bool) {
	p1, p2, u1, u2, cross, ok := p3JoinOuter(prev, cur, next, hw)
	if !ok {
		return nil, false
	}
	rx, ry := p2[0]-p1[0], p2[1]-p1[1]
	t := (rx*u2[1] - ry*u2[0]) / cross
	m := p3Point{p1[0] + t*u1[0], p1[1] + t*u1[1]}
	if math.Hypot(m[0]-cur[0], m[1]-cur[1]) > hw*p3MiterLimit {
		return nil, false
	}
	return []p3Point{cur, p1, m, p2}, true
}

func colorRefToRGBA(c ColorRef) color.RGBA {
	return color.RGBA{R: c.Red, G: c.Green, B: c.Blue, A: 255}
}

func textColorRGBA(dc wmfDc) color.RGBA {
	if len(dc.textColor) == 7 && dc.textColor[0] == '#' {
		var r, g, b uint8
		if _, err := fmt.Sscanf(dc.textColor, "#%02x%02x%02x", &r, &g, &b); err == nil {
			return color.RGBA{R: r, G: g, B: b, A: 255}
		}
	}
	return color.RGBA{R: 0, G: 0, B: 0, A: 255}
}

// RenderToImage plays back a WMF and rasterizes vector + embedded DIB content.
func RenderToImage(data []byte, maxW, maxH float64) (image.Image, error) {
	dev := NewRasterDevice(maxW, maxH)
	_, err := NewWMF(data, WithDevice(dev))
	if err != nil {
		return nil, err
	}
	if dev.img == nil {
		return nil, nil
	}
	return dev.img, nil
}
