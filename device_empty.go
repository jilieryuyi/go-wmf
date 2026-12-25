package wmf

var _ Device = &emptyDevice{}

type emptyDevice struct {
}

func (e *emptyDevice) deviceBegin(w *WMF)                                     {}
func (e *emptyDevice) deviceEnd()                                             {}
func (e *emptyDevice) drawEllipse(w *WMF, record META_ELLIPSE_Record)         {}
func (e *emptyDevice) drawLine(w *WMF, record META_LINETO_Record)             {}
func (e *emptyDevice) polyline(w *WMF, record META_POLYLINE_Record)           {}
func (e *emptyDevice) drawPolygon(w *WMF, record META_POLYGON_Record)         {}
func (e *emptyDevice) drawPolypolygon(w *WMF, record META_POLYPOLYGON_Record) {}
func (e *emptyDevice) drawRectangle(w *WMF, record META_RECTANGLE_Record)     {}
func (e *emptyDevice) drawRoundRect(w *WMF, record META_ROUNDRECT_Record)     {}
func (e *emptyDevice) drawArc(w *WMF, record META_ARC_Record)                 {}
func (e *emptyDevice) drawChord(w *WMF, record META_CHORD_Record)             {}
func (e *emptyDevice) drawPie(w *WMF, record META_PIE_Record)                 {}
func (e *emptyDevice) drawPixel(w *WMF, record META_SETPIXEL_Record)          {}
func (e *emptyDevice) patBlt(w *WMF, record META_PATBLT_Record)               {}
func (e *emptyDevice) bmpDraw(w *WMF, record META_STRETCHDIB_Record)          {}
func (e *emptyDevice) drawText(w *WMF, text META_EXTTEXTOUT_Record)           {}
func (e *emptyDevice) SetMaxWidth(w float64)                                  {}
func (e *emptyDevice) SetMaxHeight(h float64)                                 {}
func (e *emptyDevice) GetMaxWidth() float64                                   { return 1 }
func (e *emptyDevice) GetMaxHeight() float64                                  { return 1 }
