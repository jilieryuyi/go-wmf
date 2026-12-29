package wmf

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runP1SafetySuite covers the P1 safety layer: header validation, record
// framing, resource limits and strict/compatible diagnostics.
func runP1SafetySuite(t *testing.T) {
	t.Run("P1Defaults", p1SuiteDefaults)
	t.Run("P1HeaderStrict", p1SuiteHeaderStrict)
	t.Run("P1HeaderCompatible", p1SuiteHeaderCompatible)
	t.Run("P1RecordErrors", p1SuiteRecordErrors)
	t.Run("P1RecordValidation", p1SuiteRecordValidation)
	t.Run("P1DIBDirect", p1SuiteDIBDirect)
	t.Run("P1DIBRecords", p1SuiteDIBRecords)
	t.Run("P1Limits", p1SuiteLimits)
	t.Run("P1Samples", p1SuiteSamples)
}

// ---------------------------------------------------------------------------
// Byte builders
// ---------------------------------------------------------------------------

func p1Join(parts ...[]byte) []byte {
	var b bytes.Buffer
	for _, p := range parts {
		b.Write(p)
	}
	return b.Bytes()
}

func p1U16(vals ...uint16) []byte {
	var b bytes.Buffer
	for _, v := range vals {
		_ = binary.Write(&b, binary.LittleEndian, v)
	}
	return b.Bytes()
}

func p1I16(vals ...int16) []byte {
	var b bytes.Buffer
	for _, v := range vals {
		_ = binary.Write(&b, binary.LittleEndian, v)
	}
	return b.Bytes()
}

func p1U32(vals ...uint32) []byte {
	var b bytes.Buffer
	for _, v := range vals {
		_ = binary.Write(&b, binary.LittleEndian, v)
	}
	return b.Bytes()
}

func p1RecSize(size uint32, fn uint16, payload []byte) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, size)
	_ = binary.Write(&b, binary.LittleEndian, fn)
	b.Write(payload)
	return b.Bytes()
}

func p1Rec(fn uint16, parts ...[]byte) []byte {
	payload := p1Join(parts...)
	if len(payload)%2 != 0 {
		panic(fmt.Sprintf("p1Rec: odd payload length %d for 0x%04X", len(payload), fn))
	}
	return p1RecSize(uint32(3+len(payload)/2), fn, payload)
}

func p1PointsLE(points ...PointS) []byte {
	var b bytes.Buffer
	for _, p := range points {
		_ = binary.Write(&b, binary.LittleEndian, p)
	}
	return b.Bytes()
}

func p1TextOutRecord(raw []byte, y, x int16) []byte {
	parts := [][]byte{p1I16(int16(len(raw))), raw}
	if len(raw)%2 != 0 {
		parts = append(parts, []byte{0})
	}
	parts = append(parts, p1I16(y), p1I16(x))
	return p1Rec(META_TEXTOUT, parts...)
}

func p1ExtTextOutValid(y, x int16, text []byte, opts uint16, rect []int16, dx []int16) []byte {
	parts := [][]byte{p1I16(y), p1I16(x), p1I16(int16(len(text))), p1U16(opts)}
	if len(rect) > 0 {
		parts = append(parts, p1I16(rect...))
	}
	parts = append(parts, text)
	if len(text)%2 != 0 {
		parts = append(parts, []byte{0})
	}
	if len(dx) > 0 {
		parts = append(parts, p1I16(dx...))
	}
	return p1Rec(META_EXTTEXTOUT, parts...)
}

func p1EscapeRecord(escapeFn, byteCount uint16, data []byte) []byte {
	parts := [][]byte{p1U16(escapeFn), p1U16(byteCount), data}
	if len(data)%2 != 0 {
		parts = append(parts, []byte{0})
	}
	return p1Rec(META_ESCAPE, parts...)
}

func p1PolyRecord(fn uint16, declared uint16, points ...PointS) []byte {
	parts := [][]byte{p1U16(declared)}
	if len(points) > 0 {
		parts = append(parts, p1PointsLE(points...))
	}
	return p1Rec(fn, parts...)
}

func p1PolyPolygonRecord(counts []uint16, points ...PointS) []byte {
	parts := [][]byte{p1U16(uint16(len(counts)))}
	if len(counts) > 0 {
		parts = append(parts, p1U16(counts...))
	}
	if len(points) > 0 {
		parts = append(parts, p1PointsLE(points...))
	}
	return p1Rec(META_POLYPOLYGON, parts...)
}

func p1CreatePaletteRecord(start, entries uint16, entryData []byte) []byte {
	return p1Rec(META_CREATEPALETTE, p1U16(start), p1U16(entries), entryData)
}

func p1CreateFontRecord() []byte {
	f := wmfFont{Height: 12}
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, f)
	return p1Rec(META_CREATEFONTINDIRECT, b.Bytes())
}

func p1CoreDIB(width, height, planes, bitCount uint16) []byte {
	return p1Join(p1U32(12), p1U16(width, height, planes, bitCount))
}

func p1DIB(width, height int32, bitCount uint16, pixels []byte) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, uint32(40))
	_ = binary.Write(&b, binary.LittleEndian, width)
	_ = binary.Write(&b, binary.LittleEndian, height)
	_ = binary.Write(&b, binary.LittleEndian, uint16(1))
	_ = binary.Write(&b, binary.LittleEndian, bitCount)
	_ = binary.Write(&b, binary.LittleEndian, uint32(0))
	_ = binary.Write(&b, binary.LittleEndian, uint32(0))
	_ = binary.Write(&b, binary.LittleEndian, int32(0))
	_ = binary.Write(&b, binary.LittleEndian, int32(0))
	_ = binary.Write(&b, binary.LittleEndian, uint32(0))
	_ = binary.Write(&b, binary.LittleEndian, uint32(0))
	b.Write(pixels)
	return b.Bytes()
}

func p1StretchDIBRecord(rop uint32, colorUsage uint16, dims [8]int16, dib []byte) []byte {
	parts := [][]byte{p1U32(rop), p1U16(colorUsage), p1I16(dims[:]...)}
	if dib != nil {
		parts = append(parts, dib)
	}
	return p1Rec(META_STRETCHDIB, parts...)
}

func p1DIBStretchBltRecord(rop uint32, dims [8]int16, dib []byte) []byte {
	parts := [][]byte{p1U32(rop), p1I16(dims[:]...)}
	if dib != nil {
		parts = append(parts, dib)
	}
	return p1Rec(META_DIBSTRETCHBLT, parts...)
}

func p1DIBBitBltRecord(rop uint32, dims [6]int16, dib []byte) []byte {
	parts := [][]byte{p1U32(rop), p1I16(dims[:]...)}
	if dib != nil {
		parts = append(parts, dib)
	}
	return p1Rec(META_DIBBITBLT, parts...)
}

// ---------------------------------------------------------------------------
// WMF document builder
// ---------------------------------------------------------------------------

type p1DocSpec struct {
	placeable    bool
	metaType     uint16
	headerSize   uint16
	version      uint16
	maxRecord    uint32
	numObjects   uint16
	numMembers   uint16
	bbox         [4]int16
	inch         uint16
	reserved     uint32
	hwmf         uint16
	checksumBias int
	sizeBias     int
	records      [][]byte
	noEOF        bool
	trailing     []byte
}

func p1Spec(records ...[]byte) p1DocSpec {
	return p1DocSpec{
		placeable:  true,
		metaType:   DISKMETAFILE,
		headerSize: 9,
		version:    0x0300,
		maxRecord:  100,
		numObjects: 16,
		bbox:       [4]int16{0, 0, 200, 200},
		inch:       96,
		records:    records,
	}
}

const p1PlaceableHeaderBytes = 40

func p1Checksum(key uint32, hwmf uint16, bbox [4]int16, inch uint16, reserved uint32) uint16 {
	return uint16(key) ^ uint16(key>>16) ^ hwmf ^
		uint16(bbox[0]) ^ uint16(bbox[1]) ^ uint16(bbox[2]) ^ uint16(bbox[3]) ^
		inch ^ uint16(reserved) ^ uint16(reserved>>16)
}

func (s p1DocSpec) build() []byte {
	var body bytes.Buffer
	for _, r := range s.records {
		body.Write(r)
	}
	if !s.noEOF {
		body.Write(p1Rec(META_EOF))
	}
	declaredBytes := body.Len()
	if declaredBytes%2 != 0 {
		panic("p1DocSpec: odd body length")
	}
	body.Write(s.trailing)
	totalWords := uint32(9 + declaredBytes/2 + s.sizeBias)

	var w bytes.Buffer
	if s.placeable {
		const key uint32 = 0x9AC6CDD7
		checksum := p1Checksum(key, s.hwmf, s.bbox, s.inch, s.reserved)
		checksum = uint16(int(checksum) + s.checksumBias)
		_ = binary.Write(&w, binary.LittleEndian, key)
		_ = binary.Write(&w, binary.LittleEndian, s.hwmf)
		_ = binary.Write(&w, binary.LittleEndian, s.bbox)
		_ = binary.Write(&w, binary.LittleEndian, s.inch)
		_ = binary.Write(&w, binary.LittleEndian, s.reserved)
		_ = binary.Write(&w, binary.LittleEndian, checksum)
	}
	_ = binary.Write(&w, binary.LittleEndian, s.metaType)
	_ = binary.Write(&w, binary.LittleEndian, s.headerSize)
	_ = binary.Write(&w, binary.LittleEndian, s.version)
	_ = binary.Write(&w, binary.LittleEndian, uint16(totalWords&0xFFFF))
	_ = binary.Write(&w, binary.LittleEndian, uint16(totalWords>>16))
	_ = binary.Write(&w, binary.LittleEndian, s.numObjects)
	_ = binary.Write(&w, binary.LittleEndian, s.maxRecord)
	_ = binary.Write(&w, binary.LittleEndian, s.numMembers)
	w.Write(body.Bytes())
	return w.Bytes()
}

