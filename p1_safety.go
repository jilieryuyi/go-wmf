package wmf

import (
	"encoding/binary"
	"fmt"
	"io"
)

// Limits configures resource limits applied while parsing a WMF metafile.
type Limits struct {
	MaxInputBytes     int
	MaxRecords        int
	MaxRecordBytes    int
	MaxObjects        int
	MaxDCStack        int
	MaxPaletteEntries int
	MaxPoints         int
	MaxStringLength   int
	MaxEscapeBytes    int
	MaxDIBBytes       int
	MaxDIBPixels      int
}

// DefaultLimits returns the default parser resource limits.
func DefaultLimits() Limits {
	return defaultLimits()
}

func defaultLimits() Limits {
	return Limits{
		MaxInputBytes:     64 << 20,
		MaxRecords:        1_000_000,
		MaxRecordBytes:    64 << 20,
		MaxObjects:        65535,
		MaxDCStack:        1024,
		MaxPaletteEntries: 65535,
		MaxPoints:         1 << 20,
		MaxStringLength:   65535,
		MaxEscapeBytes:    65535,
		MaxDIBBytes:       64 << 20,
		MaxDIBPixels:      1 << 26,
	}
}

func (l Limits) normalized() Limits {
	d := defaultLimits()
	if l.MaxInputBytes <= 0 {
		l.MaxInputBytes = d.MaxInputBytes
	}
	if l.MaxRecords <= 0 {
		l.MaxRecords = d.MaxRecords
	}
	if l.MaxRecordBytes <= 0 {
		l.MaxRecordBytes = d.MaxRecordBytes
	}
	if l.MaxObjects <= 0 {
		l.MaxObjects = d.MaxObjects
	}
	if l.MaxDCStack <= 0 {
		l.MaxDCStack = d.MaxDCStack
	}
	if l.MaxPaletteEntries <= 0 {
		l.MaxPaletteEntries = d.MaxPaletteEntries
	}
	if l.MaxPoints <= 0 {
		l.MaxPoints = d.MaxPoints
	}
	if l.MaxStringLength <= 0 {
		l.MaxStringLength = d.MaxStringLength
	}
	if l.MaxEscapeBytes <= 0 {
		l.MaxEscapeBytes = d.MaxEscapeBytes
	}
	if l.MaxDIBBytes <= 0 {
		l.MaxDIBBytes = d.MaxDIBBytes
	}
	if l.MaxDIBPixels <= 0 {
		l.MaxDIBPixels = d.MaxDIBPixels
	}
	return l
}

// Diagnostic describes a non-fatal issue found while parsing in compatible mode.
type Diagnostic struct {
	Severity string
	Offset   int64
	Index    int
	Function uint16
	Name     string
	Message  string
}

type wmfSafety struct {
	strict bool
	limits Limits

	headerDiag []Diagnostic
	recordDiag []Diagnostic

	hasPlaceable bool
	declaredEnd  int64

	maxRecordWords uint32
	recordsSeen    int

	curOffset     int64
	curIndex      int
	curFunction   uint16
	curRecordSize uint32
	pendingErr    error
}

// RecordError wraps a parser error with record location information.
type RecordError struct {
	Offset   int64
	Index    int
	Function uint16
	Name     string
	Err      error
}

func (e *RecordError) Error() string {
	where := fmt.Sprintf("record %d at offset %d (function 0x%04X)", e.Index, e.Offset, e.Function)
	if e.Name != "" {
		where = fmt.Sprintf("record %d at offset %d (%s)", e.Index, e.Offset, e.Name)
	}
	if e.Err == nil {
		return "wmf: " + where
	}
	return "wmf: " + where + ": " + e.Err.Error()
}

func (e *RecordError) Unwrap() error {
	return e.Err
}

// WithStrict enables strict validation.
func WithStrict() Option {
	return func(w *WMF) {
		w.safety.strict = true
	}
}

// WithStrictMode enables or disables strict validation.
func WithStrictMode(strict bool) Option {
	return func(w *WMF) {
		w.safety.strict = strict
	}
}

