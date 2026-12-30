package wmf

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
)

// SVGDevice is a dependency-free SVG implementation of RenderDevice.
type SVGDevice struct {
	width, height     float64
	dpi               float64
	fill, stroke      color.RGBA
	lineWidth         float64
	lineCap, lineJoin int
	dash              []float64
	hatchRef          string
	patterns          strings.Builder
	patternIDs        map[string]string
	patternSeq        int
	clipSeq           int
	clips             strings.Builder
	clipRef           string
	path              strings.Builder
	elements          strings.Builder
	transform         string
	ended             bool
}

func NewSVGDeviceNoBackdrop() *SVGDevice { return &SVGDevice{} }
func (d *SVGDevice) BeginPage(w, h, dpi float64) {
	d.width, d.height, d.dpi = w, h, dpi
	if d.width <= 0 {
		d.width = 1
	}
	if d.height <= 0 {
		d.height = 1
	}
	d.fill = color.RGBA{0, 0, 0, 255}
	d.stroke = color.RGBA{0, 0, 0, 255}
	d.lineWidth = 1
	d.hatchRef = ""
	d.patterns.Reset()
	d.patternIDs = nil
	d.patternSeq = 0
	d.clipSeq = 0
	d.clips.Reset()
	d.clipRef = ""
}
func (d *SVGDevice) EndPage() { d.ended = true }
func (d *SVGDevice) Concat(a, b, c, e, f, g float64) {
	d.transform += fmt.Sprintf(" matrix(%g %g %g %g %g %g)", a, b, c, e, f, g)
}
func (d *SVGDevice) SetFillRGB(r, g, b float64) {
	d.fill = rgb(r, g, b)
	d.hatchRef = ""
}

// SetHatchFill implements HatchFillDevice with native SVG <pattern> fills.
// The 8x8 tile is anchored at the device origin and uses foreground/background
// colours supplied by the caller.
func (d *SVGDevice) SetHatchFill(hatch uint16, fg, bg color.RGBA, opaque bool) {
	style := p3HatchStyle(hatch)
	key := fmt.Sprintf("%d|%02x%02x%02x|%02x%02x%02x|%t", style, fg.R, fg.G, fg.B, bg.R, bg.G, bg.B, opaque)
	if id, ok := d.patternIDs[key]; ok {
		d.hatchRef = "url(#" + id + ")"
		return
	}
	id := fmt.Sprintf("wmfHatch%d", d.patternSeq)
	d.patternSeq++
	if d.patternIDs == nil {
		d.patternIDs = make(map[string]string)
	}
	d.patternIDs[key] = id
	fmt.Fprintf(&d.patterns, "<pattern id=\"%s\" width=\"8\" height=\"8\" patternUnits=\"userSpaceOnUse\">", id)
	if opaque {
		fmt.Fprintf(&d.patterns, "<rect width=\"8\" height=\"8\" fill=\"%s\"/>", hex(bg))
	}
	fmt.Fprintf(&d.patterns, "<path d=\"%s\" fill=\"none\" stroke=\"%s\" stroke-width=\"1\"/>", hatchTilePath(style), hex(fg))
	d.patterns.WriteString("</pattern>")
	d.hatchRef = "url(#" + id + ")"
}