// ---------------------------------------------------------------------------
// Assertion helpers
// ---------------------------------------------------------------------------

func p1RecDiag(offset int64, index int, fn uint16, msg string) Diagnostic {
	return Diagnostic{
		Severity: "warning",
		Offset:   offset,
		Index:    index,
		Function: fn,
		Name:     fmt.Sprintf("0x%04X", fn),
		Message:  msg,
	}
}

func p1HdrDiag(offset int64, msg string) Diagnostic {
	return Diagnostic{
		Severity: "warning",
		Offset:   offset,
		Index:    -1,
		Name:     "header",
		Message:  msg,
	}
}

func p1ExpectDiags(t *testing.T, doc *WMF, want ...Diagnostic) {
	t.Helper()
	if doc == nil {
		t.Fatal("expected a non-nil WMF document")
	}
	got := doc.Diagnostics()
	if len(got) != len(want) {
		t.Fatalf("Diagnostics() = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Diagnostics()[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func p1ExpectOrdinaryError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %q, got nil", want)
	}
	if err.Error() != want {
		t.Fatalf("error = %q, want %q", err.Error(), want)
	}
	var re *RecordError
	if errors.As(err, &re) {
		t.Fatalf("error %v must not be a *RecordError", err)
	}
}

func p1ExpectHeaderError(t *testing.T, err error, offset int64, msg string) {
	t.Helper()
	p1ExpectOrdinaryError(t, err, fmt.Sprintf("wmf header at offset %d: %s", offset, msg))
}

func p1ExpectRecordError(t *testing.T, err error, offset int64, index int, fn uint16, wantMsg string) *RecordError {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %q, got nil", wantMsg)
	}
	var re *RecordError
	if !errors.As(err, &re) {
		t.Fatalf("expected *RecordError, got %T: %v", err, err)
	}
	wantName := fmt.Sprintf("0x%04X", fn)
	if re.Offset != offset || re.Index != index || re.Function != fn || re.Name != wantName {
		t.Fatalf("RecordError = %+v, want offset=%d index=%d function=0x%04X name=%s", re, offset, index, fn, wantName)
	}
	if re.Err == nil || re.Err.Error() != wantMsg {
		t.Fatalf("RecordError.Err = %v, want %q", re.Err, wantMsg)
	}
	wantText := fmt.Sprintf("wmf: record %d at offset %d (%s): %s", index, offset, wantName, wantMsg)
	if re.Error() != wantText {
		t.Fatalf("RecordError.Error() = %q, want %q", re.Error(), wantText)
	}
	if err.Error() != wantText {
		t.Fatalf("err.Error() = %q, want %q", err.Error(), wantText)
	}
	return re
}

// p1CheckSoftRecord verifies a recoverable record issue: strict mode returns
// the wrapped error, compatible mode collects one diagnostic and continues.
func p1CheckSoftRecord(t *testing.T, data []byte, opts []Option, offset int64, index int, fn uint16, msg string) *WMF {
	t.Helper()
	strictOpts := append(append([]Option{}, opts...), WithStrict())
	doc, err := NewWMF(data, strictOpts...)
	if err == nil {
		t.Fatalf("strict: expected error %q, got nil", msg)
	}
	if doc != nil {
		t.Fatalf("strict: expected a nil document on error, got %+v", doc)
	}
	p1ExpectRecordError(t, err, offset, index, fn, msg)

	compat, err := NewWMF(data, opts...)
	if err != nil {
		t.Fatalf("compatible: unexpected error: %v", err)
	}
	p1ExpectDiags(t, compat, p1RecDiag(offset, index, fn, msg))
	return compat
}

// p1CheckHardRecord verifies an unrecoverable record error in both modes.
func p1CheckHardRecord(t *testing.T, data []byte, opts []Option, offset int64, index int, fn uint16, msg string) {
	t.Helper()
	_, err := NewWMF(data, opts...)
	if err == nil {
		t.Fatalf("compatible: expected error %q, got nil", msg)
	}
	p1ExpectRecordError(t, err, offset, index, fn, msg)

	strictOpts := append(append([]Option{}, opts...), WithStrict())
	doc, err := NewWMF(data, strictOpts...)
	if err == nil {
		t.Fatalf("strict: expected error %q, got nil", msg)
	}
	if doc != nil {
		t.Fatalf("strict: expected a nil document on error, got %+v", doc)
	}
	p1ExpectRecordError(t, err, offset, index, fn, msg)
}

// ---------------------------------------------------------------------------
// Limits
// ---------------------------------------------------------------------------

func p1SuiteDefaults(t *testing.T) {
	want := Limits{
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
	if got := DefaultLimits(); got != want {
		t.Fatalf("DefaultLimits() = %+v, want %+v", got, want)
	}
	if got := (Limits{}).normalized(); got != want {
		t.Fatalf("zero Limits.normalized() = %+v, want %+v", got, want)
	}
	expected := want
	expected.MaxRecordBytes = 4
	if got := (Limits{MaxRecordBytes: 4}).normalized(); got != expected {
		t.Fatalf("partial Limits.normalized() = %+v, want %+v", got, expected)
	}
	if got := (Limits{MaxInputBytes: -1, MaxDIBPixels: -5}).normalized(); got != want {
		t.Fatalf("negative Limits.normalized() = %+v, want %+v", got, want)
	}

	data := p1Spec(p1TextOutRecord([]byte("AB"), 5, 6)).build()
	doc, err := NewWMF(data, WithStrict(), WithLimits(Limits{MaxPoints: 10}))
	if err != nil {
		t.Fatalf("parse with partial limits: %v", err)
	}
	p1ExpectDiags(t, doc)
	wantLimits := want
	wantLimits.MaxPoints = 10
	if doc.safety.limits != wantLimits {
		t.Fatalf("applied limits = %+v, want %+v", doc.safety.limits, wantLimits)
	}
}

// ---------------------------------------------------------------------------
// Header validation
// ---------------------------------------------------------------------------

func p1ValidHeaderRecords() [][]byte {
	return [][]byte{
		p1TextOutRecord([]byte("AB"), 20, 10),
		p1Rec(META_SAVEDC),
		p1Rec(META_RESTOREDC, p1U16(1)),
		p1EscapeRecord(0, 2, []byte{1, 2}),
	}
}

func p1SuiteHeaderStrict(t *testing.T) {
	t.Run("ValidPlaceable", func(t *testing.T) {
		data := p1Spec(p1ValidHeaderRecords()...).build()
		doc, err := NewWMF(data, WithStrict())
		if err != nil {
			t.Fatalf("strict parse of valid placeable WMF: %v", err)
		}
		if !doc.safety.hasPlaceable {
			t.Fatal("expected placeable header to be detected")
		}
		if doc.safety.declaredEnd != int64(len(data)) {
			t.Fatalf("declaredEnd = %d, want %d", doc.safety.declaredEnd, len(data))
		}
		p1ExpectDiags(t, doc)
		if len(doc.Texts) != 1 || doc.Texts[0] != (Text{Str: "AB", X: 10, Y: 20}) {
			t.Fatalf("Texts = %+v, want [{AB 10 20}]", doc.Texts)
		}
		if doc.Text() != "AB" {
			t.Fatalf("Text() = %q, want %q", doc.Text(), "AB")
		}
	})
	t.Run("ValidStandard", func(t *testing.T) {
		s := p1Spec(p1Rec(META_SETPOLYFILLMODE, p1U16(uint16(WINDING))))
		s.placeable = false
		data := s.build()
		doc, err := NewWMF(data, WithStrict())
		if err != nil {
			t.Fatalf("strict parse of valid standard WMF: %v", err)
		}
		if doc.safety.hasPlaceable {
			t.Fatal("standard header must not be treated as placeable")
		}
		if doc.safety.declaredEnd != int64(len(data)) {
			t.Fatalf("declaredEnd = %d, want %d", doc.safety.declaredEnd, len(data))
		}
		p1ExpectDiags(t, doc)
	})
	t.Run("ValidMemoryMetafile", func(t *testing.T) {
		s := p1Spec()
		s.metaType = MEMORYMETAFILE
		data := s.build()
		doc, err := NewWMF(data, WithStrict())
		if err != nil {
			t.Fatalf("strict parse of MEMORYMETAFILE: %v", err)
		}
		p1ExpectDiags(t, doc)
	})
	t.Run("InvalidHeaderSize", func(t *testing.T) {
		s := p1Spec()
		s.headerSize = 8
		data := s.build()
		doc, err := NewWMF(data, WithStrict())
		if doc != nil {
			t.Fatalf("expected nil document, got %+v", doc)
		}
		p1ExpectOrdinaryError(t, err, "invalid wmf fail")
		doc, err = NewWMF(data)
		if doc != nil {
			t.Fatalf("compatible: expected nil document, got %+v", doc)
		}
		p1ExpectOrdinaryError(t, err, "invalid wmf fail")
	})

	baseChecksum := p1Checksum(0x9AC6CDD7, 0, [4]int16{0, 0, 200, 200}, 96, 0)
	tests := []struct {
		name       string
		modify     func(*p1DocSpec)
		wantOffset int64
		wantMsg    string
	}{
		{
			name:       "ChecksumMismatch",
			modify:     func(s *p1DocSpec) { s.checksumBias = 1 },
			wantOffset: 20,
			wantMsg:    fmt.Sprintf("placeable checksum mismatch: got 0x%04X, want 0x%04X", uint16(baseChecksum+1), baseChecksum),
		},
		{
			name:       "HWmfNonZero",
			modify:     func(s *p1DocSpec) { s.hwmf = 1 },
			wantOffset: 4,
			wantMsg:    "placeable HWmf must be 0, got 0x0001",
		},
		{
			name:       "BBoxZeroWidth",
			modify:     func(s *p1DocSpec) { s.bbox = [4]int16{0, 0, 0, 200} },
			wantOffset: 6,
			wantMsg:    "placeable bounding box has zero width or height",
		},
		{
			name:       "BBoxZeroHeight",
			modify:     func(s *p1DocSpec) { s.bbox = [4]int16{0, 0, 200, 0} },
			wantOffset: 6,
			wantMsg:    "placeable bounding box has zero width or height",
		},
		{
			name:       "InchZero",
			modify:     func(s *p1DocSpec) { s.inch = 0 },
			wantOffset: 14,
			wantMsg:    "placeable inch must be greater than zero",
		},
		{
			name:       "ReservedNonZero",
			modify:     func(s *p1DocSpec) { s.reserved = 0x12345678 },
			wantOffset: 16,
			wantMsg:    "placeable reserved field must be 0, got 0x12345678",
		},
		{
			name:       "InvalidTypePlaceable",
			modify:     func(s *p1DocSpec) { s.metaType = 3 },
			wantOffset: 22,
			wantMsg:    "invalid metafile type 3",
		},
		{
			name:       "UnsupportedVersionPlaceable",
			modify:     func(s *p1DocSpec) { s.version = 0x0301 },
			wantOffset: 26,
			wantMsg:    "unsupported metafile version 0x0301",
		},
		{
			name:       "MembersNonZeroPlaceable",
			modify:     func(s *p1DocSpec) { s.numMembers = 1 },
			wantOffset: 38,
			wantMsg:    "number of members must be 0, got 1",
		},
		{
			name:       "MaxRecordTooSmallPlaceable",
			modify:     func(s *p1DocSpec) { s.maxRecord = 2 },
			wantOffset: 34,
			wantMsg:    "max record size 2 is smaller than the minimum record size",
		},
		{
			name:       "DeclaredSizeExceedsInputPlaceable",
			modify:     func(s *p1DocSpec) { s.sizeBias = 1 },
			wantOffset: 30,
			wantMsg:    "declared metafile size 48 exceeds input size 46",
		},
		{
			name: "InvalidTypeStandard",
			modify: func(s *p1DocSpec) {
				s.placeable = false
				s.metaType = 3
			},
			wantOffset: 0,
			wantMsg:    "invalid metafile type 3",
		},
		{
			name: "UnsupportedVersionStandard",
			modify: func(s *p1DocSpec) {
				s.placeable = false
				s.version = 0x0200
			},
			wantOffset: 4,
			wantMsg:    "unsupported metafile version 0x0200",
		},
		{
			name: "DeclaredSizeExceedsInputStandard",
			modify: func(s *p1DocSpec) {
				s.placeable = false
				s.sizeBias = 1
			},
			wantOffset: 8,
			wantMsg:    "declared metafile size 26 exceeds input size 24",
		},
		{
			name: "MembersNonZeroStandard",
			modify: func(s *p1DocSpec) {
				s.placeable = false
				s.numMembers = 7
			},
			wantOffset: 16,
			wantMsg:    "number of members must be 0, got 7",
		},
		{
			name: "MaxRecordTooSmallStandard",
			modify: func(s *p1DocSpec) {
				s.placeable = false
				s.maxRecord = 2
			},
			wantOffset: 12,
			wantMsg:    "max record size 2 is smaller than the minimum record size",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := p1Spec()
			tc.modify(&s)
			data := s.build()
			doc, err := NewWMF(data, WithStrict())
			if doc != nil {
				t.Fatalf("expected nil document, got %+v", doc)
			}
			p1ExpectHeaderError(t, err, tc.wantOffset, tc.wantMsg)
		})
	}

	t.Run("StrictReportsFirstHeaderIssue", func(t *testing.T) {
		s := p1Spec()
		s.checksumBias = 1
		s.hwmf = 1
		s.version = 0x0301
		_, err := NewWMF(s.build(), WithStrict())
		// The non-zero HWmf field also changes the computed checksum.
		good := p1Checksum(0x9AC6CDD7, s.hwmf, s.bbox, s.inch, s.reserved)
		wantMsg := fmt.Sprintf("placeable checksum mismatch: got 0x%04X, want 0x%04X", good+1, good)
		p1ExpectHeaderError(t, err, 20, wantMsg)
	})
}