// WithLimits overrides parser resource limits.
func WithLimits(limits Limits) Option {
	return func(w *WMF) {
		w.safety.limits = limits.normalized()
	}
}

// Diagnostics returns diagnostics collected in compatible mode.
func (w *WMF) Diagnostics() []Diagnostic {
	out := make([]Diagnostic, 0, len(w.safety.headerDiag)+len(w.safety.recordDiag))
	out = append(out, w.safety.headerDiag...)
	out = append(out, w.safety.recordDiag...)
	return out
}

func (w *WMF) addHeaderDiag(offset int64, msg string) {
	w.safety.headerDiag = append(w.safety.headerDiag, Diagnostic{
		Severity: "warning",
		Offset:   offset,
		Index:    -1,
		Name:     "header",
		Message:  msg,
	})
}

func (w *WMF) addRecordDiag(offset int64, index int, function uint16, msg string) {
	w.safety.recordDiag = append(w.safety.recordDiag, Diagnostic{
		Severity: "warning",
		Offset:   offset,
		Index:    index,
		Function: function,
		Name:     fmt.Sprintf("0x%04X", function),
		Message:  msg,
	})
}

func (w *WMF) headerCheck(offset int64, msg string) error {
	if w.safety.strict {
		return fmt.Errorf("wmf header at offset %d: %s", offset, msg)
	}
	w.addHeaderDiag(offset, msg)
	return nil
}

func (w *WMF) recordInvalid(msg string) error {
	if w.safety.strict {
		return fmt.Errorf("%s", msg)
	}
	w.addRecordDiag(w.safety.curOffset, w.safety.curIndex, w.safety.curFunction, msg)
	return nil
}

func (w *WMF) newRecordError(offset int64, index int, function uint16, err error) error {
	if err == nil {
		return nil
	}
	if _, ok := err.(*RecordError); ok {
		return err
	}
	return &RecordError{
		Offset:   offset,
		Index:    index,
		Function: function,
		Name:     fmt.Sprintf("0x%04X", function),
		Err:      err,
	}
}

func (w *WMF) placeableChecksum() uint16 {
	return uint16(w.Header.Key) ^ uint16(w.Header.Key>>16) ^ w.Header.HWmf ^
		uint16(w.Header.BoundingBox.Left) ^ uint16(w.Header.BoundingBox.Top) ^
		uint16(w.Header.BoundingBox.Right) ^ uint16(w.Header.BoundingBox.Bottom) ^
		w.Header.Inch ^ uint16(w.Header.Reserved) ^ uint16(w.Header.Reserved>>16)
}

func (w *WMF) validateHeader() error {
	var headerStart int64
	if w.safety.hasPlaceable {
		headerStart = 22
		if want := w.placeableChecksum(); w.Header.Checksum != want {
			if err := w.headerCheck(20, fmt.Sprintf("placeable checksum mismatch: got 0x%04X, want 0x%04X", w.Header.Checksum, want)); err != nil {
				return err
			}
		}
		if w.Header.HWmf != 0 {
			if err := w.headerCheck(4, fmt.Sprintf("placeable HWmf must be 0, got 0x%04X", w.Header.HWmf)); err != nil {
				return err
			}
		}
		width := int64(int32(w.Header.BoundingBox.Right) - int32(w.Header.BoundingBox.Left))
		height := int64(int32(w.Header.BoundingBox.Bottom) - int32(w.Header.BoundingBox.Top))
		if width < 0 {
			width = -width
		}
		if height < 0 {
			height = -height
		}
		if width == 0 || height == 0 {
			if err := w.headerCheck(6, "placeable bounding box has zero width or height"); err != nil {
				return err
			}
		}
		if w.Header.Inch == 0 {
			if err := w.headerCheck(14, "placeable inch must be greater than zero"); err != nil {
				return err
			}
		}
		if w.Header.Reserved != 0 {
			if err := w.headerCheck(16, fmt.Sprintf("placeable reserved field must be 0, got 0x%08X", w.Header.Reserved)); err != nil {
				return err
			}
		}
	}
	if w.Header.Type != MEMORYMETAFILE && w.Header.Type != DISKMETAFILE {
		if err := w.headerCheck(headerStart, fmt.Sprintf("invalid metafile type %d", w.Header.Type)); err != nil {
			return err
		}
	}
	if w.Header.Version != 0x0300 {
		if err := w.headerCheck(headerStart+4, fmt.Sprintf("unsupported metafile version 0x%04X", w.Header.Version)); err != nil {
			return err
		}
	}
	if w.Header.NumberOfMembers != 0 {
		if err := w.headerCheck(headerStart+16, fmt.Sprintf("number of members must be 0, got %d", w.Header.NumberOfMembers)); err != nil {
			return err
		}
	}
	if w.Header.MaxRecord < 3 {
		if err := w.headerCheck(headerStart+12, fmt.Sprintf("max record size %d is smaller than the minimum record size", w.Header.MaxRecord)); err != nil {
			return err
		}
	}
	totalWords := uint32(w.Header.SizeLow) | uint32(w.Header.SizeHigh)<<16
	if w.safety.hasPlaceable {
		w.safety.declaredEnd = 22 + int64(totalWords)*2
	} else {
		w.safety.declaredEnd = int64(totalWords) * 2
	}
	if w.safety.declaredEnd > int64(w.r.Size()) {
		if err := w.headerCheck(headerStart+8, fmt.Sprintf("declared metafile size %d exceeds input size %d", w.safety.declaredEnd, w.r.Size())); err != nil {
			return err
		}
	}
	return nil
}

