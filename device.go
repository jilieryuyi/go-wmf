package wmf

type Device interface {
	deviceBegin(w *WMF)
	deviceEnd()
	drawEllipse(w *WMF, record META_ELLIPSE_Record)
	drawLine(w *WMF, record META_LINETO_Record)
	polyline(w *WMF, record META_POLYLINE_Record)
	drawPolygon(w *WMF, record META_POLYGON_Record)
	drawPolypolygon(w *WMF, record META_POLYPOLYGON_Record)
	drawRectangle(w *WMF, record META_RECTANGLE_Record)
	drawRoundRect(w *WMF, record META_ROUNDRECT_Record)
	drawArc(w *WMF, record META_ARC_Record)
	drawChord(w *WMF, record META_CHORD_Record)
	drawPie(w *WMF, record META_PIE_Record)
	drawPixel(w *WMF, record META_SETPIXEL_Record)
	patBlt(w *WMF, record META_PATBLT_Record)
	bmpDraw(w *WMF, record META_STRETCHDIB_Record)
	drawText(w *WMF, text META_EXTTEXTOUT_Record)
	fillRegion(w *WMF, region p4Region, brush LogBrush)
	frameRegion(w *WMF, region p4Region, brush LogBrush, height int16, width int16)
	invertRegion(w *WMF, region p4Region)
	paintRegion(w *WMF, region p4Region)
	floodFill(w *WMF, record META_FLOODFILL_Record)
	extFloodFill(w *WMF, record META_EXTFLOODFILL_Record)
	SetMaxWidth(w float64)
	SetMaxHeight(h float64)
	GetMaxWidth() float64
	GetMaxHeight() float64
}