func p1SuiteHeaderCompatible(t *testing.T) {
	baseChecksum := p1Checksum(0x9AC6CDD7, 0, [4]int16{0, 0, 200, 200}, 96, 0)
	tests := []struct {
		name     string
		modify   func(*p1DocSpec)
		wantErr  string
		wantDiag []Diagnostic
	}{
		{
			name:     "ChecksumMismatch",
			modify:   func(s *p1DocSpec) { s.checksumBias = 1 },
			wantDiag: []Diagnostic{p1HdrDiag(20, fmt.Sprintf("placeable checksum mismatch: got 0x%04X, want 0x%04X", uint16(baseChecksum+1), baseChecksum))},
		},
		{
			name:     "HWmfNonZero",
			modify:   func(s *p1DocSpec) { s.hwmf = 1 },
			wantDiag: []Diagnostic{p1HdrDiag(4, "placeable HWmf must be 0, got 0x0001")},
		},
		{
			name:     "BBoxZeroWidth",
			modify:   func(s *p1DocSpec) { s.bbox = [4]int16{0, 0, 0, 200} },
			wantDiag: []Diagnostic{p1HdrDiag(6, "placeable bounding box has zero width or height")},
		},
		{
			name:     "InchZero",
			modify:   func(s *p1DocSpec) { s.inch = 0 },
			wantDiag: []Diagnostic{p1HdrDiag(14, "placeable inch must be greater than zero")},
		},
		{
			name:     "ReservedNonZero",
			modify:   func(s *p1DocSpec) { s.reserved = 0x12345678 },
			wantDiag: []Diagnostic{p1HdrDiag(16, "placeable reserved field must be 0, got 0x12345678")},
		},
		{
			name:     "InvalidType",
			modify:   func(s *p1DocSpec) { s.metaType = 3 },
			wantErr:  "Invalid file format.",
			wantDiag: []Diagnostic{p1HdrDiag(22, "invalid metafile type 3")},
		},
		{
			name:     "UnsupportedVersion",
			modify:   func(s *p1DocSpec) { s.version = 0x0301 },
			wantDiag: []Diagnostic{p1HdrDiag(26, "unsupported metafile version 0x0301")},
		},
		{
			name:     "MembersNonZero",
			modify:   func(s *p1DocSpec) { s.numMembers = 1 },
			wantDiag: []Diagnostic{p1HdrDiag(38, "number of members must be 0, got 1")},
		},
		{
			name:     "MaxRecordTooSmall",
			modify:   func(s *p1DocSpec) { s.maxRecord = 2 },
			wantDiag: []Diagnostic{p1HdrDiag(34, "max record size 2 is smaller than the minimum record size")},
		},
		{
			name:   "DeclaredSizeExceedsInput",
			modify: func(s *p1DocSpec) { s.sizeBias = 1 },
			wantDiag: []Diagnostic{
				p1HdrDiag(30, "declared metafile size 48 exceeds input size 46"),
				p1RecDiag(40, 0, 0, "EOF ends at 46 but header declares 48"),
			},
		},
		{
			name: "InvalidTypeStandard",
			modify: func(s *p1DocSpec) {
				s.placeable = false
				s.metaType = 3
			},
			wantErr:  "Invalid file format.",
			wantDiag: []Diagnostic{p1HdrDiag(0, "invalid metafile type 3")},
		},
		{
			name: "UnsupportedVersionStandard",
			modify: func(s *p1DocSpec) {
				s.placeable = false
				s.version = 0x0200
			},
			wantDiag: []Diagnostic{p1HdrDiag(4, "unsupported metafile version 0x0200")},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := p1Spec()
			tc.modify(&s)
			doc, err := NewWMF(s.build())
			if tc.wantErr != "" {
				if doc == nil {
					t.Fatal("expected a non-nil document alongside the error")
				}
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("error = %v, want %q", err, tc.wantErr)
				}
			} else {
				if err != nil {
					t.Fatalf("compatible parse: unexpected error: %v", err)
				}
			}
			p1ExpectDiags(t, doc, tc.wantDiag...)
		})
	}

	t.Run("DiagnosticsAccumulateHeaderIssues", func(t *testing.T) {
		s := p1Spec()
		s.checksumBias = 1
		s.hwmf = 1
		s.version = 0x0301
		doc, err := NewWMF(s.build())
		if err != nil {
			t.Fatalf("compatible parse: unexpected error: %v", err)
		}
		good := p1Checksum(0x9AC6CDD7, s.hwmf, s.bbox, s.inch, s.reserved)
		checksumMsg := fmt.Sprintf("placeable checksum mismatch: got 0x%04X, want 0x%04X", good+1, good)
		p1ExpectDiags(t,
			doc,
			p1HdrDiag(20, checksumMsg),
			p1HdrDiag(4, "placeable HWmf must be 0, got 0x0001"),
			p1HdrDiag(26, "unsupported metafile version 0x0301"),
		)
	})

	t.Run("DiagnosticsReturnsCopy", func(t *testing.T) {
		s := p1Spec()
		s.sizeBias = 1
		doc, err := NewWMF(s.build())
		if err != nil {
			t.Fatalf("compatible parse: unexpected error: %v", err)
		}
		first := doc.Diagnostics()
		if len(first) != 2 {
			t.Fatalf("Diagnostics() length = %d, want 2", len(first))
		}
		first[0].Message = "mutated"
		first[1].Offset = -1
		again := doc.Diagnostics()
		if again[0].Message == "mutated" || again[1].Offset == -1 {
			t.Fatalf("Diagnostics() did not return a copy: %+v", again)
		}
	})
}

