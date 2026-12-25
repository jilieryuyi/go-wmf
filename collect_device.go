package wmf

import "image"

// BitmapCollector is a WMF device that retains the largest embedded DIB bitmap.
type BitmapCollector struct {
	maxW, maxH float64
	best       image.Image
	bestArea   int
}

func NewBitmapCollector(maxW, maxH float64) *BitmapCollector {
	return &BitmapCollector{maxW: maxW, maxH: maxH}
}

func (c *BitmapCollector) Image() image.Image { return c.best }

func (c *BitmapCollector) deviceBegin(w *WMF)                                     {}
func (c *BitmapCollector) deviceEnd()                                             {}
func (c *BitmapCollector) drawEllipse(w *WMF, record META_ELLIPSE_Record)         {}
func (c *BitmapCollector) drawLine(w *WMF, record META_LINETO_Record)             {}
func (c *BitmapCollector) polyline(w *WMF, record META_POLYLINE_Record)           {}
func (c *BitmapCollector) drawPolygon(w *WMF, record META_POLYGON_Record)         {}
func (c *BitmapCollector) drawPolypolygon(w *WMF, record META_POLYPOLYGON_Record) {}
func (c *BitmapCollector) drawRectangle(w *WMF, record META_RECTANGLE_Record)     {}
func (c *BitmapCollector) drawRoundRect(w *WMF, record META_ROUNDRECT_Record)     {}
func (c *BitmapCollector) drawArc(w *WMF, record META_ARC_Record)                 {}
func (c *BitmapCollector) drawChord(w *WMF, record META_CHORD_Record)             {}
func (c *BitmapCollector) drawPie(w *WMF, record META_PIE_Record)                 {}
func (c *BitmapCollector) drawPixel(w *WMF, record META_SETPIXEL_Record)          {}
func (c *BitmapCollector) patBlt(w *WMF, record META_PATBLT_Record)               {}
func (c *BitmapCollector) drawText(w *WMF, text META_EXTTEXTOUT_Record)           {}

func (c *BitmapCollector) SetMaxWidth(w float64)  { c.maxW = w }
func (c *BitmapCollector) SetMaxHeight(h float64) { c.maxH = h }
func (c *BitmapCollector) GetMaxWidth() float64   { return c.maxW }
func (c *BitmapCollector) GetMaxHeight() float64  { return c.maxH }

func (c *BitmapCollector) bmpDraw(w *WMF, record META_STRETCHDIB_Record) {
	img, err := record.Bitmap()
	if err != nil || img == nil {
		return
	}
	b := img.Bounds()
	area := b.Dx() * b.Dy()
	if area > c.bestArea {
		c.bestArea = area
		c.best = img
	}
}

// LargestBitmap plays back a WMF and returns the largest embedded DIB bitmap.
func LargestBitmap(data []byte, maxW, maxH float64) (image.Image, error) {
	col := NewBitmapCollector(maxW, maxH)
	if maxW <= 0 {
		maxW = 4096
	}
	if maxH <= 0 {
		maxH = 4096
	}
	col.SetMaxWidth(maxW)
	col.SetMaxHeight(maxH)
	_, err := NewWMF(data, WithDevice(col))
	if err != nil {
		return nil, err
	}
	return col.Image(), nil
}
