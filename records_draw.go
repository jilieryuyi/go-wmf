package wmf

import (
	"encoding/binary"
)

// Ternary raster ops commonly used by PATBLT / DIB*BLT.
const (
	ropBLACKNESS = 0x00000042
	ropWHITENESS = 0x00FF0062
	ropPATCOPY   = 0x00F00021
	ropSRCCOPY   = 0x00CC0020
)

// META_ARC Record — MS-WMF 2.3.3.1
type META_ARC_Record struct {
	baseRecord
	YEndArc    int16
	XEndArc    int16
	YStartArc  int16
	XStartArc  int16
	BottomRect int16
	RightRect  int16
	TopRect    int16
	LeftRect   int16
}

func (w *WMF) parseMETA_ARC_Record() (Record, error) {
	var record META_ARC_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	if !w.scan {
		w.device.drawArc(w, record)
	}
	return record, nil
}

// META_CHORD Record — MS-WMF 2.3.3.2
type META_CHORD_Record struct {
	baseRecord
	YRadial2   int16
	XRadial2   int16
	YRadial1   int16
	XRadial1   int16
	BottomRect int16
	RightRect  int16
	TopRect    int16
	LeftRect   int16
}

func (w *WMF) parseMETA_CHORD_Record() (Record, error) {
	var record META_CHORD_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	if !w.scan {
		w.device.drawChord(w, record)
	}
	return record, nil
}

// META_PIE Record — MS-WMF 2.3.3.13
type META_PIE_Record struct {
	baseRecord
	YRadial2   int16
	XRadial2   int16
	YRadial1   int16
	XRadial1   int16
	BottomRect int16
	RightRect  int16
	TopRect    int16
	LeftRect   int16
}

func (w *WMF) parseMETA_PIE_Record() (Record, error) {
	var record META_PIE_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	if !w.scan {
		w.device.drawPie(w, record)
	}
	return record, nil
}

// META_ROUNDRECT Record — MS-WMF 2.3.3.18
type META_ROUNDRECT_Record struct {
	baseRecord
	Height     int16
	Width      int16
	BottomRect int16
	RightRect  int16
	TopRect    int16
	LeftRect   int16
}

func (w *WMF) parseMETA_ROUNDRECT_Record() (Record, error) {
	var record META_ROUNDRECT_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	if !w.scan {
		w.device.drawRoundRect(w, record)
	}
	return record, nil
}

// META_SETPIXEL Record — MS-WMF 2.3.3.19
type META_SETPIXEL_Record struct {
	baseRecord
	ColorRef ColorRef
	Y        int16
	X        int16
}

func (w *WMF) parseMETA_SETPIXEL_Record() (Record, error) {
	var record META_SETPIXEL_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	if !w.scan {
		w.device.drawPixel(w, record)
	}
	return record, nil
}

// META_PATBLT Record — MS-WMF 2.3.3.12
type META_PATBLT_Record struct {
	baseRecord
	RasterOperation uint32
	Height          int16
	Width           int16
	YLeft           int16
	XLeft           int16
}

func (w *WMF) parseMETA_PATBLT_Record() (Record, error) {
	var record META_PATBLT_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	if !w.scan {
		w.device.patBlt(w, record)
	}
	return record, nil
}

// META_SELECTPALETTE Record — MS-WMF 2.3.4.11
type META_SELECTPALETTE_Record struct {
	baseRecord
	Palette uint16
}

func (w *WMF) parseMETA_SELECTPALETTE_Record() (Record, error) {
	var record META_SELECTPALETTE_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	if !w.scan && int(record.Palette) < len(w.objects) {
		if obj, ok := w.objects[record.Palette].(META_CREATEPALETTE_Record); ok {
			w.dc.palette = &obj.Palette
		}
	}
	return record, nil
}

// META_INTERSECTCLIPRECT Record — MS-WMF 2.3.5.3
type META_INTERSECTCLIPRECT_Record struct {
	baseRecord
	Bottom int16
	Right  int16
	Top    int16
	Left   int16
}