// ---------------------------------------------------------------------------
// Record framing errors
// ---------------------------------------------------------------------------

func p1SuiteRecordErrors(t *testing.T) {
	t.Run("TruncatedHeader", func(t *testing.T) {
		s := p1Spec([]byte{1, 2, 3, 4})
		s.noEOF = true
		data := s.build()
		doc, err := NewWMF(data, WithStrict())
		if doc != nil {
			t.Fatalf("expected nil document, got %+v", doc)
		}
		p1ExpectRecordError(t, err, 40, 0, 0, "unexpected end of metafile: 4 bytes remaining")

		compat, err := NewWMF(data)
		if err != nil {
			t.Fatalf("compatible parse: unexpected error: %v", err)
		}
		p1ExpectDiags(t, compat, p1RecDiag(40, 0, 0, "unexpected end of metafile: 4 bytes remaining"))
	})

	t.Run("InvalidRecordSize", func(t *testing.T) {
		for _, size := range []uint32{0, 1, 2} {
			t.Run(fmt.Sprintf("Size%d", size), func(t *testing.T) {
				data := p1Spec(p1RecSize(size, META_SETBKMODE, nil)).build()
				msg := fmt.Sprintf("invalid record size %d", size)
				p1CheckHardRecord(t, data, nil, 40, 0, META_SETBKMODE, msg)
			})
		}
	})

	t.Run("UnknownFunctionStrict", func(t *testing.T) {
		data := p1Spec(p1Rec(0x1234, []byte{1, 2, 3, 4}), p1TextOutRecord([]byte("AB"), 1, 2)).build()
		doc, err := NewWMF(data, WithStrict())
		if doc != nil {
			t.Fatalf("expected nil document, got %+v", doc)
		}
		p1ExpectRecordError(t, err, 40, 0, 0x1234, "unsupported record function 0x1234")
	})

	t.Run("UnknownFunctionCompatible", func(t *testing.T) {
		data := p1Spec(p1Rec(0x1234, []byte{1, 2, 3, 4}), p1TextOutRecord([]byte("AB"), 1, 2)).build()
		doc, err := NewWMF(data)
		if err != nil {
			t.Fatalf("compatible parse: unexpected error: %v", err)
		}
		p1ExpectDiags(t, doc, p1RecDiag(40, 0, 0x1234, "unsupported record function; skipped 4 bytes"))
		if len(doc.Texts) != 1 || doc.Texts[0] != (Text{Str: "AB", X: 2, Y: 1}) {
			t.Fatalf("Texts = %+v, want [{AB 2 1}]", doc.Texts)
		}
	})

	t.Run("EOFInvalidSize", func(t *testing.T) {
		cases := []struct {
			name string
			rec  []byte
			msg  string
		}{
			{name: "TooSmall", rec: p1RecSize(2, META_EOF, nil), msg: "invalid EOF record size 2"},
			{name: "TooLarge", rec: p1Rec(META_EOF, p1U16(0)), msg: "invalid EOF record size 4"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				s := p1Spec(tc.rec)
				s.noEOF = true
				data := s.build()
				strictDoc, err := NewWMF(data, WithStrict())
				if err == nil {
					t.Fatalf("strict: expected error %q, got nil", tc.msg)
				}
				if strictDoc != nil {
					t.Fatalf("strict: expected a nil document on error, got %+v", strictDoc)
				}
				p1ExpectRecordError(t, err, 40, 0, 0, tc.msg)

				doc, err := NewWMF(data)
				if err != nil {
					t.Fatalf("compatible parse: unexpected error: %v", err)
				}
				wantDiag := []Diagnostic{p1RecDiag(40, 0, 0, tc.msg)}
				if tc.name == "TooLarge" {
					wantDiag = append(wantDiag, p1RecDiag(40, 0, 0, "trailing 2 bytes after EOF"))
				}
				p1ExpectDiags(t, doc, wantDiag...)
			})
		}
	})

	t.Run("EOFPositionMismatch", func(t *testing.T) {
		s := p1Spec()
		s.sizeBias = -1
		p1CheckSoftRecord(t, s.build(), nil, 40, 0, 0, "EOF ends at 46 but header declares 44")
	})

	t.Run("TrailingBytes", func(t *testing.T) {
		s := p1Spec(p1Rec(META_SETPOLYFILLMODE, p1U16(uint16(ALTERNATE))))
		s.trailing = []byte{0xDE, 0xAD, 0xBE, 0xEF}
		doc := p1CheckSoftRecord(t, s.build(), nil, 48, 1, 0, "trailing 4 bytes after EOF")
		if len(doc.Texts) != 0 {
			t.Fatalf("Texts = %+v, want empty", doc.Texts)
		}
	})

	t.Run("MaxRecordPayloadLimit", func(t *testing.T) {
		data := p1Spec(p1Rec(META_RECTANGLE, p1I16(0, 0, 5, 5))).build()
		p1CheckHardRecord(t, data, []Option{WithLimits(Limits{MaxRecordBytes: 4})}, 40, 0, META_RECTANGLE, "record payload 8 exceeds limit 4")
	})

	t.Run("TruncatedPayload", func(t *testing.T) {
		s := p1Spec(p1RecSize(10, META_RECTANGLE, []byte{1, 2, 3, 4}))
		s.noEOF = true
		p1CheckHardRecord(t, s.build(), nil, 40, 0, META_RECTANGLE, "truncated record payload: need 14 bytes, have 4")
	})

	t.Run("MaxRecordsLimit", func(t *testing.T) {
		data := p1Spec(
			p1Rec(META_SETPOLYFILLMODE, p1U16(uint16(ALTERNATE))),
			p1Rec(META_SETROP2, p1U16(0)),
		).build()
		for _, strict := range []bool{false, true} {
			opts := []Option{WithLimits(Limits{MaxRecords: 1})}
			if strict {
				opts = append(opts, WithStrict())
			}
			doc, err := NewWMF(data, opts...)
			if doc != nil {
				t.Fatalf("strict=%v: expected nil document, got %+v", strict, doc)
			}
			p1ExpectOrdinaryError(t, err, "wmf: record count exceeds limit 1 at offset 48")
		}
	})

	t.Run("RecordErrorFormatting", func(t *testing.T) {
		noName := &RecordError{Index: 2, Offset: 100, Function: 0x0102}
		if got, want := noName.Error(), "wmf: record 2 at offset 100 (function 0x0102)"; got != want {
			t.Fatalf("Error() = %q, want %q", got, want)
		}
		if noName.Unwrap() != nil {
			t.Fatal("Unwrap() of a nil Err must be nil")
		}

		sentinel := errors.New("boom")
		withName := &RecordError{Index: 2, Offset: 100, Function: 0x0102, Name: "0x0102", Err: sentinel}
		if got, want := withName.Error(), "wmf: record 2 at offset 100 (0x0102): boom"; got != want {
			t.Fatalf("Error() = %q, want %q", got, want)
		}
		if withName.Unwrap() != sentinel || !errors.Is(withName, sentinel) {
			t.Fatal("Unwrap() must expose the wrapped error")
		}

		namedNoErr := &RecordError{Index: 1, Offset: 40, Function: 0, Name: "0x0000"}
		if got, want := namedNoErr.Error(), "wmf: record 1 at offset 40 (0x0000)"; got != want {
			t.Fatalf("Error() = %q, want %q", got, want)
		}

		var w WMF
		if got := w.newRecordError(1, 2, 3, nil); got != nil {
			t.Fatalf("newRecordError(nil) = %v, want nil", got)
		}
		if got := w.newRecordError(1, 2, 3, withName); got != withName {
			t.Fatalf("newRecordError(existing) = %v, want the original *RecordError", got)
		}
		wrapped := w.newRecordError(40, 1, 0x0102, sentinel)
		p1ExpectRecordError(t, wrapped, 40, 1, 0x0102, "boom")
	})
}

// ---------------------------------------------------------------------------
// Record-level validation (soft errors, diagnostics and valid controls)
// ---------------------------------------------------------------------------

