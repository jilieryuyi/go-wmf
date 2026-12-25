package wmf

import (
	"io"
)

// Svg converts WMF playback to SVG via the render package (render.SVGDevice).
// It keeps the historical NewSvg(writer) API while delegating drawing to RenderBackend.
type Svg struct {
	backend *RenderBackend
	out     io.Writer
}

type SvgOption func(s *Svg)

func WithMaxWidth(w float64) SvgOption {
	return func(s *Svg) {
		s.backend.maxW = w
	}
}

func WithMaxHeight(h float64) SvgOption {
	return func(s *Svg) {
		s.backend.maxH = h
	}
}

// NewSvg creates an SVG playback device that writes SVG bytes to buf on deviceEnd.
func NewSvg(buf io.Writer, opts ...SvgOption) *Svg {
	s := &Svg{
		backend: NewSVGBackend(),
		out:     buf,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *Svg) SetMaxWidth(w float64)  { s.backend.SetMaxWidth(w) }
func (s *Svg) SetMaxHeight(h float64) { s.backend.SetMaxHeight(h) }
func (s *Svg) GetMaxWidth() float64   { return s.backend.GetMaxWidth() }
func (s *Svg) GetMaxHeight() float64  { return s.backend.GetMaxHeight() }

func (s *Svg) deviceBegin(w *WMF) { s.backend.deviceBegin(w) }

func (s *Svg) deviceEnd() {
	s.backend.deviceEnd()
	if s.out != nil && len(s.backend.result) > 0 {
		_, _ = s.out.Write(s.backend.result)
	}
}

func (s *Svg) drawEllipse(w *WMF, record META_ELLIPSE_Record) {
	s.backend.drawEllipse(w, record)
}
func (s *Svg) drawLine(w *WMF, record META_LINETO_Record) { s.backend.drawLine(w, record) }
func (s *Svg) polyline(w *WMF, record META_POLYLINE_Record) {
	s.backend.polyline(w, record)
}
func (s *Svg) drawPolygon(w *WMF, record META_POLYGON_Record) {
	s.backend.drawPolygon(w, record)
}
func (s *Svg) drawPolypolygon(w *WMF, record META_POLYPOLYGON_Record) {
	s.backend.drawPolypolygon(w, record)
}
func (s *Svg) drawRectangle(w *WMF, record META_RECTANGLE_Record) {
	s.backend.drawRectangle(w, record)
}
func (s *Svg) drawRoundRect(w *WMF, record META_ROUNDRECT_Record) {
	s.backend.drawRoundRect(w, record)
}
func (s *Svg) drawArc(w *WMF, record META_ARC_Record)     { s.backend.drawArc(w, record) }
func (s *Svg) drawChord(w *WMF, record META_CHORD_Record) { s.backend.drawChord(w, record) }
func (s *Svg) drawPie(w *WMF, record META_PIE_Record)     { s.backend.drawPie(w, record) }
func (s *Svg) drawPixel(w *WMF, record META_SETPIXEL_Record) {
	s.backend.drawPixel(w, record)
}
func (s *Svg) patBlt(w *WMF, record META_PATBLT_Record) { s.backend.patBlt(w, record) }
func (s *Svg) bmpDraw(w *WMF, record META_STRETCHDIB_Record) {
	s.backend.bmpDraw(w, record)
}
func (s *Svg) drawText(w *WMF, text META_EXTTEXTOUT_Record) {
	s.backend.drawText(w, text)
}

var _ Device = (*Svg)(nil)
var _ Device = (*RenderBackend)(nil)