func (w *WMF) validateDIB(dib []byte) error {
	if len(dib) < 4 {
		return fmt.Errorf("dib too short: %d bytes", len(dib))
	}
	headerSize := binary.LittleEndian.Uint32(dib[0:4])
	if headerSize == 12 {
		if len(dib) < 12 {
			return fmt.Errorf("core dib header truncated: %d bytes", len(dib))
		}
		width := int64(binary.LittleEndian.Uint16(dib[4:6]))
		height := int64(binary.LittleEndian.Uint16(dib[6:8]))
		if width <= 0 || height <= 0 {
			return fmt.Errorf("invalid core dib dimensions %dx%d", width, height)
		}
		if width*height > int64(w.safety.limits.MaxDIBPixels) {
			return fmt.Errorf("dib pixel count %d exceeds limit %d", width*height, w.safety.limits.MaxDIBPixels)
		}
		return nil
	}
	if len(dib) < 36 {
		return fmt.Errorf("dib info header truncated: %d bytes", len(dib))
	}
	width := int64(int32(binary.LittleEndian.Uint32(dib[4:8])))
	height := int64(int32(binary.LittleEndian.Uint32(dib[8:12])))
	if width < 0 {
		width = -width
	}
	if height < 0 {
		height = -height
	}
	if width == 0 || height == 0 {
		return fmt.Errorf("invalid dib dimensions %dx%d", width, height)
	}
	if width*height > int64(w.safety.limits.MaxDIBPixels) {
		return fmt.Errorf("dib pixel count %d exceeds limit %d", width*height, w.safety.limits.MaxDIBPixels)
	}
	return nil
}

func (w *WMF) checkDIB(dib []byte) (bool, error) {
	if err := w.validateDIB(dib); err != nil {
		if w.safety.strict {
			return false, fmt.Errorf("invalid DIB: %w", err)
		}
		w.addRecordDiag(w.safety.curOffset, w.safety.curIndex, w.safety.curFunction, "invalid DIB: "+err.Error())
		return false, nil
	}
	return true, nil
}

func (w *WMF) resetRecordState() {
	w.safety.recordDiag = nil
	w.safety.recordsSeen = 0
	w.safety.maxRecordWords = 0
	w.safety.pendingErr = nil
}

func (w *WMF) readFull(buf []byte) error {
	if len(buf) == 0 {
		return nil
	}
	if len(buf) > w.r.Len() {
		return io.ErrUnexpectedEOF
	}
	_, err := io.ReadFull(w.r, buf)
	return err
}

func (w *WMF) recordRemaining() int64 {
	end := w.safety.curOffset + int64(w.safety.curRecordSize)*2
	pos := int64(w.r.Size()) - int64(w.r.Len())
	return end - pos
}