func p1SuiteRecordValidation(t *testing.T) {
	t.Run("ShortFixedStructRecords", func(t *testing.T) {
		cases := []struct {
			name    string
			fn      uint16
			payload []byte
			past    int
		}{
			{name: "Rectangle", fn: META_RECTANGLE, payload: p1I16(1, 2), past: 4},
			{name: "Ellipse", fn: META_ELLIPSE, payload: p1I16(1, 2), past: 4},
			{name: "MoveTo", fn: META_MOVETO, payload: p1I16(1), past: 2},
			{name: "LineTo", fn: META_LINETO, payload: p1I16(1), past: 2},
			{name: "PatBlt", fn: META_PATBLT, payload: p1Join(p1U32(ropSRCCOPY), p1I16(1, 2)), past: 4},
			{name: "SetPixel", fn: META_SETPIXEL, payload: p1U32(0), past: 4},
			{name: "RoundRect", fn: META_ROUNDRECT, payload: p1I16(1, 2, 3, 4), past: 4},
			{name: "Arc", fn: META_ARC, payload: p1I16(1, 2, 3, 4, 5, 6), past: 4},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				// A payload shorter than the record struct makes binary.Read
				// consume bytes beyond the declared record boundary.
				data := p1Spec(p1Rec(tc.fn, tc.payload)).build()
				msg := fmt.Sprintf("parser read %d bytes past record boundary", tc.past)
				doc := p1CheckSoftRecord(t, data, nil, 40, 0, tc.fn, msg)
				if len(doc.Texts) != 0 {
					t.Fatalf("Texts = %+v, want empty", doc.Texts)
				}
			})
		}
	})

	t.Run("ValidControlRecords", func(t *testing.T) {
		records := [][]byte{
			p1Rec(META_SETBKMODE, p1U16(OPAQUE, 0)),
			p1Rec(META_SETSTRETCHBLTMODE, p1U16(0)),
			p1Rec(META_SETROP2, p1U16(0)),
			p1Rec(META_SETPOLYFILLMODE, p1U16(uint16(ALTERNATE))),
			p1Rec(META_SETBKMODE, p1U16(TRANSPARENT)),
			p1Rec(META_SETMAPMODE, p1U16(uint16(MM_TEXT))),
			p1Rec(META_RECTANGLE, p1I16(10, 20, 0, 0)),
			p1Rec(META_ELLIPSE, p1I16(10, 20, 0, 0)),
			p1Rec(META_MOVETO, p1I16(5, 6)),
			p1Rec(META_LINETO, p1I16(7, 8)),
			p1Rec(META_SAVEDC),
			p1Rec(META_RESTOREDC, p1U16(1)),
		}
		data := p1Spec(records...).build()
		doc, err := NewWMF(data, WithStrict())
		if err != nil {
			t.Fatalf("strict parse: %v", err)
		}
		p1ExpectDiags(t, doc)
		if doc.dc.fillMode != TRANSPARENT {
			t.Fatalf("fillMode = %d, want TRANSPARENT (%d)", doc.dc.fillMode, TRANSPARENT)
		}
		if doc.dc.polyfillmode != uint16(ALTERNATE) {
			t.Fatalf("polyfillmode = %d, want ALTERNATE (%d)", doc.dc.polyfillmode, ALTERNATE)
		}
	})

	t.Run("ValidModeRecordsWithoutReserved", func(t *testing.T) {
		records := [][]byte{
			p1Rec(META_SETSTRETCHBLTMODE, p1U16(0)),
			p1Rec(META_SETROP2, p1U16(0)),
			p1Rec(META_SETPOLYFILLMODE, p1U16(uint16(WINDING))),
			p1Rec(META_SETBKMODE, p1U16(OPAQUE)),
		}
		doc, err := NewWMF(p1Spec(records...).build(), WithStrict())
		if err != nil {
			t.Fatalf("strict parse: %v", err)
		}
		p1ExpectDiags(t, doc)
	})

	t.Run("ShortModeRecords", func(t *testing.T) {
		cases := []struct {
			name string
			fn   uint16
			msg  string
		}{
			{name: "SetBkMode", fn: META_SETBKMODE, msg: "record too small for META_SETBKMODE"},
			{name: "SetStretchBltMode", fn: META_SETSTRETCHBLTMODE, msg: "record too small for META_SETSTRETCHBLTMODE"},
			{name: "SetROP2", fn: META_SETROP2, msg: "record too small for META_SETROP2"},
			{name: "SetPolyFillMode", fn: META_SETPOLYFILLMODE, msg: "record too small for META_SETPOLYFILLMODE"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				data := p1Spec(p1Rec(tc.fn)).build()
				p1CheckSoftRecord(t, data, nil, 40, 0, tc.fn, tc.msg)
			})
		}
	})

	t.Run("InvalidBkMode", func(t *testing.T) {
		data := p1Spec(p1Rec(META_SETBKMODE, p1U16(3, 0))).build()
		p1CheckHardRecord(t, data, nil, 40, 0, META_SETBKMODE, "invalid bk mode")
	})

	t.Run("MaxRecordHeaderExceeded", func(t *testing.T) {
		s := p1Spec(p1Rec(META_SETPOLYFILLMODE, p1U16(uint16(ALTERNATE))))
		s.maxRecord = 3
		doc := p1CheckSoftRecord(t, s.build(), nil, 40, 0, META_SETPOLYFILLMODE, "record size 4 exceeds header MaxRecord 3")
		if doc.dc.polyfillmode != uint16(ALTERNATE) {
			t.Fatalf("compatible parse should continue after the diagnostic; polyfillmode = %d", doc.dc.polyfillmode)
		}
	})

	t.Run("ValidEscape", func(t *testing.T) {
		records := [][]byte{
			p1EscapeRecord(0, 2, []byte{1, 2}),
			p1EscapeRecord(0, 3, []byte{1, 2, 3}),
		}
		doc, err := NewWMF(p1Spec(records...).build(), WithStrict())
		if err != nil {
			t.Fatalf("strict parse: %v", err)
		}
		p1ExpectDiags(t, doc)
	})

	t.Run("EscapeDoesNotFitPayload", func(t *testing.T) {
		data := p1Spec(p1EscapeRecord(0, 1, nil)).build()
		p1CheckSoftRecord(t, data, nil, 40, 0, META_ESCAPE, "META_ESCAPE data (ByteCount=1) does not fit in record payload 0")
	})

	t.Run("EscapeByteCountLimit", func(t *testing.T) {
		data := p1Spec(p1EscapeRecord(0, 3, []byte{1, 2, 3})).build()
		p1CheckSoftRecord(t, data, []Option{WithLimits(Limits{MaxEscapeBytes: 2})}, 40, 0, META_ESCAPE, "META_ESCAPE ByteCount 3 exceeds limit 2")
	})

	t.Run("SelectObjectOutOfRange", func(t *testing.T) {
		s := p1Spec(p1Rec(META_SELECTOBJECT, p1U16(0)))
		s.numObjects = 0
		p1CheckSoftRecord(t, s.build(), nil, 40, 0, META_SELECTOBJECT, "META_SELECTOBJECT index 0 out of range (0 objects)")
	})

	t.Run("DeleteObjectOutOfRange", func(t *testing.T) {
		s := p1Spec(p1Rec(META_DELETEOBJECT, p1U16(0)))
		s.numObjects = 0
		p1CheckSoftRecord(t, s.build(), nil, 40, 0, META_DELETEOBJECT, "META_DELETEOBJECT index 0 out of range (0 objects)")
	})

	t.Run("SavedCAtLimit", func(t *testing.T) {
		data := p1Spec(p1Rec(META_SAVEDC), p1Rec(META_SAVEDC)).build()
		doc, err := NewWMF(data, WithStrict(), WithLimits(Limits{MaxDCStack: 2}))
		if err != nil {
			t.Fatalf("strict parse at the stack limit: %v", err)
		}
		p1ExpectDiags(t, doc)
		if len(doc.dcStack) != 2 || doc.dcStackIndex != 2 {
			t.Fatalf("dcStack len=%d index=%d, want 2/2", len(doc.dcStack), doc.dcStackIndex)
		}
	})

	t.Run("SavedCLimit", func(t *testing.T) {
		data := p1Spec(p1Rec(META_SAVEDC), p1Rec(META_SAVEDC), p1Rec(META_SAVEDC)).build()
		doc := p1CheckSoftRecord(t, data, []Option{WithLimits(Limits{MaxDCStack: 2})}, 52, 2, META_SAVEDC, "META_SAVEDC DC stack depth 2 exceeds limit 2")
		if len(doc.dcStack) != 2 || doc.dcStackIndex != 2 {
			t.Fatalf("dcStack len=%d index=%d, want 2/2 after rejected push", len(doc.dcStack), doc.dcStackIndex)
		}
	})

	t.Run("RestoredCEmpty", func(t *testing.T) {
		data := p1Spec(p1Rec(META_RESTOREDC, p1U16(1))).build()
		p1CheckSoftRecord(t, data, nil, 40, 0, META_RESTOREDC, "META_RESTOREDC with empty DC stack (index=0)")
	})

	t.Run("RestoredCPopThenEmpty", func(t *testing.T) {
		data := p1Spec(p1Rec(META_SAVEDC), p1Rec(META_RESTOREDC, p1U16(1)), p1Rec(META_RESTOREDC, p1U16(1))).build()
		doc := p1CheckSoftRecord(t, data, nil, 54, 2, META_RESTOREDC, "META_RESTOREDC with empty DC stack (index=0)")
		if len(doc.dcStack) != 0 || doc.dcStackIndex != 0 {
			t.Fatalf("dcStack len=%d index=%d, want 0/0 after pop", len(doc.dcStack), doc.dcStackIndex)
		}
	})

	t.Run("ValidCreateFont", func(t *testing.T) {
		doc, err := NewWMF(p1Spec(p1CreateFontRecord()).build(), WithStrict())
		if err != nil {
			t.Fatalf("strict parse: %v", err)
		}
		p1ExpectDiags(t, doc)
		if len(doc.objects) != 16 || doc.objects[0] == nil {
			t.Fatalf("objects = %+v, want object 0 populated", doc.objects)
		}
		if _, ok := doc.objects[0].(META_CREATEFONTINDIRECT_Record); !ok {
			t.Fatalf("objects[0] = %T, want META_CREATEFONTINDIRECT_Record", doc.objects[0])
		}
	})

	t.Run("ObjectTableFull", func(t *testing.T) {
		s := p1Spec(p1CreateFontRecord(), p1CreateFontRecord())
		s.numObjects = 1
		doc := p1CheckSoftRecord(t, s.build(), nil, 96, 1, META_CREATEFONTINDIRECT, "object table full (1 objects)")
		if len(doc.objects) != 1 || doc.objects[0] == nil {
			t.Fatalf("objects = %+v, want exactly one populated slot", doc.objects)
		}
	})

	t.Run("ValidPalette", func(t *testing.T) {
		doc, err := NewWMF(p1Spec(p1CreatePaletteRecord(0, 2, make([]byte, 8))).build(), WithStrict())
		if err != nil {
			t.Fatalf("strict parse: %v", err)
		}
		p1ExpectDiags(t, doc)
		if _, ok := doc.objects[0].(META_CREATEPALETTE_Record); !ok {
			t.Fatalf("objects[0] = %T, want META_CREATEPALETTE_Record", doc.objects[0])
		}
	})

	t.Run("CreatePaletteEntryLimit", func(t *testing.T) {
		data := p1Spec(p1CreatePaletteRecord(0, 2, make([]byte, 8))).build()
		p1CheckSoftRecord(t, data, []Option{WithLimits(Limits{MaxPaletteEntries: 1})}, 40, 0, META_CREATEPALETTE, "META_CREATEPALETTE entries 2 exceeds limit 1")
	})

	t.Run("CreatePalettePayloadShort", func(t *testing.T) {
		data := p1Spec(p1CreatePaletteRecord(0, 2, nil)).build()
		p1CheckSoftRecord(t, data, nil, 40, 0, META_CREATEPALETTE, "META_CREATEPALETTE entries (8 bytes) exceed record payload 0")
	})

	t.Run("ValidGeometryRecords", func(t *testing.T) {
		records := [][]byte{
			p1PolyRecord(META_POLYGON, 3, PointS{X: 0, Y: 0}, PointS{X: 10, Y: 0}, PointS{X: 5, Y: 10}),
			p1PolyRecord(META_POLYLINE, 2, PointS{X: 0, Y: 0}, PointS{X: 10, Y: 10}),
			p1PolyPolygonRecord([]uint16{3, 4},
				PointS{X: 0, Y: 0}, PointS{X: 5, Y: 0}, PointS{X: 2, Y: 5},
				PointS{X: 10, Y: 10}, PointS{X: 15, Y: 10}, PointS{X: 15, Y: 15}, PointS{X: 10, Y: 15},
			),
		}
		doc, err := NewWMF(p1Spec(records...).build(), WithStrict())
		if err != nil {
			t.Fatalf("strict parse: %v", err)
		}
		p1ExpectDiags(t, doc)
	})

	t.Run("PolygonPointLimit", func(t *testing.T) {
		data := p1Spec(p1PolyRecord(META_POLYGON, 2, PointS{X: 0, Y: 0}, PointS{X: 1, Y: 1})).build()
		p1CheckSoftRecord(t, data, []Option{WithLimits(Limits{MaxPoints: 1})}, 40, 0, META_POLYGON, "META_POLYGON point count 2 exceeds limit 1")
	})

	t.Run("PolylinePointLimit", func(t *testing.T) {
		data := p1Spec(p1PolyRecord(META_POLYLINE, 2, PointS{X: 0, Y: 0}, PointS{X: 1, Y: 1})).build()
		p1CheckSoftRecord(t, data, []Option{WithLimits(Limits{MaxPoints: 1})}, 40, 0, META_POLYLINE, "META_POLYLINE point count 2 exceeds limit 1")
	})

	t.Run("PolygonPointsExceedPayload", func(t *testing.T) {
		data := p1Spec(p1PolyRecord(META_POLYGON, 2)).build()
		p1CheckSoftRecord(t, data, nil, 40, 0, META_POLYGON, "META_POLYGON points (8 bytes) exceed record payload 0")
	})

	t.Run("PolylinePointsExceedPayload", func(t *testing.T) {
		data := p1Spec(p1PolyRecord(META_POLYLINE, 2)).build()
		p1CheckSoftRecord(t, data, nil, 40, 0, META_POLYLINE, "META_POLYLINE points (8 bytes) exceed record payload 0")
	})

	fourPoints := []PointS{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}, {X: 0, Y: 1}}
	t.Run("PolyPolygonCountLimit", func(t *testing.T) {
		data := p1Spec(p1PolyPolygonRecord([]uint16{2, 2}, fourPoints...)).build()
		p1CheckSoftRecord(t, data, []Option{WithLimits(Limits{MaxPoints: 1})}, 40, 0, META_POLYPOLYGON, "META_POLYPOLYGON polygon count 2 exceeds limit 1")
	})

	t.Run("PolyPolygonTotalPointLimit", func(t *testing.T) {
		data := p1Spec(p1PolyPolygonRecord([]uint16{2, 2}, fourPoints...)).build()
		p1CheckSoftRecord(t, data, []Option{WithLimits(Limits{MaxPoints: 3})}, 40, 0, META_POLYPOLYGON, "META_POLYPOLYGON total point count 4 exceeds limit 3")
	})

	t.Run("PolyPolygonCountsExceedPayload", func(t *testing.T) {
		data := p1Spec(p1Rec(META_POLYPOLYGON, p1U16(2))).build()
		p1CheckSoftRecord(t, data, nil, 40, 0, META_POLYPOLYGON, "META_POLYPOLYGON point counts (4 bytes) exceed record payload 0")
	})

	t.Run("PolyPolygonPointsExceedPayload", func(t *testing.T) {
		data := p1Spec(p1PolyPolygonRecord([]uint16{2})).build()
		p1CheckSoftRecord(t, data, nil, 40, 0, META_POLYPOLYGON, "META_POLYPOLYGON points (8 bytes) exceed record payload 0")
	})

	t.Run("ValidTextRecords", func(t *testing.T) {
		records := [][]byte{
			p1ExtTextOutValid(30, 40, []byte("AB"), 0, nil, []int16{8, 8}),
			p1TextOutRecord([]byte("CD"), 50, 60),
		}
		doc, err := NewWMF(p1Spec(records...).build(), WithStrict())
		if err != nil {
			t.Fatalf("strict parse: %v", err)
		}
		p1ExpectDiags(t, doc)
		if len(doc.Texts) != 2 || doc.Texts[0] != (Text{Str: "AB", X: 40, Y: 30}) || doc.Texts[1] != (Text{Str: "CD", X: 60, Y: 50}) {
			t.Fatalf("Texts = %+v, want [{AB 40 30} {CD 60 50}]", doc.Texts)
		}
	})

	t.Run("ExtTextOutPayloadErrors", func(t *testing.T) {
		const recOpts = uint16(0x0002)
		cases := []struct {
			name string
			rec  []byte
			opts []Option
			msg  string
		}{
			{
				name: "TooSmall",
				rec:  p1Rec(META_EXTTEXTOUT, p1I16(0, 0)),
				msg:  "META_EXTTEXTOUT record too small: payload 4",
			},
			{
				name: "RectangleExceedsPayload",
				rec:  p1ExtTextOutValid(1, 2, []byte("AB"), recOpts, nil, nil),
				msg:  "META_EXTTEXTOUT rectangle exceeds record payload",
			},
			{
				name: "NegativeStringLength",
				rec:  p1Rec(META_EXTTEXTOUT, p1I16(0, 0, -1), p1U16(0)),
				msg:  "META_EXTTEXTOUT negative string length -1",
			},
			{
				name: "StringLengthLimit",
				rec:  p1Rec(META_EXTTEXTOUT, p1I16(0, 0, 10), p1U16(0), make([]byte, 10)),
				opts: []Option{WithLimits(Limits{MaxStringLength: 8})},
				msg:  "META_EXTTEXTOUT string length 10 exceeds limit 8",
			},
			{
				name: "StringExceedsPayload",
				rec:  p1Rec(META_EXTTEXTOUT, p1I16(0, 0, 6), p1U16(0), []byte("AB")),
				msg:  "META_EXTTEXTOUT string length 6 exceeds record payload 2",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				p1CheckHardRecord(t, p1Spec(tc.rec).build(), tc.opts, 40, 0, META_EXTTEXTOUT, tc.msg)
			})
		}

		t.Run("DxExceedsPayload", func(t *testing.T) {
			rec := p1Rec(META_EXTTEXTOUT, p1I16(0, 0, 2), p1U16(0), []byte("AB"), p1I16(8))
			data := p1Spec(rec).build()
			compat := p1CheckSoftRecord(t, data, nil, 40, 0, META_EXTTEXTOUT, "META_EXTTEXTOUT Dx array (4 bytes) exceeds remaining payload 2")
			if len(compat.Texts) != 1 || compat.Texts[0] != (Text{Str: "AB", X: 0, Y: 0}) {
				t.Fatalf("compatible Texts = %+v, want [{AB 0 0}]", compat.Texts)
			}
		})
	})

	t.Run("TextOutPayloadErrors", func(t *testing.T) {
		cases := []struct {
			name string
			rec  []byte
			opts []Option
			msg  string
		}{
			{
				name: "NegativeStringLength",
				rec:  p1Rec(META_TEXTOUT, p1I16(-1), p1I16(0, 0)),
				msg:  "META_TEXTOUT negative string length -1",
			},
			{
				name: "StringLengthLimit",
				rec:  p1Rec(META_TEXTOUT, p1I16(10), make([]byte, 10), p1I16(0, 0)),
				opts: []Option{WithLimits(Limits{MaxStringLength: 8})},
				msg:  "META_TEXTOUT string length 10 exceeds limit 8",
			},
			{
				name: "StringExceedsPayload",
				rec:  p1Rec(META_TEXTOUT, p1I16(8), []byte("AB"), p1I16(0, 0)),
				msg:  "META_TEXTOUT string length 8 exceeds record payload 6",
			},
			{
				name: "CoordinatesMissing",
				rec:  p1Rec(META_TEXTOUT, p1I16(2), []byte("AB")),
				msg:  "META_TEXTOUT record too small for coordinates",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				p1CheckHardRecord(t, p1Spec(tc.rec).build(), tc.opts, 40, 0, META_TEXTOUT, tc.msg)
			})
		}
	})
}

