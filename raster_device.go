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
	draw.Draw(d.img, d.img.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
}

// UsesFitScale 告知 NewWMF：本设备的画布由 maxW/maxH 决定，几何要同比缩放。
func (d *RasterDevice) UsesFitScale() bool { return true }

func (d *RasterDevice) deviceEnd() {}

func (d *RasterDevice) drawEllipse(w *WMF, record META_ELLIPSE_Record) {
	// Approximate with bounding rect fill.
	x1 := w.toAbsoluteX(float64(record.LeftRect))
	y1 := w.toAbsoluteY(float64(record.TopRect))
	x2 := w.toAbsoluteX(float64(record.RightRect))
	y2 := w.toAbsoluteY(float64(record.BottomRect))
	d.fillWithBrush(w, x1, y1, x2, y2)
}

// fillWithBrush fills a rect with the current brush, honouring BS_NULL (hollow).
//
// GDI's default brush is BS_NULL, and plenty of WMFs paint a canvas-sized
// META_RECTANGLE purely to "do nothing" (or to get a border only). Filling such
// a rectangle with brushColor() �?which falls back to solid black �?turns the
// whole picture black. That is exactly what happened with the decorative
// banners embedded in xls files.
func (d *RasterDevice) fillWithBrush(w *WMF, x1, y1, x2, y2 float64) {
	if w.dc.brush.BrushStyle == BS_NULL {
		return
	}
	d.fillRect(x1, y1, x2, y2, w.dc.brushColor())
}

func (d *RasterDevice) drawLine(w *WMF, record META_LINETO_Record) {
	x1 := w.toAbsoluteX(float64(w.dc.currentX))
	y1 := w.toAbsoluteY(float64(w.dc.currentY))
	x2 := w.toAbsoluteX(float64(record.X))
	y2 := w.toAbsoluteY(float64(record.Y))
	d.strokeLine(x1, y1, x2, y2, w.dc.penColor(), w.dc.penWidth())
	w.dc.currentX = float64(record.X)
	w.dc.currentY = float64(record.Y)
}

func (d *RasterDevice) polyline(w *WMF, record META_POLYLINE_Record) {
	if len(record.APoints) < 2 {
		return
	}
	pc := w.dc.penColor()
	pw := w.dc.penWidth()
	for i := 1; i < len(record.APoints); i++ {
		x1 := w.toAbsoluteX(float64(record.APoints[i-1].X))
		y1 := w.toAbsoluteY(float64(record.APoints[i-1].Y))
		x2 := w.toAbsoluteX(float64(record.APoints[i].X))
		y2 := w.toAbsoluteY(float64(record.APoints[i].Y))
		d.strokeLine(x1, y1, x2, y2, pc, pw)
	}
}

func (d *RasterDevice) drawPolygon(w *WMF, record META_POLYGON_Record) {
	if len(record.APoints) < 3 {
		return
	}
	if w.dc.brush.BrushStyle == BS_NULL {
		return
	}
	d.fillPolygons(w, [][][2]float64{d.absPoints(w, record.APoints)}, w.dc.brushColor(), w.dc.polyfillmode != WINDING)
}

func (d *RasterDevice) drawPolypolygon(w *WMF, record META_POLYPOLYGON_Record) {
	if w.dc.brush.BrushStyle == BS_NULL {
		return
	}
	polys := make([][][2]float64, 0, len(record.PolyPolygon.aPoints))
	for _, pts := range record.PolyPolygon.aPoints {
		if len(pts) < 3 {
			continue
		}
		polys = append(polys, d.absPoints(w, pts))
	}
	if len(polys) == 0 {
		return
	}
	// All sub-polygons of one META_POLYPOLYGON form a single path: in ALTERNATE
	// (even-odd) mode overlapping sub-polygons must cancel out, not union.
	d.fillPolygons(w, polys, w.dc.brushColor(), w.dc.polyfillmode != WINDING)
}