// hatchTilePath returns the 8x8 tile geometry of a hatch style. Lines pass
// through pixel centres so the vector tile matches p3HatchHit.
func hatchTilePath(style uint16) string {
	const (
		horizontal = "M0 0.5 H8 "
		vertical   = "M0.5 0 V8 "
		down       = "M0 0 L8 8 "
		up         = "M0 1 L1 0 M1 8 L8 1 "
	)
	switch style {
	case HS_VERTICAL:
		return vertical
	case HS_FDIAGONAL:
		return down
	case HS_BDIAGONAL:
		return up
	case HS_CROSS:
		return horizontal + vertical
	case HS_DIAGCROSS:
		return down + up
	default:
		return horizontal
	}
}
func (d *SVGDevice) SetStrokeRGB(r, g, b float64) { d.stroke = rgb(r, g, b) }
func rgb(r, g, b float64) color.RGBA {
	clamp := func(v float64) uint8 {
		if v < 0 {
			v = 0
		}
		if v > 1 {
			v = 1
		}
		return uint8(math.Round(v * 255))
	}
	return color.RGBA{clamp(r), clamp(g), clamp(b), 255}
}
func (d *SVGDevice) SetLineWidth(w float64)         { d.lineWidth = w }
func (d *SVGDevice) SetLineCap(v int)               { d.lineCap = v }
func (d *SVGDevice) SetLineJoin(v int)              { d.lineJoin = v }
func (d *SVGDevice) SetDash(v []float64, _ float64) { d.dash = append([]float64(nil), v...) }
func (d *SVGDevice) MoveTo(x, y float64)            { fmt.Fprintf(&d.path, "M%g %g ", x, y) }
func (d *SVGDevice) LineTo(x, y float64)            { fmt.Fprintf(&d.path, "L%g %g ", x, y) }
func (d *SVGDevice) CurveTo(x1, y1, x2, y2, x3, y3 float64) {
	fmt.Fprintf(&d.path, "C%g %g %g %g %g %g ", x1, y1, x2, y2, x3, y3)
}
func (d *SVGDevice) ClosePath() { d.path.WriteString("Z ") }
func (d *SVGDevice) Rect(x, y, w, h float64) {
	fmt.Fprintf(&d.path, "M%g %g h%g v%g h%g Z ", x, y, w, h, -w)
}
func (d *SVGDevice) style(fill, stroke bool, evenOdd bool) string {
	var s strings.Builder
	if fill {
		fillValue := hex(d.fill)
		if d.hatchRef != "" {
			fillValue = d.hatchRef
		}
		fmt.Fprintf(&s, " fill=\"%s\" fill-rule=\"%s\"", fillValue, map[bool]string{true: "evenodd", false: "nonzero"}[evenOdd])
	} else {
		s.WriteString(" fill=\"none\"")
	}
	if stroke {
		fmt.Fprintf(&s, " stroke=\"%s\" stroke-width=\"%g\"", hex(d.stroke), d.lineWidth)
		caps := []string{"butt", "round", "square"}
		joins := []string{"miter", "round", "bevel"}
		if d.lineCap >= 0 && d.lineCap < len(caps) {
			fmt.Fprintf(&s, " stroke-linecap=\"%s\"", caps[d.lineCap])
		}
		if d.lineJoin >= 0 && d.lineJoin < len(joins) {
			fmt.Fprintf(&s, " stroke-linejoin=\"%s\"", joins[d.lineJoin])
		}
		if len(d.dash) > 0 {
			fmt.Fprintf(&s, " stroke-dasharray=\"%s\"", nums(d.dash))
		}
	}
	return s.String()
}
func (d *SVGDevice) emit(fill, stroke, eo bool) {
	p := strings.TrimSpace(d.path.String())
	if p != "" {
		fmt.Fprintf(&d.elements, "<path d=\"%s\"%s transform=\"%s\"%s/>", p, d.style(fill, stroke, eo), strings.TrimSpace(d.transform), d.clipAttr())
	}
	d.path.Reset()
}
func (d *SVGDevice) Stroke()            { d.emit(false, true, false) }
func (d *SVGDevice) Fill(eo bool)       { d.emit(true, false, eo) }
func (d *SVGDevice) FillStroke(eo bool) { d.emit(true, true, eo) }
func (d *SVGDevice) EndPath()           { d.path.Reset() }
func (d *SVGDevice) DrawImage(img image.Image, a, b, c, e, f, g float64) {
	if img == nil {
		return
	}
	var buf bytes.Buffer
	if png.Encode(&buf, img) != nil {
		return
	}
	x, y := f, g
	w := math.Hypot(a, b)
	h := math.Hypot(c, e)
	fmt.Fprintf(&d.elements, "<image x=\"%g\" y=\"%g\" width=\"%g\" height=\"%g\" href=\"data:image/png;base64,%s\" transform=\"%s\"%s/>", x, y, w, h, base64.StdEncoding.EncodeToString(buf.Bytes()), strings.TrimSpace(d.transform), d.clipAttr())
}
func (d *SVGDevice) DrawText(s string, size float64, fill color.RGBA, a, b, c, e, f, g float64) {
	text := xmlEscape(s)
	fmt.Fprintf(&d.elements, "<text x=\"%g\" y=\"%g\" font-size=\"%g\" fill=\"%s\" transform=\"%s matrix(%g %g %g %g 0 0)\"%s>%s</text>", f, g, size, hex(fill), strings.TrimSpace(d.transform), a, b, c, e, d.clipAttr(), text)
}
func (d *SVGDevice) DrawTextStyled(s string, size float64, fill color.RGBA, font string, bold, italic bool, a, b, c, e, f, g float64) {
	weight := "normal"
	if bold {
		weight = "bold"
	}
	style := "normal"
	if italic {
		style = "italic"
	}
	fmt.Fprintf(&d.elements, "<text x=\"%g\" y=\"%g\" font-size=\"%g\" font-family=\"%s\" font-weight=\"%s\" font-style=\"%s\" fill=\"%s\" transform=\"%s matrix(%g %g %g %g 0 0)\"%s>%s</text>", f, g, size, xmlEscape(font), weight, style, hex(fill), strings.TrimSpace(d.transform), a, b, c, e, d.clipAttr(), xmlEscape(s))
}
func (d *SVGDevice) Bytes(format string) ([]byte, error) {
	if format != "svg" {
		return nil, fmt.Errorf("unsupported SVG output format %q", format)
	}
	var out bytes.Buffer
	fmt.Fprintf(&out, "<svg xmlns=\"http://www.w3.org/2000/svg\" xmlns:xlink=\"http://www.w3.org/1999/xlink\" width=\"%g\" height=\"%g\" viewBox=\"0 0 %g %g\">", d.width, d.height, d.width, d.height)
	if d.patterns.Len() > 0 || d.clips.Len() > 0 {
		out.WriteString("<defs>")
		out.WriteString(d.patterns.String())
		out.WriteString(d.clips.String())
		out.WriteString("</defs>")
	}
	// WMF playback coordinates are Y-up after its device transform; map them to SVG's Y-down space.
	fmt.Fprintf(&out, "<g transform=\"translate(0 %g) scale(1 -1)\">", d.height)
	out.WriteString(d.elements.String())
	out.WriteString("</g></svg>")
	return out.Bytes(), nil
}
func hex(c color.RGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }
func nums(v []float64) string {
	p := make([]string, len(v))
	for i, n := range v {
		p[i] = fmt.Sprint(n)
	}
	return strings.Join(p, ",")
}
func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;", "'", "&apos;").Replace(s)
}

var _ RenderDevice = (*SVGDevice)(nil)
var _ StyledTextDevice = (*SVGDevice)(nil)
var _ HatchFillDevice = (*SVGDevice)(nil)