// ---------------------------------------------------------------------------
// DIB checks
// ---------------------------------------------------------------------------

func p1SuiteDIBDirect(t *testing.T) {
	t.Run("ValidateDIB", func(t *testing.T) {
		coreTruncated := p1Join(p1U32(12), []byte{0, 0, 0, 0})
		infoTruncated := p1Join(p1U32(40), make([]byte, 16))
		cases := []struct {
			name      string
			dib       []byte
			maxPixels int
			wantErr   string
		}{
			{name: "TooShort", dib: []byte{1, 2}, wantErr: "dib too short: 2 bytes"},
			{name: "Empty", dib: nil, wantErr: "dib too short: 0 bytes"},
			{name: "CoreTruncated", dib: coreTruncated, wantErr: "core dib header truncated: 8 bytes"},
			{name: "CoreZeroDimensions", dib: p1CoreDIB(0, 0, 1, 24), wantErr: "invalid core dib dimensions 0x0"},
			{name: "CoreZeroHeight", dib: p1CoreDIB(16, 0, 1, 24), wantErr: "invalid core dib dimensions 16x0"},
			{name: "CorePixelLimit", dib: p1CoreDIB(10, 10, 1, 24), maxPixels: 10, wantErr: "dib pixel count 100 exceeds limit 10"},
			{name: "CoreValid", dib: p1CoreDIB(10, 10, 1, 24)},
			{name: "InfoTruncated", dib: infoTruncated, wantErr: "dib info header truncated: 20 bytes"},
			{name: "InfoZeroWidth", dib: p1DIB(0, 1, 24, nil), wantErr: "invalid dib dimensions 0x1"},
			{name: "InfoZeroHeight", dib: p1DIB(5, 0, 24, nil), wantErr: "invalid dib dimensions 5x0"},
			{name: "InfoNegativeWidth", dib: p1DIB(-2, 3, 24, nil)},
			{name: "InfoNegativeHeight", dib: p1DIB(2, -3, 24, nil)},
			{name: "InfoPixelLimit", dib: p1DIB(100, 100, 24, nil), maxPixels: 10, wantErr: "dib pixel count 10000 exceeds limit 10"},
			{name: "InfoValid", dib: p1DIB(2, 2, 24, nil)},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				limits := defaultLimits()
				if tc.maxPixels != 0 {
					limits.MaxDIBPixels = tc.maxPixels
				}
				w := &WMF{safety: wmfSafety{limits: limits}}
				err := w.validateDIB(tc.dib)
				if tc.wantErr == "" {
					if err != nil {
						t.Fatalf("validateDIB() error = %v, want nil", err)
					}
					return
				}
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("validateDIB() error = %v, want %q", err, tc.wantErr)
				}
			})
		}
	})

	t.Run("CheckDIBModes", func(t *testing.T) {
		strict := &WMF{safety: wmfSafety{strict: true, limits: defaultLimits()}}
		ok, err := strict.checkDIB([]byte{1, 2})
		if ok {
			t.Fatal("strict checkDIB must reject invalid DIB")
		}
		if err == nil || err.Error() != "invalid DIB: dib too short: 2 bytes" {
			t.Fatalf("strict checkDIB error = %v", err)
		}
		ok, err = strict.checkDIB(p1DIB(1, 1, 24, nil))
		if !ok || err != nil {
			t.Fatalf("strict checkDIB(valid) = %v, %v; want true, nil", ok, err)
		}

		compat := &WMF{safety: wmfSafety{limits: defaultLimits()}}
		compat.safety.curOffset = 12
		compat.safety.curIndex = 3
		compat.safety.curFunction = META_STRETCHDIB
		ok, err = compat.checkDIB([]byte{1, 2})
		if ok || err != nil {
			t.Fatalf("compatible checkDIB = %v, %v; want false, nil", ok, err)
		}
		p1ExpectDiags(t, compat, p1RecDiag(12, 3, META_STRETCHDIB, "invalid DIB: dib too short: 2 bytes"))
		ok, err = compat.checkDIB(p1DIB(1, 1, 24, nil))
		if !ok || err != nil {
			t.Fatalf("compatible checkDIB(valid) = %v, %v; want true, nil", ok, err)
		}
	})

	t.Run("BitmapHelpers", func(t *testing.T) {
		empty := META_STRETCHDIB_Record{}
		if _, err := empty.Bitmap(); err == nil || err.Error() != "empty dib" {
			t.Fatalf("empty Bitmap() error = %v, want %q", err, "empty dib")
		}
		if got := empty.decodeToBase64(); got != "" {
			t.Fatalf("empty decodeToBase64() = %q, want empty", got)
		}

		short := META_STRETCHDIB_Record{dib: p1U32(40)}
		if _, err := short.Bitmap(); err == nil || err.Error() != "invalid DIB: 4 bytes is smaller than BITMAPINFOHEADER" {
			t.Fatalf("short Bitmap() error = %v", err)
		}
		if got := short.decodeToBase64(); got != "" {
			t.Fatalf("short decodeToBase64() = %q, want empty", got)
		}
		if dibToBmp(short.dib) != nil {
			t.Fatal("dibToBmp(short) must return nil")
		}

		validDIB := p1DIB(1, 1, 24, []byte{0, 0, 255, 0})
		if len(validDIB) != 44 {
			t.Fatalf("validDIB length = %d, want 44", len(validDIB))
		}
		rec := META_STRETCHDIB_Record{dib: validDIB}
		img, err := rec.Bitmap()
		if err != nil {
			t.Fatalf("Bitmap() error: %v", err)
		}
		if img == nil || img.Bounds().Dx() != 1 || img.Bounds().Dy() != 1 {
			t.Fatalf("Bitmap() bounds = %v, want 1x1", img.Bounds())
		}

		const prefix = "data:image/bmp;base64,"
		encoded := rec.decodeToBase64()
		if !strings.HasPrefix(encoded, prefix) {
			t.Fatalf("decodeToBase64() = %q, want prefix %q", encoded, prefix)
		}
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(encoded, prefix))
		if err != nil {
			t.Fatalf("decode base64: %v", err)
		}
		wantBMP := dibToBmp(validDIB)
		if len(wantBMP) != len(validDIB)+14 {
			t.Fatalf("dibToBmp() length = %d, want %d", len(wantBMP), len(validDIB)+14)
		}
		if !bytes.Equal(raw, wantBMP) {
			t.Fatal("decoded base64 payload does not match dibToBmp output")
		}
	})

	t.Run("ToStretchDIBMapping", func(t *testing.T) {
		stretch := META_DIBSTRETCHBLT_Record{
			RasterOperation: 0x11111111,
			SrcHeight:       1, SrcWidth: 2, YSrc: 3, XSrc: 4,
			DestHeight: 5, DestWidth: 6, YDest: 7, XDest: 8,
			dib: []byte{9},
		}.toStretchDIB()
		wantStretch := META_STRETCHDIB_Record{
			RasterOperation: 0x11111111,
			ColorUsage:      DIB_RGB_COLORS,
			SrcHeight:       1, SrcWidth: 2, YSrc: 3, XSrc: 4,
			DestHeight: 5, DestWidth: 6, yDst: 7, xDst: 8,
			dib: []byte{9},
		}
		if stretch.RasterOperation != wantStretch.RasterOperation || stretch.ColorUsage != wantStretch.ColorUsage ||
			stretch.SrcHeight != wantStretch.SrcHeight || stretch.SrcWidth != wantStretch.SrcWidth ||
			stretch.YSrc != wantStretch.YSrc || stretch.XSrc != wantStretch.XSrc ||
			stretch.DestHeight != wantStretch.DestHeight || stretch.DestWidth != wantStretch.DestWidth ||
			stretch.yDst != wantStretch.yDst || stretch.xDst != wantStretch.xDst ||
			!bytes.Equal(stretch.dib, wantStretch.dib) {
			t.Fatalf("DIBSTRETCHBLT.toStretchDIB() = %+v, want %+v", stretch, wantStretch)
		}

		bitblt := META_DIBBITBLT_Record{
			RasterOperation: 0x22222222,
			YSrc:            1, XSrc: 2, Height: 3, Width: 4, YDest: 5, XDest: 6,
			dib: []byte{7},
		}.toStretchDIB()
		if bitblt.RasterOperation != 0x22222222 || bitblt.ColorUsage != DIB_RGB_COLORS ||
			bitblt.SrcHeight != 3 || bitblt.SrcWidth != 4 ||
			bitblt.DestHeight != 3 || bitblt.DestWidth != 4 ||
			bitblt.YSrc != 1 || bitblt.XSrc != 2 || bitblt.yDst != 5 || bitblt.xDst != 6 ||
			!bytes.Equal(bitblt.dib, []byte{7}) {
			t.Fatalf("DIBBITBLT.toStretchDIB() = %+v", bitblt)
		}
	})
}