func (w *WMF) parseMETA_INTERSECTCLIPRECT_Record() (Record, error) {
	var record META_INTERSECTCLIPRECT_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	if !w.scan {
		r := Rect{Left: record.Left, Top: record.Top, Right: record.Right, Bottom: record.Bottom}
		if w.dc.clip != nil {
			w.dc.clip = intersectRect(w.dc.clip, &r)
		} else {
			w.dc.clip = &r
		}
	}
	return record, nil
}

// META_EXCLUDECLIPRECT Record — MS-WMF 2.3.5.2 (parsed; exclude is approximate — clear clip)
type META_EXCLUDECLIPRECT_Record struct {
	baseRecord
	Bottom int16
	Right  int16
	Top    int16
	Left   int16
}

func (w *WMF) parseMETA_EXCLUDECLIPRECT_Record() (Record, error) {
	var record META_EXCLUDECLIPRECT_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	// Full region-difference clip is not modeled; leave existing clip unchanged.
	return record, nil
}

// META_SETTEXTJUSTIFICATION Record — MS-WMF 2.3.5.27
type META_SETTEXTJUSTIFICATION_Record struct {
	baseRecord
	BreakCount uint16
	BreakExtra uint16
}

func (w *WMF) parseMETA_SETTEXTJUSTIFICATION_Record() (Record, error) {
	var record META_SETTEXTJUSTIFICATION_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	if !w.scan {
		w.dc.breakExtra = record.BreakExtra
		w.dc.breakCount = record.BreakCount
	}
	return record, nil
}

// META_DIBSTRETCHBLT Record — MS-WMF 2.3.1.3
type META_DIBSTRETCHBLT_Record struct {
	baseRecord
	RasterOperation uint32
	SrcHeight       int16
	SrcWidth        int16
	YSrc            int16
	XSrc            int16
	DestHeight      int16
	DestWidth       int16
	YDest           int16
	XDest           int16
	dib             []byte
}

func (r META_DIBSTRETCHBLT_Record) toStretchDIB() META_STRETCHDIB_Record {
	return META_STRETCHDIB_Record{
		baseRecord:      r.baseRecord,
		RasterOperation: r.RasterOperation,
		ColorUsage:      DIB_RGB_COLORS,
		SrcHeight:       r.SrcHeight,
		SrcWidth:        r.SrcWidth,
		YSrc:            r.YSrc,
		XSrc:            r.XSrc,
		DestHeight:      r.DestHeight,
		DestWidth:       r.DestWidth,
		yDst:            r.YDest,
		xDst:            r.XDest,
		dib:             r.dib,
	}
}

func (w *WMF) parseMETA_DIBSTRETCHBLT_Record() (Record, error) {
	var record META_DIBSTRETCHBLT_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord); err != nil {
		return nil, err
	}
	payload := int((record.RecordSize - 3) * 2)
	if err := binary.Read(w.r, binary.LittleEndian, &record.RasterOperation); err != nil {
		return nil, err
	}
	payload -= 4
	for _, dst := range []*int16{
		&record.SrcHeight, &record.SrcWidth, &record.YSrc, &record.XSrc,
		&record.DestHeight, &record.DestWidth, &record.YDest, &record.XDest,
	} {
		if err := binary.Read(w.r, binary.LittleEndian, dst); err != nil {
			return nil, err
		}
		payload -= 2
	}
	// Without bitmap: RecordSize is typically 0x0000000C (no DIB).
	if payload > 0 && record.RecordSize > 12 {
		record.dib = make([]byte, payload)
		if err := binary.Read(w.r, binary.LittleEndian, &record.dib); err != nil {
			return nil, err
		}
		if !w.scan {
			w.device.bmpDraw(w, record.toStretchDIB())
		}
	} else if !w.scan {
		// No source bitmap — behave like PATBLT with current brush.
		w.device.patBlt(w, META_PATBLT_Record{
			RasterOperation: record.RasterOperation,
			Height:          record.DestHeight,
			Width:           record.DestWidth,
			YLeft:           record.YDest,
			XLeft:           record.XDest,
		})
	}
	return record, nil
}

// META_DIBBITBLT Record — MS-WMF 2.3.1.2
type META_DIBBITBLT_Record struct {
	baseRecord
	RasterOperation uint32
	YSrc            int16
	XSrc            int16
	Height          int16
	Width           int16
	YDest           int16
	XDest           int16
	dib             []byte
}

