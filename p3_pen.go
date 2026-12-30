package wmf

import "image/color"

// p3BrushKind classifies a LogBrush style for playback.
type p3BrushKind int

const (
	p3BrushNone p3BrushKind = iota
	p3BrushSolid
	p3BrushHatch
	p3BrushDefaultSolid
)

func p3ClassifyBrush(style uint16) p3BrushKind {
	switch style {
	case BS_NULL:
		return p3BrushNone
	case BS_SOLID:
		return p3BrushSolid
	case BS_HATCHED:
		return p3BrushHatch
	default:
		// BS_PATTERN / BS_DIBPATTERN / unknown styles fall back to a default
		// solid black brush (MS-WMF 2.2.1.1 / META_CREATEBRUSHINDIRECT).
		return p3BrushDefaultSolid
	}
}

// p3BrushForeground returns the foreground colour of a BS_HATCHED brush.
func p3BrushForeground(dc *wmfDc) (r, g, b uint8) {
	c := dc.brush.ColorRef
	return c.Red, c.Green, c.Blue
}

// p3BrushBackground is the DC background colour used by opaque hatched fills.
func p3BrushBackground(dc *wmfDc) color.RGBA {
	return colorRefToRGBA(dc.fillColor)
}

func p3BrushOpaque(dc *wmfDc) bool {
	return dc.fillMode == OPAQUE
}

// p3HatchStyle clamps unknown hatch indices to HS_HORIZONTAL.
func p3HatchStyle(hatch uint16) uint16 {
	if hatch > HS_DIAGCROSS {
		return HS_HORIZONTAL
	}
	return hatch
}

// p3HatchHit reports whether the device pixel (x, y) is painted with the
// hatch foreground colour. The 8x8 pattern is anchored at the device origin.
func p3HatchHit(hatch uint16, x, y int) bool {
	fx := ((x % 8) + 8) % 8
	fy := ((y % 8) + 8) % 8
	// Pixel rasterisation of the 8x8 tiles emitted by the SVG backend:
	// diagDown is the tile M0 0 L8 8 (fx == fy), diagUp is M0 1 L1 0 M1 8 L8 1
	// (fx+fy == 1 or 9, i.e. fx+fy congruent to 1 mod 8).
	diagDown := (fx-fy+8)%8 == 0
	diagUp := (fx+fy+7)%8 == 0
	switch p3HatchStyle(hatch) {
	case HS_VERTICAL:
		return fx == 0
	case HS_FDIAGONAL:
		return diagDown
	case HS_BDIAGONAL:
		return diagUp
	case HS_CROSS:
		return fx == 0 || fy == 0
	case HS_DIAGCROSS:
		return diagDown || diagUp
	default:
		return fy == 0
	}
}

func p3PenVisible(style uint16) bool {
	return style&PS_STYLE_MASK != PS_NULL
}

// p3PenWidth returns the stroke width in device units. Width.X <= 0 is a
// cosmetic hairline: exactly one device unit, unaffected by canvas scaling.
func p3PenWidth(w *WMF, dc *wmfDc) float64 {
	if !p3PenVisible(dc.pen.PenStyle) {
		return 0
	}
	if dc.pen.Width.X <= 0 {
		return 1
	}
	lw := float64(dc.pen.Width.X)
	if w != nil && w.scale > 0 && w.scale != 1 {
		lw *= w.scale
	}
	if lw < 1 {
		lw = 1
	}
	return lw
}

// p3PenDashPattern converts a 16-bit PenStyle into an on/off pattern. The WMF
// CREATEPENINDIRECT record carries no dash array, so PS_USERSTYLE degrades to a
// solid line (documented in the coverage gaps).
func p3PenDashPattern(style uint16, width float64) []float64 {
	u := width
	if u < 1 {
		u = 1
	}
	switch style & PS_STYLE_MASK {
	case PS_DASH:
		return []float64{3 * u, 2 * u}
	case PS_DOT, PS_ALTERNATE:
		return []float64{u, 2 * u}
	case PS_DASHDOT:
		return []float64{3 * u, 2 * u, u, 2 * u}
	case PS_DASHDOTDOT:
		return []float64{3 * u, 2 * u, u, 2 * u, u, 2 * u}
	default:
		return nil
	}
}

// p3LineCapCode maps PS_ENDCAP_* to the RenderDevice cap code
// (0=flat/butt, 1=round, 2=square).
func p3LineCapCode(style uint16) int {
	switch style & PS_ENDCAP_MASK {
	case PS_ENDCAP_FLAT:
		return 0
	case PS_ENDCAP_SQUARE:
		return 2
	default:
		return 1
	}
}

// p3LineJoinCode maps PS_JOIN_* to the RenderDevice join code
// (0=miter, 1=round, 2=bevel).
func p3LineJoinCode(style uint16) int {
	switch style & PS_JOIN_MASK {
	case PS_JOIN_MITER:
		return 0
	case PS_JOIN_BEVEL:
		return 2
	default:
		return 1
	}
}

func p3PolygonEvenOdd(dc *wmfDc) bool {
	return dc.polyfillmode != WINDING
}

// p3Paint describes how a filled region is coloured: a solid colour or an
// 8x8 hatched pattern with an optional background.
type p3Paint struct {
	isHatch bool
	solid   color.RGBA
	fg, bg  color.RGBA
	opaque  bool
	hatch   uint16
}

func p3SolidPaint(c color.RGBA) p3Paint {
	return p3Paint{solid: c}
}

// pixel returns the colour for a device pixel and whether it is painted.
func (p p3Paint) pixel(x, y int) (color.RGBA, bool) {
	if !p.isHatch {
		return p.solid, true
	}
	if p3HatchHit(p3HatchStyle(p.hatch), x, y) {
		return p.fg, true
	}
	if p.opaque {
		return p.bg, true
	}
	return color.RGBA{}, false
}

// p3RasterPaint resolves the current DC brush into a paintable description.
func p3RasterPaint(dc *wmfDc) (p3Paint, bool) {
	switch p3ClassifyBrush(dc.brush.BrushStyle) {
	case p3BrushNone:
		return p3Paint{}, false
	case p3BrushSolid:
		return p3SolidPaint(colorRefToRGBA(dc.brush.ColorRef)), true
	case p3BrushHatch:
		r, g, b := p3BrushForeground(dc)
		return p3Paint{
			isHatch: true,
			fg:      color.RGBA{R: r, G: g, B: b, A: 255},
			bg:      p3BrushBackground(dc),
			opaque:  p3BrushOpaque(dc),
			hatch:   p3HatchStyle(dc.brush.BrushHatch),
		}, true
	default:
		return p3SolidPaint(color.RGBA{A: 255}), true
	}
}