func p1SuiteDIBRecords(t *testing.T) {
	validDIB := p1DIB(1, 1, 24, []byte{0, 0, 255, 0})
	stretchDims := [8]int16{1, 1, 0, 0, 1, 1, 0, 0}
	bitDims := [6]int16{0, 0, 1, 1, 0, 0}

	t.Run("ValidDrawingRecords", func(t *testing.T) {
		records := [][]byte{
			p1StretchDIBRecord(ropSRCCOPY, DIB_RGB_COLORS, stretchDims, validDIB),
			p1DIBStretchBltRecord(ropSRCCOPY, stretchDims, validDIB),
			p1DIBBitBltRecord(ropSRCCOPY, bitDims, validDIB),
			p1DIBStretchBltRecord(ropSRCCOPY, [8]int16{}, nil),
			p1DIBBitBltRecord(ropSRCCOPY, [6]int16{}, nil),
			p1Rec(META_DIBBITBLT, p1U32(ropSRCCOPY), p1I16(0, 0, 1, 1, 0, 0), p1U16(0)),
		}
		data := p1Spec(records...).build()
		doc, err := NewWMF(data, WithStrict())
		if err != nil {
			t.Fatalf("strict parse: %v", err)
		}
		p1ExpectDiags(t, doc)
	})

	t.Run("StretchDIBTooSmall", func(t *testing.T) {
		data := p1Spec(p1StretchDIBRecord(ropSRCCOPY, DIB_RGB_COLORS, [8]int16{}, nil)).build()
		p1CheckHardRecord(t, data, nil, 40, 0, META_STRETCHDIB, "invalid STRETCHDIB size")
	})

	t.Run("StretchDIBCoreHeaderSkipped", func(t *testing.T) {
		data := p1Spec(p1StretchDIBRecord(ropSRCCOPY, DIB_RGB_COLORS, stretchDims, p1U32(12))).build()
		doc, err := NewWMF(data, WithStrict())
		if err != nil {
			t.Fatalf("strict parse of 0x0C DIB header: %v", err)
		}
		p1ExpectDiags(t, doc)
	})

	t.Run("StretchDIBInfoHeaderTruncated", func(t *testing.T) {
		data := p1Spec(p1StretchDIBRecord(ropSRCCOPY, DIB_RGB_COLORS, stretchDims, p1U32(40))).build()
		p1CheckSoftRecord(t, data, nil, 40, 0, META_STRETCHDIB, "invalid DIB: dib info header truncated: 4 bytes")
	})

	t.Run("StretchDIBInvalidDimensions", func(t *testing.T) {
		data := p1Spec(p1StretchDIBRecord(ropSRCCOPY, DIB_RGB_COLORS, stretchDims, p1DIB(0, 1, 24, nil))).build()
		p1CheckSoftRecord(t, data, nil, 40, 0, META_STRETCHDIB, "invalid DIB: invalid dib dimensions 0x1")
	})

	t.Run("StretchDIBPixelLimit", func(t *testing.T) {
		data := p1Spec(p1StretchDIBRecord(ropSRCCOPY, DIB_RGB_COLORS, stretchDims, p1DIB(100, 100, 24, nil))).build()
		p1CheckSoftRecord(t, data, []Option{WithLimits(Limits{MaxDIBPixels: 10})}, 40, 0, META_STRETCHDIB, "invalid DIB: dib pixel count 10000 exceeds limit 10")
	})

	t.Run("StretchDIBSizeLimit", func(t *testing.T) {
		data := p1Spec(p1StretchDIBRecord(ropSRCCOPY, DIB_RGB_COLORS, stretchDims, validDIB)).build()
		p1CheckHardRecord(t, data, []Option{WithLimits(Limits{MaxDIBBytes: 10})}, 40, 0, META_STRETCHDIB, "META_STRETCHDIB DIB size 44 exceeds limit 10")
	})

	t.Run("DIBStretchBltTooSmall", func(t *testing.T) {
		data := p1Spec(p1RecSize(12, META_DIBSTRETCHBLT, make([]byte, 18))).build()
		p1CheckHardRecord(t, data, nil, 40, 0, META_DIBSTRETCHBLT, "META_DIBSTRETCHBLT record too small: payload 18")
	})

	t.Run("DIBBitBltTooSmall", func(t *testing.T) {
		data := p1Spec(p1RecSize(10, META_DIBBITBLT, make([]byte, 14))).build()
		p1CheckHardRecord(t, data, nil, 40, 0, META_DIBBITBLT, "META_DIBBITBLT record too small: payload 14")
	})

	t.Run("DIBStretchBltSizeLimit", func(t *testing.T) {
		data := p1Spec(p1DIBStretchBltRecord(ropSRCCOPY, [8]int16{}, []byte{1, 2})).build()
		p1CheckHardRecord(t, data, []Option{WithLimits(Limits{MaxDIBBytes: 1})}, 40, 0, META_DIBSTRETCHBLT, "META_DIBSTRETCHBLT DIB size 2 exceeds limit 1")
	})

	t.Run("DIBBitBltPayloadLimit", func(t *testing.T) {
		data := p1Spec(p1DIBBitBltRecord(ropSRCCOPY, [6]int16{}, make([]byte, 4))).build()
		p1CheckHardRecord(t, data, []Option{WithLimits(Limits{MaxRecordBytes: 19})}, 40, 0, META_DIBBITBLT, "record payload 20 exceeds limit 19")
	})

	t.Run("DIBStretchBltTooShortDIB", func(t *testing.T) {
		data := p1Spec(p1DIBStretchBltRecord(ropSRCCOPY, [8]int16{}, []byte{1, 2})).build()
		p1CheckSoftRecord(t, data, nil, 40, 0, META_DIBSTRETCHBLT, "invalid DIB: dib too short: 2 bytes")
	})

	t.Run("DIBBitBltTruncatedDIB", func(t *testing.T) {
		data := p1Spec(p1DIBBitBltRecord(ropSRCCOPY, [6]int16{}, make([]byte, 4))).build()
		p1CheckSoftRecord(t, data, nil, 40, 0, META_DIBBITBLT, "invalid DIB: dib info header truncated: 4 bytes")
	})
}