// absPoints converts record points from logical units to device pixels.
func (d *RasterDevice) absPoints(w *WMF, pts []PointS) [][2]float64 {
	out := make([][2]float64, len(pts))
	for i, p := range pts {
		out[i] = [2]float64{w.toAbsoluteX(float64(p.X)), w.toAbsoluteY(float64(p.Y))}
	}
	return out
}

// fillPolygons rasterises a path made of one or more closed sub-polygons using a
// scanline fill, honouring the GDI fill-rule (ALTERNATE = even-odd, WINDING =
// nonzero).
//
// The previous implementation filled a triangle fan from the first vertex, which
// is only correct for convex polygons. The decorative banners here are flattened
// EPS: every "stroke" is emitted as a concave outline band, so a fan fill turned
// the thin outlines of the dice / snowflake into solid blobs. It also filled each
// META_POLYPOLYGON sub-polygon separately with Over, so even-odd cancellation
// between overlapping sub-polygons never happened.
func (d *RasterDevice) fillPolygons(w *WMF, polys [][][2]float64, c color.RGBA, evenOdd bool) {
	if d.img == nil {
		return
	}
	b := d.img.Bounds()
	minY, maxY := math.Inf(1), math.Inf(-1)
	for _, poly := range polys {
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
				d.fillSpan(y, xs[i].x, xs[i+1].x, c, b)
			}
			continue
		}
		wind := 0
		for i := 0; i+1 < len(xs); i++ {
			wind += xs[i].dir
			if wind != 0 {
				d.fillSpan(y, xs[i].x, xs[i+1].x, c, b)
			}
		}
	}
}

// fillSpan fills pixels whose centre lies in [xa, xb) on row y.
func (d *RasterDevice) fillSpan(y int, xa, xb float64, c color.RGBA, b image.Rectangle) {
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
		d.img.SetRGBA(x, y, c)
	}
}

func (d *RasterDevice) drawRectangle(w *WMF, record META_RECTANGLE_Record) {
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
	d.fillWithBrush(w, x1, y1, x2, y2)
	d.strokeRect(x1, y1, x2, y2, w.dc.penColor(), w.dc.penWidth())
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
	// Approximate rounded rect as a filled rect.
	rec := META_RECTANGLE_Record{
		LeftRect: record.LeftRect, TopRect: record.TopRect,
		RightRect: record.RightRect, BottomRect: record.BottomRect,
	}
	d.drawRectangle(w, rec)
}

func (d *RasterDevice) drawArc(w *WMF, record META_ARC_Record) {
	// Approximate arc with bounding ellipse stroke as line segments (coarse).
	d.drawEllipse(w, META_ELLIPSE_Record{
		LeftRect: record.LeftRect, TopRect: record.TopRect,
		RightRect: record.RightRect, BottomRect: record.BottomRect,
	})
}

func (d *RasterDevice) drawChord(w *WMF, record META_CHORD_Record) {
	d.drawEllipse(w, META_ELLIPSE_Record{
		LeftRect: record.LeftRect, TopRect: record.TopRect,
		RightRect: record.RightRect, BottomRect: record.BottomRect,
	})
}

func (d *RasterDevice) drawPie(w *WMF, record META_PIE_Record) {
	d.drawEllipse(w, META_ELLIPSE_Record{
		LeftRect: record.LeftRect, TopRect: record.TopRect,
		RightRect: record.RightRect, BottomRect: record.BottomRect,
	})
}

func (d *RasterDevice) drawPixel(w *WMF, record META_SETPIXEL_Record) {
	x := w.toAbsoluteX(float64(record.X))
	y := w.toAbsoluteY(float64(record.Y))
	d.fillRect(x, y, x+1, y+1, colorRefToRGBA(record.ColorRef))
}