func (r META_DIBBITBLT_Record) toStretchDIB() META_STRETCHDIB_Record {
	return META_STRETCHDIB_Record{
		baseRecord:      r.baseRecord,
		RasterOperation: r.RasterOperation,
		ColorUsage:      DIB_RGB_COLORS,
		SrcHeight:       r.Height,
		SrcWidth:        r.Width,
		YSrc:            r.YSrc,
		XSrc:            r.XSrc,
		DestHeight:      r.Height,
		DestWidth:       r.Width,
		yDst:            r.YDest,
		xDst:            r.XDest,
		dib:             r.dib,
	}
}

func (w *WMF) parseMETA_DIBBITBLT_Record() (Record, error) {
	var record META_DIBBITBLT_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord); err != nil {
		return nil, err
	}
	payload := int((record.RecordSize - 3) * 2)
	if err := binary.Read(w.r, binary.LittleEndian, &record.RasterOperation); err != nil {
		return nil, err
	}
	payload -= 4
	for _, dst := range []*int16{
		&record.YSrc, &record.XSrc, &record.Height, &record.Width, &record.YDest, &record.XDest,
	} {
		if err := binary.Read(w.r, binary.LittleEndian, dst); err != nil {
			return nil, err
		}
		payload -= 2
	}
	if payload > 0 && record.RecordSize > 12 {
		record.dib = make([]byte, payload)
		if err := binary.Read(w.r, binary.LittleEndian, &record.dib); err != nil {
			return nil, err
		}
		if !w.scan {
			w.device.bmpDraw(w, record.toStretchDIB())
		}
	} else if !w.scan {
		w.device.patBlt(w, META_PATBLT_Record{
			RasterOperation: record.RasterOperation,
			Height:          record.Height,
			Width:           record.Width,
			YLeft:           record.YDest,
			XLeft:           record.XDest,
		})
	}
	return record, nil
}

func intersectRect(a, b *Rect) *Rect {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	left := a.Left
	if b.Left > left {
		left = b.Left
	}
	top := a.Top
	if b.Top > top {
		top = b.Top
	}
	right := a.Right
	if b.Right < right {
		right = b.Right
	}
	bottom := a.Bottom
	if b.Bottom < bottom {
		bottom = b.Bottom
	}
	if left >= right || top >= bottom {
		return &Rect{}
	}
	return &Rect{Left: left, Top: top, Right: right, Bottom: bottom}
}

func decodeTextString(w *WMF, raw []byte) (string, error) {
	charset := getCharset(w.dc.font.CharSet)
	out, err := ToUTF8(charset, raw)
	if err != nil {
		// Fall back to raw bytes as Latin-1-ish if charset decode fails.
		return string(raw), nil
	}
	return string(out), nil
}

func (w *WMF) parseMETA_TEXTOUT_Record() (Record, error) {
	var record META_TEXTOUT_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord); err != nil {
		return nil, err
	}
	if err := binary.Read(w.r, binary.LittleEndian, &record.StringLength); err != nil {
		return nil, err
	}
	raw := make([]byte, record.StringLength)
	if _, err := w.r.Read(raw); err != nil {
		return nil, err
	}
	if record.StringLength&1 != 0 {
		if _, err := w.r.ReadByte(); err != nil {
			return nil, err
		}
	}
	var yStart, xStart int16
	if err := binary.Read(w.r, binary.LittleEndian, &yStart); err != nil {
		return nil, err
	}
	if err := binary.Read(w.r, binary.LittleEndian, &xStart); err != nil {
		return nil, err
	}
	record.YStart = yStart
	record.XStart = xStart

	str, err := decodeTextString(w, raw)
	if err != nil {
		return nil, err
	}
	record.String = str

	if !w.scan {
		ext := META_EXTTEXTOUT_Record{
			Y:            yStart,
			X:            xStart,
			StringLength: record.StringLength,
			String:       record.String,
		}
		w.Texts = append(w.Texts, Text{Str: record.String, X: xStart, Y: yStart})
		w.device.drawText(w, ext)
	}
	return record, nil
}