// ---------------------------------------------------------------------------
// Input/object limits and strict-mode option
// ---------------------------------------------------------------------------

func p1SuiteLimits(t *testing.T) {
	t.Run("MaxInputBytes", func(t *testing.T) {
		data := p1Spec(p1TextOutRecord([]byte("AB"), 1, 2)).build()
		for _, strict := range []bool{false, true} {
			opts := []Option{WithLimits(Limits{MaxInputBytes: 8})}
			if strict {
				opts = append(opts, WithStrict())
			}
			doc, err := NewWMF(data, opts...)
			if doc != nil {
				t.Fatalf("strict=%v: expected nil document, got %+v", strict, doc)
			}
			p1ExpectOrdinaryError(t, err, fmt.Sprintf("wmf: input size %d exceeds limit 8", len(data)))
		}
		doc, err := NewWMF(data, WithStrict(), WithLimits(Limits{MaxInputBytes: len(data)}))
		if err != nil {
			t.Fatalf("input at the exact limit must be accepted: %v", err)
		}
		p1ExpectDiags(t, doc)
	})

	t.Run("MaxObjects", func(t *testing.T) {
		s := p1Spec()
		s.numObjects = 2
		data := s.build()
		for _, strict := range []bool{false, true} {
			opts := []Option{WithLimits(Limits{MaxObjects: 1})}
			if strict {
				opts = append(opts, WithStrict())
			}
			doc, err := NewWMF(data, opts...)
			if doc != nil {
				t.Fatalf("strict=%v: expected nil document, got %+v", strict, doc)
			}
			p1ExpectOrdinaryError(t, err, "wmf: object count 2 exceeds limit 1")
		}
		doc, err := NewWMF(data, WithStrict(), WithLimits(Limits{MaxObjects: 2}))
		if err != nil {
			t.Fatalf("object count at the exact limit must be accepted: %v", err)
		}
		p1ExpectDiags(t, doc)
		if len(doc.objects) != 2 {
			t.Fatalf("objects length = %d, want 2", len(doc.objects))
		}
	})

	t.Run("StrictModeOption", func(t *testing.T) {
		s := p1Spec()
		s.trailing = []byte{1, 2, 3, 4}
		data := s.build()
		const msg = "trailing 4 bytes after EOF"

		doc, err := NewWMF(data, WithStrictMode(false))
		if err != nil {
			t.Fatalf("WithStrictMode(false): unexpected error: %v", err)
		}
		p1ExpectDiags(t, doc, p1RecDiag(40, 0, 0, msg))

		_, err = NewWMF(data, WithStrictMode(true))
		p1ExpectRecordError(t, err, 40, 0, 0, msg)

		doc, err = NewWMF(data, WithStrict(), WithStrictMode(false))
		if err != nil {
			t.Fatalf("WithStrictMode(false) must override WithStrict(): %v", err)
		}
		p1ExpectDiags(t, doc, p1RecDiag(40, 0, 0, msg))
	})
}

// ---------------------------------------------------------------------------
// Bundled samples
// ---------------------------------------------------------------------------

func p1SuiteSamples(t *testing.T) {
	names := []string{"2doorvan.wmf", "image1.wmf", "image4.wmf"}
	read := func(t *testing.T, name string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatalf("read fixture %s: %v", name, err)
		}
		return data
	}

	t.Run("2doorvanStrict", func(t *testing.T) {
		data := read(t, "2doorvan.wmf")
		doc, err := NewWMF(data, WithStrict())
		if doc != nil {
			t.Fatalf("expected nil document, got %+v", doc)
		}
		re := p1ExpectRecordError(t, err, 7746, 319, 0, "trailing 46 bytes after EOF")
		if re.Name != "0x0000" {
			t.Fatalf("RecordError.Name = %q, want %q", re.Name, "0x0000")
		}
	})

	t.Run("2doorvanCompatible", func(t *testing.T) {
		data := read(t, "2doorvan.wmf")
		doc, err := NewWMF(data)
		if err != nil {
			t.Fatalf("compatible parse: %v", err)
		}
		p1ExpectDiags(t, doc, p1RecDiag(7746, 319, 0, "trailing 46 bytes after EOF"))
	})

	for _, name := range []string{"image1.wmf", "image4.wmf"} {
		t.Run(name, func(t *testing.T) {
			data := read(t, name)
			doc, err := NewWMF(data, WithStrict())
			if err != nil {
				t.Fatalf("strict parse: %v", err)
			}
			p1ExpectDiags(t, doc)
			if doc.safety.declaredEnd != int64(len(data)) {
				t.Fatalf("declaredEnd = %d, want %d", doc.safety.declaredEnd, len(data))
			}
			compat, err := NewWMF(data)
			if err != nil {
				t.Fatalf("compatible parse: %v", err)
			}
			p1ExpectDiags(t, compat)
		})
	}

	t.Run("CompatibleRender", func(t *testing.T) {
		for _, name := range names {
			t.Run(name, func(t *testing.T) {
				data := read(t, name)
				img, err := RenderToImage(data, 720, 720)
				if err != nil {
					t.Fatalf("RenderToImage: %v", err)
				}
				if img == nil {
					t.Fatal("RenderToImage returned a nil image")
				}
			})
		}
	})
}