func (d *RasterDevice) patBlt(w *WMF, record META_PATBLT_Record) {
	x1 := w.toAbsoluteX(float64(record.XLeft))
	y1 := w.toAbsoluteY(float64(record.YLeft))
	x2 := w.toAbsoluteX(float64(record.XLeft + record.Width))
	y2 := w.toAbsoluteY(float64(record.YLeft + record.Height))
	c := w.dc.brushColor()
	switch record.RasterOperation {
	case ropBLACKNESS:
		c = color.RGBA{A: 255}
	case ropWHITENESS:
		c = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	default:
		// A hollow brush makes PATBLT a no-op (unless the ROP overrides the brush).
		if w.dc.brush.BrushStyle == BS_NULL {
			return
		}
	}
	d.fillRect(x1, y1, x2, y2, c)
}

func (d *RasterDevice) bmpDraw(w *WMF, record META_STRETCHDIB_Record) {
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
	xdraw.BiLinear.Scale(d.img, dst, src, src.Bounds(), xdraw.Over, nil)
}

func (d *RasterDevice) drawText(w *WMF, record META_EXTTEXTOUT_Record) {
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
	draw.Draw(d.img, r, &image.Uniform{C: c}, image.Point{}, draw.Over)
}

func (d *RasterDevice) strokeRect(x1, y1, x2, y2 float64, c color.RGBA, w float64) {
	d.strokeLine(x1, y1, x2, y1, c, w)
	d.strokeLine(x2, y1, x2, y2, c, w)
	d.strokeLine(x2, y2, x1, y2, c, w)
	d.strokeLine(x1, y2, x1, y1, c, w)
}

func (d *RasterDevice) strokeLine(x1, y1, x2, y2 float64, c color.RGBA, width float64) {
	if d.img == nil {
		return
	}
	if width < 1 {
		width = 1
	}
	dx := x2 - x1
	dy := y2 - y1
	steps := int(math.Max(math.Abs(dx), math.Abs(dy)))
	if steps < 1 {
		steps = 1
	}
	hw := width / 2
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := x1 + dx*t
		y := y1 + dy*t
		d.fillRect(x-hw, y-hw, x+hw, y+hw, c)
	}
}

func (d *RasterDevice) fillTriangle(x1, y1, x2, y2, x3, y3 float64, c color.RGBA) {
	minX := int(math.Min(x1, math.Min(x2, x3)))
	maxX := int(math.Max(x1, math.Max(x2, x3)))
	minY := int(math.Min(y1, math.Min(y2, y3)))
	maxY := int(math.Max(y1, math.Max(y2, y3)))
	b := d.img.Bounds()
	for y := minY; y <= maxY; y++ {
		if y < b.Min.Y || y >= b.Max.Y {
			continue
		}
		for x := minX; x <= maxX; x++ {
			if x < b.Min.X || x >= b.Max.X {
				continue
			}
			if pointInTriangle(float64(x)+0.5, float64(y)+0.5, x1, y1, x2, y2, x3, y3) {
				d.img.SetRGBA(x, y, c)
			}
		}
	}
}

func pointInTriangle(px, py, x1, y1, x2, y2, x3, y3 float64) bool {
	sign := func(ax, ay, bx, by, cx, cy float64) float64 {
		return (px-cx)*(by-cy) - (bx-cx)*(py-cy)
	}
	b1 := sign(px, py, x1, y1, x2, y2) < 0
	b2 := sign(px, py, x2, y2, x3, y3) < 0
	b3 := sign(px, py, x3, y3, x1, y1) < 0
	return b1 == b2 && b2 == b3
}

func (dc *wmfDc) brushColor() color.RGBA {
	if dc.brush.ColorRef.Red|dc.brush.ColorRef.Green|dc.brush.ColorRef.Blue != 0 {
		return colorRefToRGBA(dc.brush.ColorRef)
	}
	if dc.fillColor.Red|dc.fillColor.Green|dc.fillColor.Blue != 0 {
		return colorRefToRGBA(dc.fillColor)
	}
	return color.RGBA{R: 0, G: 0, B: 0, A: 255}
}

func (dc *wmfDc) penColor() color.RGBA {
	return colorRefToRGBA(dc.pen.ColorRef)
}

func (dc *wmfDc) penWidth() float64 {
	if dc.pen.Width.X > 0 {
		return float64(dc.pen.Width.X)
	}
	return 1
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
