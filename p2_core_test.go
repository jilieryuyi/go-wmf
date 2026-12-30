package wmf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// runP2CoreSuite 覆盖 P2：DC 默认值、状态记录、映射模式、Save/RestoreDC、对象表与坐标变换。
// 入口由 wmf_test.go 的 TestNewWMFTestdata 调用，避免新增顶层 Test* 影响覆盖清单。
func runP2CoreSuite(t *testing.T) {
	t.Run("P2Defaults", p2SuiteDefaults)
	t.Run("P2DCRecords", p2SuiteDCRecords)
	t.Run("P2MappingRecords", p2SuiteMappingRecords)
	t.Run("P2SaveRestoreDC", p2SuiteSaveRestoreDC)
	t.Run("P2ObjectTable", p2SuiteObjectTable)
	t.Run("P2LogicalToDevice", p2SuiteLogicalToDevice)
	t.Run("P2SamplesRegression", p2SuiteSamplesRegression)
}

// ---------------------------------------------------------------------------
// Builders and helpers
// ---------------------------------------------------------------------------

func p2SetMapModeRec(mode uint16) []byte { return p1Rec(META_SETMAPMODE, p1U16(mode)) }

func p2SetROP2Rec(mode uint16) []byte { return p1Rec(META_SETROP2, p1U16(mode)) }

func p2SetStretchModeRec(mode uint16) []byte { return p1Rec(META_SETSTRETCHBLTMODE, p1U16(mode)) }

func p2SetBkModeRec(mode uint16) []byte { return p1Rec(META_SETBKMODE, p1U16(mode)) }

func p2SetTextAlignRec(mode, reserved uint16) []byte {
	return p1Rec(META_SETTEXTALIGN, p1U16(mode, reserved))
}

func p2SetCharExtraRec(extra uint16) []byte { return p1Rec(META_SETTEXTCHAREXTRA, p1U16(extra)) }

func p2SetPolyFillModeRec(mode uint16) []byte { return p1Rec(META_SETPOLYFILLMODE, p1U16(mode)) }

func p2ColorBytes(c ColorRef) []byte { return []byte{c.Red, c.Green, c.Blue, c.Reserved} }

func p2SetBkColorRec(c ColorRef) []byte { return p1Rec(META_SETBKCOLOR, p2ColorBytes(c)) }

func p2SetTextColorRec(c ColorRef) []byte { return p1Rec(META_SETTEXTCOLOR, p2ColorBytes(c)) }

func p2SetWindowOrgRec(y, x int16) []byte { return p1Rec(META_SETWINDOWORG, p1I16(y, x)) }

func p2SetWindowExtRec(y, x int16) []byte { return p1Rec(META_SETWINDOWEXT, p1I16(y, x)) }

func p2SetViewportOrgRec(y, x int16) []byte { return p1Rec(META_SETVIEWPORTORG, p1I16(y, x)) }

func p2SetViewportExtRec(y, x int16) []byte { return p1Rec(META_SETVIEWPORTEXT, p1I16(y, x)) }

func p2OffsetWindowOrgRec(y, x int16) []byte { return p1Rec(META_OFFSETWINDOWORG, p1I16(y, x)) }

func p2OffsetViewportOrgRec(y, x int16) []byte {
	return p1Rec(META_OFFSETVIEWPORTORG, p1I16(y, x))
}

func p2ScaleWindowExtRec(yDenom, yNum, xDenom, xNum int16) []byte {
	return p1Rec(META_SCALEWINDOWEXT, p1I16(yDenom, yNum, xDenom, xNum))
}

func p2ScaleViewportExtRec(yDenom, yNum, xDenom, xNum int16) []byte {
	return p1Rec(META_SCALEVIEWPORTEXT, p1I16(yDenom, yNum, xDenom, xNum))
}

func p2SelectObjectRec(idx uint16) []byte { return p1Rec(META_SELECTOBJECT, p1U16(idx)) }

func p2DeleteObjectRec(idx uint16) []byte { return p1Rec(META_DELETEOBJECT, p1U16(idx)) }

func p2SelectPaletteRec(idx uint16) []byte { return p1Rec(META_SELECTPALETTE, p1U16(idx)) }

func p2SaveDCRec() []byte { return p1Rec(META_SAVEDC) }

func p2RestoreDCRec(saved int16) []byte { return p1Rec(META_RESTOREDC, p1U16(uint16(saved))) }

func p2CreateFontRec(height int16, face string) []byte {
	f := wmfFont{Height: height}
	copy(f.Facename[:], face)
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, f)
	return p1Rec(META_CREATEFONTINDIRECT, b.Bytes())
}

func p2CreatePenRec(style uint16, wx, wy int16, c ColorRef) []byte {
	return p1Rec(META_CREATEPENINDIRECT, p1U16(style), p1I16(wx, wy), p2ColorBytes(c))
}

func p2CreateBrushRec(style uint16, c ColorRef, hatch uint16) []byte {
	return p1Rec(META_CREATEBRUSHINDIRECT, p1U16(style), p2ColorBytes(c), p1U16(hatch))
}

func p2CreatePaletteRec(start, entries uint16, entryData []byte) []byte {
	return p1CreatePaletteRecord(start, entries, entryData)
}

func p2Offsets(records ...[]byte) []int64 {
	out := make([]int64, len(records))
	off := int64(p1PlaceableHeaderBytes)
	for i, r := range records {
		out[i] = off
		off += int64(len(r))
	}
	return out
}

func p2Parse(t *testing.T, data []byte, opts ...Option) *WMF {
	t.Helper()
	doc, err := NewWMF(data, opts...)
	if err != nil {
		t.Fatalf("NewWMF: unexpected error: %v", err)
	}
	if doc == nil {
		t.Fatal("NewWMF returned a nil document without error")
	}
	return doc
}

func p2MustParse(t *testing.T, s p1DocSpec, opts ...Option) *WMF {
	t.Helper()
	return p2Parse(t, s.build(), opts...)
}

// p2SoftAt 以文档内第 idx 条记录为出错点，分别验证严格模式的 *RecordError 与兼容模式的诊断。
func p2SoftAt(t *testing.T, s p1DocSpec, opts []Option, idx int, msg string) *WMF {
	t.Helper()
	if idx < 0 || idx >= len(s.records) {
		t.Fatalf("p2SoftAt: record index %d out of range (%d records)", idx, len(s.records))
	}
	offs := p2Offsets(s.records...)
	fn := binary.LittleEndian.Uint16(s.records[idx][4:6])
	return p1CheckSoftRecord(t, s.build(), opts, offs[idx], idx, fn, msg)
}

func p2AlmostEqual(a, b float64) bool {
	if a == b {
		return true
	}
	diff := math.Abs(a - b)
	scale := math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
	return diff <= 1e-9*scale
}

func p2Almost(t *testing.T, got, want float64, label string) {
	t.Helper()
	if !p2AlmostEqual(got, want) {
		t.Errorf("%s = %v, want %v", label, got, want)
	}
}

func p2CheckLogical(t *testing.T, w *WMF, x, y, wantX, wantY float64, label string) {
	t.Helper()
	dx, dy := w.logicalToDevice(x, y)
	p2Almost(t, dx, wantX, label+" dx")
	p2Almost(t, dy, wantY, label+" dy")
}

func p2SampleData(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

// ---------------------------------------------------------------------------
// P2Defaults
// ---------------------------------------------------------------------------

func p2SuiteDefaults(t *testing.T) {
	doc := p2MustParse(t, p1Spec())
	p1ExpectDiags(t, doc)
	strict := p2MustParse(t, p1Spec(), WithStrict())
	p1ExpectDiags(t, strict)
	if strict.dc != doc.dc {
		t.Errorf("strict and compatible default DC differ:\n strict=%+v\n compat=%+v", strict.dc, doc.dc)
	}
	if doc.scale != 1 {
		t.Errorf("default scale = %v, want 1", doc.scale)
	}
	if len(doc.objects) != 16 {
		t.Fatalf("len(objects) = %d, want 16", len(doc.objects))
	}
	for i, obj := range doc.objects {
		if obj != nil {
			t.Errorf("default objects[%d] = %T, want nil", i, obj)
		}
	}

	dc := doc.dc
	if dc.mapMode != MM_TEXT {
		t.Errorf("default mapMode = %d, want MM_TEXT(%d)", dc.mapMode, MM_TEXT)
	}
	if dc.rop2 != R2_COPYPEN {
		t.Errorf("default rop2 = %d, want R2_COPYPEN(%d)", dc.rop2, R2_COPYPEN)
	}
	if dc.stretchMode != COLORONCOLOR {
		t.Errorf("default stretchMode = %d, want COLORONCOLOR(%d)", dc.stretchMode, COLORONCOLOR)
	}
	if dc.charExtra != 0 {
		t.Errorf("default charExtra = %d, want 0", dc.charExtra)
	}
	if dc.selectedBrush != -1 || dc.selectedPen != -1 || dc.selectedFont != -1 || dc.selectedPalette != -1 {
		t.Errorf("default selected = (brush %d, pen %d, font %d, palette %d), want all -1",
			dc.selectedBrush, dc.selectedPen, dc.selectedFont, dc.selectedPalette)
	}
	if dc.textAlign != "left" || dc.verticalAlign != "top" || dc.textAlignMode != 0 {
		t.Errorf("default text align = (%q, %q, %#x), want (left, top, 0)", dc.textAlign, dc.verticalAlign, dc.textAlignMode)
	}
	if dc.fillMode != OPAQUE {
		t.Errorf("default fillMode = %d, want OPAQUE(%d)", dc.fillMode, OPAQUE)
	}
	if dc.polyfillmode != ALTERNATE {
		t.Errorf("default polyfillmode = %d, want ALTERNATE(%d)", dc.polyfillmode, ALTERNATE)
	}
	if dc.textColor != "#000" {
		t.Errorf("default textColor = %q, want #000", dc.textColor)
	}
	if dc.fillColor != (ColorRef{}) {
		t.Errorf("default fillColor = %+v, want zero", dc.fillColor)
	}
	if dc.brush != (LogBrush{BrushStyle: BS_NULL}) {
		t.Errorf("default brush = %+v, want BS_NULL", dc.brush)
	}
	if dc.pen != (Pen{Width: PointS{X: 1}}) {
		t.Errorf("default pen = %+v, want solid width 1", dc.pen)
	}
	if dc.font != (wmfFont{}) {
		t.Errorf("default font = %+v, want zero", dc.font)
	}
	if dc.wx != 0 || dc.wy != 0 || dc.ww != 0 || dc.wh != 0 || dc.wox != 0 || dc.woy != 0 {
		t.Errorf("default window = (wx %d, wy %d, ww %d, wh %d, wox %d, woy %d), want zeros",
			dc.wx, dc.wy, dc.ww, dc.wh, dc.wox, dc.woy)
	}
	if dc.vx != 0 || dc.vy != 0 || dc.vw != 0 || dc.vh != 0 {
		t.Errorf("default viewport = (vx %d, vy %d, vw %d, vh %d), want zeros", dc.vx, dc.vy, dc.vw, dc.vh)
	}
	if dc.wsx != 1 || dc.wsy != 1 || dc.mx != 1 || dc.my != 1 {
		t.Errorf("default scale/ratio = (wsx %v, wsy %v, mx %v, my %v), want all 1", dc.wsx, dc.wsy, dc.mx, dc.my)
	}
	if dc.palette != nil || dc.clip != nil {
		t.Errorf("default palette/clip = (%v, %v), want nil", dc.palette, dc.clip)
	}
	if doc.dcStackIndex != 0 || len(doc.dcStack) != 0 {
		t.Errorf("default DC stack = (index %d, len %d), want empty", doc.dcStackIndex, len(doc.dcStack))
	}

	// 枚举校验 helper。
	for _, tc := range []struct {
		mode uint16
		want bool
	}{
		{0, false}, {1, true}, {MM_LOMETRIC, true}, {MM_ANISOTROPIC, true}, {MM_DPI, false}, {0xFFFF, false},
	} {
		if got := p2ValidMapMode(tc.mode); got != tc.want {
			t.Errorf("p2ValidMapMode(%d) = %v, want %v", tc.mode, got, tc.want)
		}
	}
	for _, tc := range []struct {
		mode uint16
		want bool
	}{
		{0, false}, {1, true}, {R2_COPYPEN, true}, {16, true}, {17, false}, {0xFFFF, false},
	} {
		if got := p2ValidROP2(tc.mode); got != tc.want {
			t.Errorf("p2ValidROP2(%d) = %v, want %v", tc.mode, got, tc.want)
		}
	}
	for _, tc := range []struct {
		mode uint16
		want bool
	}{
		{0, false}, {BLACKONWHITE, true}, {HALFTONE, true}, {HALFTONE + 1, false}, {0xFFFF, false},
	} {
		if got := p2ValidStretchMode(tc.mode); got != tc.want {
			t.Errorf("p2ValidStretchMode(%d) = %v, want %v", tc.mode, got, tc.want)
		}
	}

	// 数值 helper。
	for _, v := range []float64{0, 1, -1.5, math.MaxFloat64, math.SmallestNonzeroFloat64} {
		if !p2Finite(v) {
			t.Errorf("p2Finite(%v) = false, want true", v)
		}
	}
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if p2Finite(v) {
			t.Errorf("p2Finite(%v) = true, want false", v)
		}
	}
	for _, tc := range []struct{ in, want float64 }{
		{0, 1}, {math.Copysign(0, -1), 1}, {math.NaN(), 1}, {math.Inf(1), 1}, {math.Inf(-1), 1},
		{1, 1}, {2.5, 2.5}, {-3, -3}, {math.SmallestNonzeroFloat64, math.SmallestNonzeroFloat64},
	} {
		if got := p2NonZero(tc.in); got != tc.want {
			t.Errorf("p2NonZero(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
	for _, tc := range []struct{ in, want float64 }{
		{-1, -1}, {-0.001, -1}, {math.Inf(-1), -1}, {-math.MaxFloat64, -1},
		{0, 1}, {math.Copysign(0, -1), 1}, {3, 1}, {math.SmallestNonzeroFloat64, 1}, {math.NaN(), 1}, {math.Inf(1), 1},
	} {
		if got := p2Sign(tc.in); got != tc.want {
			t.Errorf("p2Sign(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}

	// 公制换算因子：按 Header.Inch 计算，缺失按 96 DPI。
	w96 := &WMF{Header: Header{Inch: 96}}
	for _, tc := range []struct {
		mode uint16
		want float64
	}{
		{MM_TEXT, 1}, {MM_LOMETRIC, 96.0 / 254}, {MM_HIMETRIC, 96.0 / 2540}, {MM_LOENGLISH, 96.0 / 100},
		{MM_HIENGLISH, 96.0 / 1000}, {MM_TWIPS, 96.0 / 1440}, {MM_ISOTROPIC, 1}, {MM_ANISOTROPIC, 1},
		{MM_DPI, 1}, {0, 1}, {99, 1}, {0xFFFF, 1},
	} {
		p2Almost(t, w96.p2MetricFactor(tc.mode), tc.want, fmt.Sprintf("p2MetricFactor(mode=%d, inch=96)", tc.mode))
	}
	w0 := &WMF{Header: Header{Inch: 0}}
	for _, tc := range []struct {
		mode uint16
		want float64
	}{
		{MM_LOMETRIC, 96.0 / 254}, {MM_HIMETRIC, 96.0 / 2540}, {MM_LOENGLISH, 96.0 / 100},
		{MM_HIENGLISH, 96.0 / 1000}, {MM_TWIPS, 96.0 / 1440},
	} {
		p2Almost(t, w0.p2MetricFactor(tc.mode), tc.want, fmt.Sprintf("p2MetricFactor(mode=%d, inch=0)", tc.mode))
	}
	w254 := &WMF{Header: Header{Inch: 254}}
	for _, tc := range []struct {
		mode uint16
		want float64
	}{
		{MM_LOMETRIC, 1}, {MM_HIMETRIC, 0.1}, {MM_LOENGLISH, 2.54}, {MM_HIENGLISH, 0.254}, {MM_TWIPS, 254.0 / 1440},
	} {
		p2Almost(t, w254.p2MetricFactor(tc.mode), tc.want, fmt.Sprintf("p2MetricFactor(mode=%d, inch=254)", tc.mode))
	}
	w2540 := &WMF{Header: Header{Inch: 2540}}
	for _, tc := range []struct {
		mode uint16
		want float64
	}{
		{MM_LOMETRIC, 10}, {MM_HIMETRIC, 1}, {MM_LOENGLISH, 25.4}, {MM_HIENGLISH, 2.54}, {MM_TWIPS, 2540.0 / 1440},
	} {
		p2Almost(t, w2540.p2MetricFactor(tc.mode), tc.want, fmt.Sprintf("p2MetricFactor(mode=%d, inch=2540)", tc.mode))
	}

	// p2RatioX / p2RatioY / p2SyncMapping。
	for _, tc := range []struct {
		name string
		dc   wmfDc
		want float64
	}{
		{"compute", wmfDc{ww: 100, vw: 200}, 2},
		{"compute overrides cache", wmfDc{ww: 100, vw: 200, mx: 9}, 2},
		{"both zero falls back to one", wmfDc{ww: 0, vw: 0, mx: 0}, 1},
		{"vw zero keeps cache", wmfDc{ww: 100, vw: 0, mx: 3}, 3},
		{"ww zero keeps cache", wmfDc{ww: 0, vw: 50, mx: 3}, 3},
		{"cache NaN falls back to one", wmfDc{mx: math.NaN()}, 1},
		{"cache +Inf falls back to one", wmfDc{mx: math.Inf(1)}, 1},
		{"cache -Inf falls back to one", wmfDc{mx: math.Inf(-1)}, 1},
		{"cache negative zero falls back to one", wmfDc{mx: math.Copysign(0, -1)}, 1},
		{"negative cache", wmfDc{mx: -4}, -4},
		{"negative both", wmfDc{ww: -100, vw: -200}, 2},
		{"mirrored", wmfDc{ww: 100, vw: -200}, -2},
		{"fraction", wmfDc{ww: 200, vw: 50}, 0.25},
	} {
		w := &WMF{dc: tc.dc}
		p2Almost(t, w.p2RatioX(), tc.want, "p2RatioX "+tc.name)
	}
	for _, tc := range []struct {
		name string
		dc   wmfDc
		want float64
	}{
		{"compute", wmfDc{wh: 100, vh: 300}, 3},
		{"compute overrides cache", wmfDc{wh: 100, vh: 300, my: 9}, 3},
		{"both zero falls back to one", wmfDc{wh: 0, vh: 0, my: 0}, 1},
		{"vh zero keeps cache", wmfDc{wh: 200, vh: 0, my: 0.5}, 0.5},
		{"wh zero keeps cache", wmfDc{wh: 0, vh: 80, my: 4}, 4},
		{"cache NaN falls back to one", wmfDc{my: math.NaN()}, 1},
		{"cache +Inf falls back to one", wmfDc{my: math.Inf(1)}, 1},
		{"cache -Inf falls back to one", wmfDc{my: math.Inf(-1)}, 1},
		{"negative cache", wmfDc{my: -4}, -4},
		{"mirrored", wmfDc{wh: 100, vh: -50}, -0.5},
		{"negative both", wmfDc{wh: -100, vh: -200}, 2},
	} {
		w := &WMF{dc: tc.dc}
		p2Almost(t, w.p2RatioY(), tc.want, "p2RatioY "+tc.name)
	}

	ws := &WMF{dc: wmfDc{ww: 200, vw: 100, wh: 50, vh: 200, mx: 9, my: 9}}
	ws.p2SyncMapping()
	p2Almost(t, ws.dc.mx, 0.5, "p2SyncMapping mx")
	p2Almost(t, ws.dc.my, 4, "p2SyncMapping my")

	ws = &WMF{dc: wmfDc{mx: 2, my: -3}}
	ws.p2SyncMapping()
	if ws.dc.mx != 2 || ws.dc.my != -3 {
		t.Errorf("p2SyncMapping on zero ranges = (%v, %v), want cached (2, -3)", ws.dc.mx, ws.dc.my)
	}
	ws = &WMF{}
	ws.p2SyncMapping()
	if ws.dc.mx != 1 || ws.dc.my != 1 {
		t.Errorf("p2SyncMapping on empty DC = (%v, %v), want (1, 1)", ws.dc.mx, ws.dc.my)
	}
	ws = &WMF{dc: wmfDc{ww: 100, vw: 0, mx: -2, wh: 0, vh: 0, my: 0}}
	ws.p2SyncMapping()
	if ws.dc.mx != -2 || ws.dc.my != 1 {
		t.Errorf("p2SyncMapping mixed fallback = (%v, %v), want (-2, 1)", ws.dc.mx, ws.dc.my)
	}
}

// ---------------------------------------------------------------------------
// P2DCRecords
// ---------------------------------------------------------------------------

func p2SuiteDCRecords(t *testing.T) {
	red := ColorRef{Red: 255, Green: 0, Blue: 0}
	recs := [][]byte{
		p2SetMapModeRec(MM_ANISOTROPIC),
		p2SetROP2Rec(4),
		p2SetStretchModeRec(HALFTONE),
		p2SetCharExtraRec(7),
		p2SetPolyFillModeRec(uint16(WINDING)),
		p2SetBkColorRec(ColorRef{Red: 10, Green: 20, Blue: 30}),
		p2SetTextColorRec(red),
		p2SetBkModeRec(TRANSPARENT),
		p2SetTextAlignRec(uint16(TA_CENTER|TA_BOTTOM), 0x1234),
	}
	doc := p2MustParse(t, p1Spec(recs...), WithStrict())
	p1ExpectDiags(t, doc)
	dc := doc.dc
	if dc.mapMode != MM_ANISOTROPIC {
		t.Errorf("mapMode = %d, want MM_ANISOTROPIC(%d)", dc.mapMode, MM_ANISOTROPIC)
	}
	if dc.rop2 != 4 {
		t.Errorf("rop2 = %d, want 4", dc.rop2)
	}
	if dc.stretchMode != HALFTONE {
		t.Errorf("stretchMode = %d, want HALFTONE(%d)", dc.stretchMode, HALFTONE)
	}
	if dc.charExtra != 7 {
		t.Errorf("charExtra = %d, want 7", dc.charExtra)
	}
	if dc.polyfillmode != WINDING {
		t.Errorf("polyfillmode = %d, want WINDING(%d)", dc.polyfillmode, WINDING)
	}
	if dc.fillColor != (ColorRef{Red: 10, Green: 20, Blue: 30}) {
		t.Errorf("fillColor = %+v, want {10 20 30 0}", dc.fillColor)
	}
	if dc.textColor != "#FF0000" {
		t.Errorf("textColor = %q, want #FF0000", dc.textColor)
	}
	if dc.fillMode != TRANSPARENT {
		t.Errorf("fillMode = %d, want TRANSPARENT(%d)", dc.fillMode, TRANSPARENT)
	}
	if dc.textAlign != "center" || dc.verticalAlign != "bottom" || dc.textAlignMode != 0x000E {
		t.Errorf("text align = (%q, %q, %#x), want (center, bottom, 0x000E)", dc.textAlign, dc.verticalAlign, dc.textAlignMode)
	}

	// SETMAPMODE：枚举值宽容保存（含 0、MM_DPI、未知值）。
	for _, mode := range []uint16{MM_TEXT, MM_LOMETRIC, MM_HIMETRIC, MM_LOENGLISH, MM_HIENGLISH, MM_TWIPS, MM_ISOTROPIC, MM_ANISOTROPIC, MM_DPI, 0, 99, 0xFFFF} {
		d := p2MustParse(t, p1Spec(p2SetMapModeRec(mode)), WithStrict())
		p1ExpectDiags(t, d)
		if d.dc.mapMode != mode {
			t.Errorf("SETMAPMODE(%d): mapMode = %d", mode, d.dc.mapMode)
		}
	}

	// SETROP2：8/10 字节均可，保留位被忽略，枚举值宽容保存。
	for _, mode := range []uint16{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 0, 17, 0xFFFF} {
		d := p2MustParse(t, p1Spec(p2SetROP2Rec(mode)), WithStrict())
		p1ExpectDiags(t, d)
		if d.dc.rop2 != mode {
			t.Errorf("SETROP2(%d): rop2 = %d", mode, d.dc.rop2)
		}
	}
	for _, tc := range []struct {
		payload []byte
		want    uint16
	}{
		{p1U16(4, 0x1234), 4},
		{p1U16(0xFFFF, 0xFFFF), 0xFFFF},
		{p1U16(0, 0xBEEF), 0},
	} {
		d := p2MustParse(t, p1Spec(p1Rec(META_SETROP2, tc.payload)), WithStrict())
		p1ExpectDiags(t, d)
		if d.dc.rop2 != tc.want {
			t.Errorf("SETROP2 with reserved %x: rop2 = %d, want %d", tc.payload, d.dc.rop2, tc.want)
		}
	}

	// SETSTRETCHBLTMODE：1..4 与未知值宽容保存。
	for _, mode := range []uint16{BLACKONWHITE, WHITEONBLACK, COLORONCOLOR, HALFTONE, 0, 5, 0xFFFF} {
		d := p2MustParse(t, p1Spec(p2SetStretchModeRec(mode)), WithStrict())
		p1ExpectDiags(t, d)
		if d.dc.stretchMode != mode {
			t.Errorf("SETSTRETCHBLTMODE(%d): stretchMode = %d", mode, d.dc.stretchMode)
		}
	}
	for _, tc := range []struct {
		payload []byte
		want    uint16
	}{
		{p1U16(2, 0xBEEF), 2},
		{p1U16(0, 0xBEEF), 0},
		{p1U16(HALFTONE, 0xFFFF), HALFTONE},
	} {
		d := p2MustParse(t, p1Spec(p1Rec(META_SETSTRETCHBLTMODE, tc.payload)), WithStrict())
		p1ExpectDiags(t, d)
		if d.dc.stretchMode != tc.want {
			t.Errorf("SETSTRETCHBLTMODE with reserved %x: stretchMode = %d, want %d", tc.payload, d.dc.stretchMode, tc.want)
		}
	}

	// SETTEXTCHAREXTRA：整值保存。
	for _, extra := range []uint16{0, 1, 7, 255, 0x8000, 0xFFFF} {
		d := p2MustParse(t, p1Spec(p2SetCharExtraRec(extra)), WithStrict())
		p1ExpectDiags(t, d)
		if d.dc.charExtra != extra {
			t.Errorf("SETTEXTCHAREXTRA(%d): charExtra = %d", extra, d.dc.charExtra)
		}
	}

	// SETPOLYFILLMODE：宽容保存。
	for _, mode := range []uint16{uint16(ALTERNATE), uint16(WINDING), 0, 3, 0xFFFF} {
		d := p2MustParse(t, p1Spec(p2SetPolyFillModeRec(mode)), WithStrict())
		p1ExpectDiags(t, d)
		if d.dc.polyfillmode != mode {
			t.Errorf("SETPOLYFILLMODE(%d): polyfillmode = %d", mode, d.dc.polyfillmode)
		}
	}
	d := p2MustParse(t, p1Spec(p1Rec(META_SETPOLYFILLMODE, p1U16(uint16(WINDING), 0x5555))), WithStrict())
	p1ExpectDiags(t, d)
	if d.dc.polyfillmode != WINDING {
		t.Errorf("SETPOLYFILLMODE with reserved: polyfillmode = %d, want %d", d.dc.polyfillmode, WINDING)
	}

	// SETBKMODE：两枚举值及带保留字段的形式。
	for _, tc := range []struct {
		rec  []byte
		want uint16
	}{
		{p1Rec(META_SETBKMODE, p1U16(TRANSPARENT)), TRANSPARENT},
		{p1Rec(META_SETBKMODE, p1U16(OPAQUE)), OPAQUE},
		{p1Rec(META_SETBKMODE, p1U16(OPAQUE, 0x7777)), OPAQUE},
		{p1Rec(META_SETBKMODE, p1U16(TRANSPARENT, 0xFFFF)), TRANSPARENT},
	} {
		d := p2MustParse(t, p1Spec(tc.rec), WithStrict())
		p1ExpectDiags(t, d)
		if d.dc.fillMode != tc.want {
			t.Errorf("SETBKMODE payload %x: fillMode = %d, want %d", tc.rec, d.dc.fillMode, tc.want)
		}
	}

	// SETBKCOLOR / SETTEXTCOLOR：互不干扰。
	for _, tc := range []struct {
		c    ColorRef
		want ColorRef
	}{
		{ColorRef{}, ColorRef{}},
		{ColorRef{Red: 255}, ColorRef{Red: 255}},
		{ColorRef{Green: 255}, ColorRef{Green: 255}},
		{ColorRef{Blue: 255}, ColorRef{Blue: 255}},
		{ColorRef{Red: 1, Green: 2, Blue: 3}, ColorRef{Red: 1, Green: 2, Blue: 3}},
		{ColorRef{Red: 0xAB, Green: 0xCD, Blue: 0xEF}, ColorRef{Red: 0xAB, Green: 0xCD, Blue: 0xEF}},
	} {
		d := p2MustParse(t, p1Spec(p2SetBkColorRec(tc.c)), WithStrict())
		p1ExpectDiags(t, d)
		if d.dc.fillColor != tc.want {
			t.Errorf("SETBKCOLOR(%+v): fillColor = %+v", tc.c, d.dc.fillColor)
		}
		if d.dc.textColor != "#000" {
			t.Errorf("SETBKCOLOR(%+v): textColor = %q, want default #000", tc.c, d.dc.textColor)
		}
	}
	d = p2MustParse(t, p1Spec(p1Rec(META_SETBKCOLOR, []byte{1, 2, 3, 0xAB})), WithStrict())
	p1ExpectDiags(t, d)
	if d.dc.fillColor != (ColorRef{Red: 1, Green: 2, Blue: 3, Reserved: 0xAB}) {
		t.Errorf("SETBKCOLOR reserved byte not preserved: %+v", d.dc.fillColor)
	}
	for _, tc := range []struct {
		c    ColorRef
		want string
	}{
		{ColorRef{Red: 255}, "#FF0000"},
		{ColorRef{Green: 255}, "#00FF00"},
		{ColorRef{Blue: 255}, "#0000FF"},
		{ColorRef{}, "#000000"},
		{ColorRef{Red: 1, Green: 2, Blue: 3}, "#010203"},
		{ColorRef{Red: 10, Green: 11, Blue: 12}, "#0A0B0C"},
		{ColorRef{Red: 255, Green: 255, Blue: 255}, "#FFFFFF"},
	} {
		d := p2MustParse(t, p1Spec(p2SetTextColorRec(tc.c)), WithStrict())
		p1ExpectDiags(t, d)
		if d.dc.textColor != tc.want {
			t.Errorf("SETTEXTCOLOR(%+v): textColor = %q, want %q", tc.c, d.dc.textColor, tc.want)
		}
		if d.dc.fillColor != (ColorRef{}) {
			t.Errorf("SETTEXTCOLOR(%+v): fillColor = %+v, want default zero", tc.c, d.dc.fillColor)
		}
	}

	// SETTEXTALIGN：水平/垂直组合与保留位。
	for _, tc := range []struct {
		mode     uint16
		reserved uint16
		h, v     string
	}{
		{0x0000, 0, "left", "top"},
		{0x0001, 0, "left", "top"},
		{0x0002, 0, "right", "top"},
		{0x0006, 0, "center", "top"},
		{0x0008, 0, "left", "bottom"},
		{0x0018, 0, "left", "baseline"},
		{0x0010, 0, "left", "top"},
		{0x000A, 0, "right", "bottom"},
		{0x000E, 0, "center", "bottom"},
		{0x001E, 0, "center", "baseline"},
		{0x0106, 0, "center", "top"},
		{0x0118, 0, "left", "baseline"},
		{0x0007, 0, "center", "top"},
		{0x0009, 0, "left", "bottom"},
		{0x0011, 0, "left", "top"},
		{0x0004, 0, "left", "top"},
		{0x0003, 0, "right", "top"},
		{0x010A, 0, "right", "bottom"},
		{0xFFFF, 0, "center", "baseline"},
		{0x0002, 0xABCD, "right", "top"},
		{0x0006, 0xFFFF, "center", "top"},
	} {
		d := p2MustParse(t, p1Spec(p2SetTextAlignRec(tc.mode, tc.reserved)), WithStrict())
		p1ExpectDiags(t, d)
		if d.dc.textAlign != tc.h || d.dc.verticalAlign != tc.v || d.dc.textAlignMode != tc.mode {
			t.Errorf("SETTEXTALIGN(%#04x, reserved %#x) = (%q, %q, %#x), want (%q, %q, %#x)",
				tc.mode, tc.reserved, d.dc.textAlign, d.dc.verticalAlign, d.dc.textAlignMode, tc.h, tc.v, tc.mode)
		}
	}

	// 过短记录：软错误且保持先前状态。
	doc = p2SoftAt(t, p1Spec(p2SetROP2Rec(4), p1Rec(META_SETROP2)), nil, 1, "record too small for META_SETROP2")
	if doc.dc.rop2 != 4 {
		t.Errorf("short SETROP2 changed rop2 to %d, want 4", doc.dc.rop2)
	}
	def := p1CheckSoftRecord(t, p1Spec(p1Rec(META_SETROP2)).build(), nil, 40, 0, META_SETROP2, "record too small for META_SETROP2")
	if def.dc.rop2 != R2_COPYPEN {
		t.Errorf("short SETROP2 on default DC: rop2 = %d, want R2_COPYPEN", def.dc.rop2)
	}

	doc = p2SoftAt(t, p1Spec(p2SetStretchModeRec(BLACKONWHITE), p1Rec(META_SETSTRETCHBLTMODE)), nil, 1, "record too small for META_SETSTRETCHBLTMODE")
	if doc.dc.stretchMode != BLACKONWHITE {
		t.Errorf("short SETSTRETCHBLTMODE changed stretchMode to %d, want BLACKONWHITE", doc.dc.stretchMode)
	}
	def = p1CheckSoftRecord(t, p1Spec(p1Rec(META_SETSTRETCHBLTMODE)).build(), nil, 40, 0, META_SETSTRETCHBLTMODE, "record too small for META_SETSTRETCHBLTMODE")
	if def.dc.stretchMode != COLORONCOLOR {
		t.Errorf("short SETSTRETCHBLTMODE on default DC: stretchMode = %d, want COLORONCOLOR", def.dc.stretchMode)
	}

	doc = p2SoftAt(t, p1Spec(p2SetPolyFillModeRec(uint16(WINDING)), p1Rec(META_SETPOLYFILLMODE)), nil, 1, "record too small for META_SETPOLYFILLMODE")
	if doc.dc.polyfillmode != WINDING {
		t.Errorf("short SETPOLYFILLMODE changed polyfillmode to %d, want WINDING", doc.dc.polyfillmode)
	}
	def = p1CheckSoftRecord(t, p1Spec(p1Rec(META_SETPOLYFILLMODE)).build(), nil, 40, 0, META_SETPOLYFILLMODE, "record too small for META_SETPOLYFILLMODE")
	if def.dc.polyfillmode != ALTERNATE {
		t.Errorf("short SETPOLYFILLMODE on default DC: polyfillmode = %d, want ALTERNATE", def.dc.polyfillmode)
	}
}

// ---------------------------------------------------------------------------
// P2MappingRecords
// ---------------------------------------------------------------------------

func p2SuiteMappingRecords(t *testing.T) {
	recs := [][]byte{
		p2SetWindowOrgRec(10, 20),
		p2SetWindowExtRec(100, 200),
		p2SetViewportOrgRec(5, 7),
		p2SetViewportExtRec(50, 400),
		p2OffsetWindowOrgRec(-4, 6),
		p2OffsetWindowOrgRec(1, 2),
		p2OffsetViewportOrgRec(3, -2),
		p2OffsetViewportOrgRec(1, 1),
		p2ScaleWindowExtRec(2, 3, 4, 1),
		p2ScaleViewportExtRec(2, 1, 1, 3),
		p2ScaleWindowExtRec(0, 3, 0, 3),
	}
	doc := p2MustParse(t, p1Spec(recs...), WithStrict())
	p1ExpectDiags(t, doc)
	dc := doc.dc
	if dc.wx != 20 || dc.wy != 10 || dc.ww != 200 || dc.wh != 100 {
		t.Errorf("window = (wx %d, wy %d, ww %d, wh %d), want (20, 10, 200, 100)", dc.wx, dc.wy, dc.ww, dc.wh)
	}
	if dc.wox != 8 || dc.woy != -3 {
		t.Errorf("window origin offsets = (%d, %d), want (8, -3)", dc.wox, dc.woy)
	}
	if dc.vx != 6 || dc.vy != 9 || dc.vw != 1200 || dc.vh != 25 {
		t.Errorf("viewport = (vx %d, vy %d, vw %d, vh %d), want (6, 9, 1200, 25)", dc.vx, dc.vy, dc.vw, dc.vh)
	}
	p2Almost(t, dc.wsx, 0.25, "wsx")
	p2Almost(t, dc.wsy, 1.5, "wsy")
	p2Almost(t, dc.mx, 6, "mx")
	p2Almost(t, dc.my, 0.25, "my")

	// SCALEWINDOWEXT：分子或分母为 0 时该轴不缩放；可单独缩放一轴；支持负因子。
	doc = p2MustParse(t, p1Spec(p2ScaleWindowExtRec(2, 0, 2, 0)), WithStrict())
	p1ExpectDiags(t, doc)
	if doc.dc.wsx != 1 || doc.dc.wsy != 1 {
		t.Errorf("zero-numerator SCALEWINDOWEXT: ws = (%v, %v), want (1, 1)", doc.dc.wsx, doc.dc.wsy)
	}
	doc = p2MustParse(t, p1Spec(p2ScaleWindowExtRec(1, 5, 2, 0)), WithStrict())
	p1ExpectDiags(t, doc)
	if doc.dc.wsx != 1 || doc.dc.wsy != 5 {
		t.Errorf("single-axis SCALEWINDOWEXT: ws = (%v, %v), want (1, 5)", doc.dc.wsx, doc.dc.wsy)
	}
	doc = p2MustParse(t, p1Spec(p2ScaleWindowExtRec(1, -2, 1, -3)), WithStrict())
	p1ExpectDiags(t, doc)
	if doc.dc.wsx != -3 || doc.dc.wsy != -2 {
		t.Errorf("negative SCALEWINDOWEXT: ws = (%v, %v), want (-3, -2)", doc.dc.wsx, doc.dc.wsy)
	}
	if doc.dc.mx != 1 || doc.dc.my != 1 {
		t.Errorf("negative SCALEWINDOWEXT: mapping = (%v, %v), want (1, 1)", doc.dc.mx, doc.dc.my)
	}

	// SCALEVIEWPORTEXT：整数截断向零。
	doc = p2MustParse(t, p1Spec(
		p2SetWindowExtRec(100, 100),
		p2SetViewportExtRec(51, 101),
		p2ScaleViewportExtRec(2, 1, 2, 3),
	), WithStrict())
	p1ExpectDiags(t, doc)
	if doc.dc.vw != 151 || doc.dc.vh != 25 {
		t.Errorf("positive SCALEVIEWPORTEXT: viewport = (%d, %d), want truncated (151, 25)", doc.dc.vw, doc.dc.vh)
	}
	p2Almost(t, doc.dc.mx, 1.51, "positive SCALEVIEWPORTEXT mx")
	p2Almost(t, doc.dc.my, 0.25, "positive SCALEVIEWPORTEXT my")

	doc = p2MustParse(t, p1Spec(
		p2SetWindowExtRec(100, 100),
		p2SetViewportExtRec(-101, -101),
		p2ScaleViewportExtRec(2, 3, 2, 3),
	), WithStrict())
	p1ExpectDiags(t, doc)
	if doc.dc.vw != -151 || doc.dc.vh != -151 {
		t.Errorf("negative SCALEVIEWPORTEXT: viewport = (%d, %d), want truncated toward zero (-151, -151)", doc.dc.vw, doc.dc.vh)
	}
	p2Almost(t, doc.dc.mx, -1.51, "negative SCALEVIEWPORTEXT mx")
	p2Almost(t, doc.dc.my, -1.51, "negative SCALEVIEWPORTEXT my")

	// 窗口/视口范围为 0 时比例回退到缓存，缓存不可用时回退为 1。
	doc = p2MustParse(t, p1Spec(
		p2SetWindowExtRec(100, 100),
		p2SetViewportExtRec(50, 200),
		p2SetWindowExtRec(0, 0),
	), WithStrict())
	p1ExpectDiags(t, doc)
	if doc.dc.ww != 0 || doc.dc.wh != 0 {
		t.Errorf("zero window range: ww=%d wh=%d, want 0/0", doc.dc.ww, doc.dc.wh)
	}
	p2Almost(t, doc.dc.mx, 2, "zero window keeps cached mx")
	p2Almost(t, doc.dc.my, 0.5, "zero window keeps cached my")

	doc = p2MustParse(t, p1Spec(
		p2SetWindowExtRec(100, 100),
		p2SetViewportExtRec(50, 200),
		p2SetWindowExtRec(0, 0),
		p2SetViewportExtRec(0, 0),
	), WithStrict())
	p1ExpectDiags(t, doc)
	if doc.dc.ww != 0 || doc.dc.wh != 0 || doc.dc.vw != 0 || doc.dc.vh != 0 {
		t.Errorf("zero ranges: ww=%d wh=%d vw=%d vh=%d, want all 0", doc.dc.ww, doc.dc.wh, doc.dc.vw, doc.dc.vh)
	}
	p2Almost(t, doc.dc.mx, 2, "zero viewport keeps cached mx")
	p2Almost(t, doc.dc.my, 0.5, "zero viewport keeps cached my")

	doc = p2MustParse(t, p1Spec(p2SetWindowExtRec(0, 0)), WithStrict())
	p1ExpectDiags(t, doc)
	if doc.dc.mx != 1 || doc.dc.my != 1 {
		t.Errorf("zero window on fresh DC: mapping = (%v, %v), want (1, 1)", doc.dc.mx, doc.dc.my)
	}

	doc = p2MustParse(t, p1Spec(
		p2SetWindowExtRec(100, 200),
		p2SetViewportExtRec(25, 0),
	), WithStrict())
	p1ExpectDiags(t, doc)
	if doc.dc.ww != 200 || doc.dc.wh != 100 || doc.dc.vw != 0 || doc.dc.vh != 25 {
		t.Errorf("mixed zero axes: ww=%d wh=%d vw=%d vh=%d, want 200/100/0/25", doc.dc.ww, doc.dc.wh, doc.dc.vw, doc.dc.vh)
	}
	p2Almost(t, doc.dc.mx, 1, "mixed zero axes mx")
	p2Almost(t, doc.dc.my, 0.25, "mixed zero axes my")

	doc = p2MustParse(t, p1Spec(
		p2SetWindowExtRec(100, 100),
		p2SetViewportExtRec(-100, 200),
	), WithStrict())
	p1ExpectDiags(t, doc)
	p2Almost(t, doc.dc.mx, 2, "negative viewport range mx")
	p2Almost(t, doc.dc.my, -1, "negative viewport range my")
}

// ---------------------------------------------------------------------------
// P2SaveRestoreDC
// ---------------------------------------------------------------------------

func p2SuiteSaveRestoreDC(t *testing.T) {
	t.Run("RestoresFullDC", p2SaveRestoreFull)
	t.Run("NestedAbsolute", p2SaveRestoreNestedAbsolute)
	t.Run("NestedRelative", p2SaveRestoreNestedRelative)
	t.Run("InvalidIndex", p2SaveRestoreInvalidIndex)
	t.Run("StackLimit", p2SaveRestoreStackLimit)
}

func p2SaveRestoreFull(t *testing.T) {
	savedFont := p2CreateFontRec(12, "Saved")
	savedPen := p2CreatePenRec(PS_DASH, 3, 2, ColorRef{Red: 255})
	savedBrush := p2CreateBrushRec(0, ColorRef{Green: 255}, 0)
	red := ColorRef{Red: 255}
	blue := ColorRef{Blue: 255}
	green := ColorRef{Green: 255}

	recs := [][]byte{
		savedFont,
		savedPen,
		savedBrush,
		p2SetMapModeRec(MM_ANISOTROPIC),
		p2SetROP2Rec(4),
		p2SetStretchModeRec(HALFTONE),
		p2SetCharExtraRec(5),
		p2SetTextColorRec(ColorRef{Red: 1, Green: 2, Blue: 3}),
		p2SetBkModeRec(TRANSPARENT),
		p2SetPolyFillModeRec(uint16(WINDING)),
		p2SetTextAlignRec(0x000E, 0),
		p2SetWindowOrgRec(1, 2),
		p2SetWindowExtRec(100, 200),
		p2SetViewportOrgRec(3, 4),
		p2SetViewportExtRec(50, 400),
		p2ScaleWindowExtRec(2, 4, 4, 1),
		p2OffsetWindowOrgRec(5, 6),
		p2OffsetViewportOrgRec(7, 8),
		p2SaveDCRec(),
		// 以下全部改动 DC 与对象选中状态，RESTOREDC(1) 后应全部回滚到快照。
		p2SetMapModeRec(MM_TEXT),
		p2SetROP2Rec(16),
		p2SetStretchModeRec(BLACKONWHITE),
		p2SetCharExtraRec(0),
		p2SetTextColorRec(ColorRef{Red: 255, Green: 255, Blue: 255}),
		p2SetBkModeRec(OPAQUE),
		p2SetPolyFillModeRec(uint16(ALTERNATE)),
		p2SetTextAlignRec(0x0002, 0),
		p2CreateFontRec(33, "Mutated"),
		p2CreatePenRec(PS_SOLID, 50, 0, blue),
		p2CreateBrushRec(2, blue, 3),
		p2CreatePaletteRec(0, 1, []byte{9, 8, 7, 0}),
		p2SelectPaletteRec(6),
		p2SetWindowOrgRec(0, 0),
		p2SetWindowExtRec(1, 1),
		p2SetViewportOrgRec(0, 0),
		p2SetViewportExtRec(1, 1),
		p2OffsetWindowOrgRec(100, 100),
		p2OffsetViewportOrgRec(100, 100),
		p2ScaleWindowExtRec(1, 3, 1, 3),
	}
	spec := p1Spec(recs...)
	spec.numObjects = 8

	// 先确认改动确实生效（不含 RESTOREDC 的前缀文档）。
	mut := p2MustParse(t, spec, WithStrict())
	p1ExpectDiags(t, mut)
	mdc := mut.dc
	if mdc.mapMode != MM_TEXT || mdc.rop2 != 16 || mdc.stretchMode != BLACKONWHITE || mdc.charExtra != 0 {
		t.Errorf("mutated state not applied: mapMode=%d rop2=%d stretchMode=%d charExtra=%d", mdc.mapMode, mdc.rop2, mdc.stretchMode, mdc.charExtra)
	}
	if mdc.textColor != "#FFFFFF" || mdc.fillMode != OPAQUE || mdc.polyfillmode != ALTERNATE {
		t.Errorf("mutated state not applied: textColor=%q fillMode=%d polyfillmode=%d", mdc.textColor, mdc.fillMode, mdc.polyfillmode)
	}
	if mdc.textAlign != "right" || mdc.verticalAlign != "top" || mdc.textAlignMode != 0x0002 {
		t.Errorf("mutated align = (%q, %q, %#x), want (right, top, 0x0002)", mdc.textAlign, mdc.verticalAlign, mdc.textAlignMode)
	}
	if mdc.selectedFont != 3 || mdc.selectedPen != 4 || mdc.selectedBrush != 5 || mdc.selectedPalette != 6 {
		t.Errorf("mutated selected = (%d,%d,%d,%d), want (3,4,5,6)", mdc.selectedFont, mdc.selectedPen, mdc.selectedBrush, mdc.selectedPalette)
	}
	if mdc.palette == nil || mdc.palette.Start != 0 || len(mdc.palette.aPaletteEntries) != 1 || mdc.palette.aPaletteEntries[0] != (PaletteEntry{Red: 9, Green: 8, Blue: 7}) {
		t.Errorf("mutated palette = %+v, want slot 6 palette", mdc.palette)
	}
	if mdc.font.Height != 33 || mdc.pen.Width != (PointS{X: 50}) || mdc.brush != (LogBrush{BrushStyle: 2, ColorRef: blue, BrushHatch: 3}) {
		t.Errorf("mutated current objects not applied: font.h=%d pen.width=%+v brush=%+v", mdc.font.Height, mdc.pen.Width, mdc.brush)
	}
	if mdc.wx != 0 || mdc.wy != 0 || mdc.ww != 1 || mdc.wh != 1 || mdc.wox != 106 || mdc.woy != 105 {
		t.Errorf("mutated window = (wx %d, wy %d, ww %d, wh %d, wox %d, woy %d)", mdc.wx, mdc.wy, mdc.ww, mdc.wh, mdc.wox, mdc.woy)
	}
	if mdc.vx != 100 || mdc.vy != 100 || mdc.vw != 1 || mdc.vh != 1 {
		t.Errorf("mutated viewport = (vx %d, vy %d, vw %d, vh %d), want (100,100,1,1)", mdc.vx, mdc.vy, mdc.vw, mdc.vh)
	}
	p2Almost(t, mdc.wsx, 0.75, "mutated wsx")
	p2Almost(t, mdc.wsy, 6, "mutated wsy")
	p2Almost(t, mdc.mx, 1, "mutated mx")
	p2Almost(t, mdc.my, 1, "mutated my")
	if mut.dcStackIndex != 1 || len(mut.dcStack) != 1 {
		t.Errorf("mutated stack = (index %d, len %d), want depth 1", mut.dcStackIndex, len(mut.dcStack))
	}

	// 追加 RESTOREDC(1) 与 DELETEOBJECT 3：恢复后槽 3 不再被选中，可被删除。
	full := p1Spec(append(append([][]byte{}, recs...), p2RestoreDCRec(1), p2DeleteObjectRec(3))...)
	full.numObjects = 8
	doc := p2MustParse(t, full, WithStrict())
	p1ExpectDiags(t, doc)
	dc := doc.dc
	if dc.mapMode != MM_ANISOTROPIC || dc.rop2 != 4 || dc.stretchMode != HALFTONE || dc.charExtra != 5 {
		t.Errorf("restored state = mapMode %d rop2 %d stretchMode %d charExtra %d, want 8/4/4/5", dc.mapMode, dc.rop2, dc.stretchMode, dc.charExtra)
	}
	if dc.textColor != "#010203" {
		t.Errorf("restored textColor = %q, want #010203", dc.textColor)
	}
	if dc.fillMode != TRANSPARENT || dc.polyfillmode != WINDING {
		t.Errorf("restored fillMode=%d polyfillmode=%d, want TRANSPARENT/WINDING", dc.fillMode, dc.polyfillmode)
	}
	if dc.textAlign != "center" || dc.verticalAlign != "bottom" || dc.textAlignMode != 0x000E {
		t.Errorf("restored align = (%q, %q, %#x), want (center, bottom, 0x000E)", dc.textAlign, dc.verticalAlign, dc.textAlignMode)
	}
	if dc.wx != 2 || dc.wy != 1 || dc.ww != 200 || dc.wh != 100 || dc.wox != 6 || dc.woy != 5 {
		t.Errorf("restored window = (wx %d, wy %d, ww %d, wh %d, wox %d, woy %d), want (2,1,200,100,6,5)", dc.wx, dc.wy, dc.ww, dc.wh, dc.wox, dc.woy)
	}
	if dc.vx != 12 || dc.vy != 10 || dc.vw != 400 || dc.vh != 50 {
		t.Errorf("restored viewport = (vx %d, vy %d, vw %d, vh %d), want (12,10,400,50)", dc.vx, dc.vy, dc.vw, dc.vh)
	}
	p2Almost(t, dc.wsx, 0.25, "restored wsx")
	p2Almost(t, dc.wsy, 2, "restored wsy")
	p2Almost(t, dc.mx, 2, "restored mx")
	p2Almost(t, dc.my, 0.5, "restored my")
	if dc.selectedFont != 0 || dc.selectedPen != 1 || dc.selectedBrush != 2 || dc.selectedPalette != -1 {
		t.Errorf("restored selected = (%d,%d,%d,%d), want (0,1,2,-1)", dc.selectedFont, dc.selectedPen, dc.selectedBrush, dc.selectedPalette)
	}
	if dc.palette != nil {
		t.Errorf("restored palette = %+v, want nil", dc.palette)
	}
	wantPen := Pen{PenStyle: PS_DASH, Width: PointS{X: 3, Y: 2}, ColorRef: red}
	wantBrush := LogBrush{BrushStyle: 0, ColorRef: green}
	if dc.font.Height != 12 || dc.font.Facename[0] != 'S' || dc.pen != wantPen || dc.brush != wantBrush {
		t.Errorf("restored current objects = font.h %d pen %+v brush %+v, want saved font/pen/brush", dc.font.Height, dc.pen, dc.brush)
	}
	if doc.dcStackIndex != 0 || len(doc.dcStack) != 0 {
		t.Errorf("restored stack = (index %d, len %d), want empty", doc.dcStackIndex, len(doc.dcStack))
	}
	// 对象表不随 RESTOREDC 回滚：恢复后仍保留 0、1、2、4、5、6 号槽；3 号槽（mutation 中创建的字体）
	// 在恢复后不再被选中，因此随后的 DELETEOBJECT 3 成功将其释放。
	if len(doc.objects) != 8 {
		t.Fatalf("len(objects) = %d, want 8", len(doc.objects))
	}
	f0, ok0 := doc.objects[0].(META_CREATEFONTINDIRECT_Record)
	_, ok1 := doc.objects[1].(META_CREATEPENINDIRECT_Record)
	_, ok2 := doc.objects[2].(META_CREATEBRUSHINDIRECT_Record)
	_, ok4 := doc.objects[4].(META_CREATEPENINDIRECT_Record)
	_, ok5 := doc.objects[5].(META_CREATEBRUSHINDIRECT_Record)
	_, ok6 := doc.objects[6].(META_CREATEPALETTE_Record)
	if !ok0 || !ok1 || !ok2 || !ok4 || !ok5 || !ok6 || doc.objects[7] != nil {
		t.Errorf("object table after restore unexpected: slots = %v", p2ObjectKinds(doc))
	}
	if f0.Font.Height != 12 {
		t.Errorf("object table contents changed: slot0.h=%d, want 12", f0.Font.Height)
	}
	if doc.objects[3] != nil {
		t.Errorf("deleted slot 3 is still occupied: %T", doc.objects[3])
	}
	if !doc.p2ObjectSelected(0) || !doc.p2ObjectSelected(1) || !doc.p2ObjectSelected(2) || doc.p2ObjectSelected(4) || doc.p2ObjectSelected(5) || doc.p2ObjectSelected(6) {
		t.Errorf("selection tracking after restore unexpected: font=%d pen=%d brush=%d palette=%d", dc.selectedFont, dc.selectedPen, dc.selectedBrush, dc.selectedPalette)
	}
}

func p2ObjectKinds(doc *WMF) []string {
	out := make([]string, len(doc.objects))
	for i, obj := range doc.objects {
		switch obj.(type) {
		case nil:
			out[i] = "nil"
		case META_CREATEFONTINDIRECT_Record:
			out[i] = "font"
		case META_CREATEPENINDIRECT_Record:
			out[i] = "pen"
		case META_CREATEBRUSHINDIRECT_Record:
			out[i] = "brush"
		case META_CREATEPALETTE_Record:
			out[i] = "palette"
		default:
			out[i] = fmt.Sprintf("%T", obj)
		}
	}
	return out
}

func p2SaveRestoreBase() [][]byte {
	return [][]byte{
		p2SaveDCRec(),                   // S0: mapMode=MM_TEXT, charExtra=0
		p2SetMapModeRec(MM_ANISOTROPIC), // 8
		p2SetCharExtraRec(1),
		p2SaveDCRec(),                // S1: mapMode=8, charExtra=1
		p2SetMapModeRec(MM_HIMETRIC), // 3
		p2SetCharExtraRec(2),
		p2SaveDCRec(),                 // S2: mapMode=3, charExtra=2
		p2SetMapModeRec(MM_LOENGLISH), // 4
		p2SetCharExtraRec(3),
	}
}

func p2SaveRestoreNestedAbsolute(t *testing.T) {
	for _, tc := range []struct {
		name        string
		saved       int16
		wantMap     uint16
		wantChar    uint16
		wantIndex   int
		wantStack   int
		wantBelow   []uint16 // 剩余快照的 mapMode（自底向上）
		wantBelowCE []uint16 // 剩余快照的 charExtra
	}{
		{"absolute 1", 1, MM_TEXT, 0, 0, 0, nil, nil},
		{"absolute 2", 2, MM_ANISOTROPIC, 1, 1, 1, []uint16{MM_TEXT}, []uint16{0}},
		{"absolute 3", 3, MM_HIMETRIC, 2, 2, 2, []uint16{MM_TEXT, MM_ANISOTROPIC}, []uint16{0, 1}},
	} {
		recs := append(p2SaveRestoreBase(), p2RestoreDCRec(tc.saved))
		doc := p2MustParse(t, p1Spec(recs...), WithStrict())
		p1ExpectDiags(t, doc)
		if doc.dc.mapMode != tc.wantMap || doc.dc.charExtra != tc.wantChar {
			t.Errorf("%s: state = (mapMode %d, charExtra %d), want (%d, %d)", tc.name, doc.dc.mapMode, doc.dc.charExtra, tc.wantMap, tc.wantChar)
		}
		if doc.dcStackIndex != tc.wantIndex || len(doc.dcStack) != tc.wantStack {
			t.Errorf("%s: stack = (index %d, len %d), want (%d, %d)", tc.name, doc.dcStackIndex, len(doc.dcStack), tc.wantIndex, tc.wantStack)
		}
		if len(doc.dcStack) != len(tc.wantBelow) {
			t.Fatalf("%s: dcStack len = %d, want %d", tc.name, len(doc.dcStack), len(tc.wantBelow))
		}
		for i := range tc.wantBelow {
			if doc.dcStack[i].mapMode != tc.wantBelow[i] || doc.dcStack[i].charExtra != tc.wantBelowCE[i] {
				t.Errorf("%s: dcStack[%d] = (mapMode %d, charExtra %d), want (%d, %d)", tc.name, i, doc.dcStack[i].mapMode, doc.dcStack[i].charExtra, tc.wantBelow[i], tc.wantBelowCE[i])
			}
		}
	}
}

func p2SaveRestoreNestedRelative(t *testing.T) {
	for _, tc := range []struct {
		name      string
		saved     int16
		wantMap   uint16
		wantChar  uint16
		wantIndex int
		wantStack int
	}{
		{"relative -1", -1, MM_HIMETRIC, 2, 2, 2},
		{"relative -2", -2, MM_ANISOTROPIC, 1, 1, 1},
		{"relative -3", -3, MM_TEXT, 0, 0, 0},
	} {
		recs := append(p2SaveRestoreBase(), p2RestoreDCRec(tc.saved))
		doc := p2MustParse(t, p1Spec(recs...), WithStrict())
		p1ExpectDiags(t, doc)
		if doc.dc.mapMode != tc.wantMap || doc.dc.charExtra != tc.wantChar {
			t.Errorf("%s: state = (mapMode %d, charExtra %d), want (%d, %d)", tc.name, doc.dc.mapMode, doc.dc.charExtra, tc.wantMap, tc.wantChar)
		}
		if doc.dcStackIndex != tc.wantIndex || len(doc.dcStack) != tc.wantStack {
			t.Errorf("%s: stack = (index %d, len %d), want (%d, %d)", tc.name, doc.dcStackIndex, len(doc.dcStack), tc.wantIndex, tc.wantStack)
		}
	}

	// 连续两次相对恢复：第二次相对于新的栈深度计算。
	recs := append(p2SaveRestoreBase(), p2RestoreDCRec(-1), p2RestoreDCRec(-1))
	doc := p2MustParse(t, p1Spec(recs...), WithStrict())
	p1ExpectDiags(t, doc)
	if doc.dc.mapMode != MM_ANISOTROPIC || doc.dc.charExtra != 1 {
		t.Errorf("chained relative restore: state = (mapMode %d, charExtra %d), want (%d, 1)", doc.dc.mapMode, doc.dc.charExtra, MM_ANISOTROPIC)
	}
	if doc.dcStackIndex != 1 || len(doc.dcStack) != 1 {
		t.Errorf("chained relative restore: stack = (index %d, len %d), want (1, 1)", doc.dcStackIndex, len(doc.dcStack))
	}
	if len(doc.dcStack) == 1 && (doc.dcStack[0].mapMode != MM_TEXT || doc.dcStack[0].charExtra != 0) {
		t.Errorf("chained relative restore: remaining dcStack[0] = (mapMode %d, charExtra %d), want (1, 0)", doc.dcStack[0].mapMode, doc.dcStack[0].charExtra)
	}
}

func p2SaveRestoreInvalidIndex(t *testing.T) {
	// depth=3 的文档：S0/S1/S2 依次保存 mapMode 1/8/3，最后当前 mapMode=4(MM_LOENGLISH)。
	prefix3 := [][]byte{
		p2SaveDCRec(),
		p2SetMapModeRec(MM_ANISOTROPIC),
		p2SaveDCRec(),
		p2SetMapModeRec(MM_HIMETRIC),
		p2SaveDCRec(),
		p2SetMapModeRec(MM_LOENGLISH),
	}
	checkDepth3 := func(t *testing.T, doc *WMF, label string) {
		t.Helper()
		if doc.dc.mapMode != MM_LOENGLISH {
			t.Errorf("%s: mapMode = %d, want %d (unchanged)", label, doc.dc.mapMode, MM_LOENGLISH)
		}
		if doc.dcStackIndex != 3 || len(doc.dcStack) != 3 {
			t.Errorf("%s: stack = (index %d, len %d), want (3, 3)", label, doc.dcStackIndex, len(doc.dcStack))
		}
		want := []uint16{MM_TEXT, MM_ANISOTROPIC, MM_HIMETRIC}
		if len(doc.dcStack) == len(want) {
			for i, w := range want {
				if doc.dcStack[i].mapMode != w {
					t.Errorf("%s: dcStack[%d].mapMode = %d, want %d", label, i, doc.dcStack[i].mapMode, w)
				}
			}
		}
	}

	s := p1Spec(p2SaveDCRec(), p2SetMapModeRec(MM_HIMETRIC), p2RestoreDCRec(0))
	doc := p2SoftAt(t, s, nil, 2, "META_RESTOREDC invalid saved DC index 0 (depth 1)")
	if doc.dc.mapMode != MM_HIMETRIC || doc.dcStackIndex != 1 || len(doc.dcStack) != 1 {
		t.Errorf("restore 0: state=(mapMode %d, index %d, len %d), want (3, 1, 1)", doc.dc.mapMode, doc.dcStackIndex, len(doc.dcStack))
	}
	if len(doc.dcStack) == 1 && doc.dcStack[0].mapMode != MM_TEXT {
		t.Errorf("restore 0: snapshot mapMode = %d, want %d", doc.dcStack[0].mapMode, MM_TEXT)
	}

	for _, tc := range []struct {
		name  string
		saved int16
		msg   string
	}{
		{"absolute too large", 5, "META_RESTOREDC invalid saved DC index 5 (depth 3)"},
		{"absolute depth+1", 4, "META_RESTOREDC invalid saved DC index 4 (depth 3)"},
		{"negative too far", -4, "META_RESTOREDC invalid saved DC index -4 (depth 3)"},
		{"negative boundary", -5, "META_RESTOREDC invalid saved DC index -5 (depth 3)"},
	} {
		recs := append(append([][]byte{}, prefix3...), p2RestoreDCRec(tc.saved))
		s := p1Spec(recs...)
		doc := p2SoftAt(t, s, nil, len(recs)-1, tc.msg)
		checkDepth3(t, doc, tc.name)
	}

	// depth=2 时索引 3 非法。
	s = p1Spec(
		p2SaveDCRec(),
		p2SetMapModeRec(MM_HIMETRIC),
		p2SaveDCRec(),
		p2SetMapModeRec(MM_LOMETRIC),
		p2RestoreDCRec(3),
	)
	doc = p2SoftAt(t, s, nil, 4, "META_RESTOREDC invalid saved DC index 3 (depth 2)")
	if doc.dc.mapMode != MM_LOMETRIC || doc.dcStackIndex != 2 || len(doc.dcStack) != 2 {
		t.Errorf("depth 2 restore 3: state=(mapMode %d, index %d, len %d), want (2, 2, 2)", doc.dc.mapMode, doc.dcStackIndex, len(doc.dcStack))
	}
	if len(doc.dcStack) == 2 && (doc.dcStack[0].mapMode != MM_TEXT || doc.dcStack[1].mapMode != MM_HIMETRIC) {
		t.Errorf("depth 2 restore 3: snapshots = (%d, %d), want (1, 3)", doc.dcStack[0].mapMode, doc.dcStack[1].mapMode)
	}

	// depth=1 时相对 -2 落到 level 0，非法。
	s = p1Spec(
		p2SaveDCRec(),
		p2SetMapModeRec(MM_ANISOTROPIC),
		p2RestoreDCRec(-2),
	)
	doc = p2SoftAt(t, s, nil, 2, "META_RESTOREDC invalid saved DC index -2 (depth 1)")
	if doc.dc.mapMode != MM_ANISOTROPIC || doc.dcStackIndex != 1 || len(doc.dcStack) != 1 {
		t.Errorf("depth 1 restore -2: state=(mapMode %d, index %d, len %d), want (8, 1, 1)", doc.dc.mapMode, doc.dcStackIndex, len(doc.dcStack))
	}
}

func p2SaveRestoreStackLimit(t *testing.T) {
	// 自定义上限 3：第 4 次 SAVEDC 只产生诊断，不压栈；随后的 RESTOREDC(-1) 仍恢复到第 3 层快照。
	s := p1Spec(
		p2SaveDCRec(),
		p2SetMapModeRec(MM_LOMETRIC),
		p2SaveDCRec(),
		p2SetMapModeRec(MM_HIMETRIC),
		p2SaveDCRec(),
		p2SetMapModeRec(MM_LOENGLISH),
		p2SaveDCRec(),
		p2RestoreDCRec(-1),
	)
	opts := []Option{WithLimits(Limits{MaxDCStack: 3})}
	doc := p2SoftAt(t, s, opts, 6, "META_SAVEDC DC stack depth 3 exceeds limit 3")
	if doc.dc.mapMode != MM_HIMETRIC {
		t.Errorf("limit 3: restored mapMode = %d, want %d (third snapshot)", doc.dc.mapMode, MM_HIMETRIC)
	}
	if doc.dcStackIndex != 2 || len(doc.dcStack) != 2 {
		t.Errorf("limit 3: stack = (index %d, len %d), want (2, 2)", doc.dcStackIndex, len(doc.dcStack))
	}
	if len(doc.dcStack) == 2 && (doc.dcStack[0].mapMode != MM_TEXT || doc.dcStack[1].mapMode != MM_LOMETRIC) {
		t.Errorf("limit 3: remaining snapshots = (%d, %d), want (%d, %d)", doc.dcStack[0].mapMode, doc.dcStack[1].mapMode, MM_TEXT, MM_LOMETRIC)
	}

	// 上限 1：第二次 SAVEDC 失败，栈保持 1 层，随后可正常恢复。
	s = p1Spec(
		p2SaveDCRec(),
		p2SetMapModeRec(MM_LOMETRIC),
		p2SaveDCRec(),
		p2RestoreDCRec(-1),
	)
	doc = p2SoftAt(t, s, []Option{WithLimits(Limits{MaxDCStack: 1})}, 2, "META_SAVEDC DC stack depth 1 exceeds limit 1")
	if doc.dc.mapMode != MM_TEXT || doc.dcStackIndex != 0 || len(doc.dcStack) != 0 {
		t.Errorf("limit 1: state=(mapMode %d, index %d, len %d), want (%d, 0, 0)", doc.dc.mapMode, doc.dcStackIndex, len(doc.dcStack), MM_TEXT)
	}

	// 默认上限 1024：第 1025 次 SAVEDC 报错。
	recs := make([][]byte, 0, 1025)
	for i := 0; i < 1025; i++ {
		recs = append(recs, p2SaveDCRec())
	}
	s = p1Spec(recs...)
	doc = p2SoftAt(t, s, nil, 1024, "META_SAVEDC DC stack depth 1024 exceeds limit 1024")
	if doc.dcStackIndex != 1024 || len(doc.dcStack) != 1024 {
		t.Errorf("default limit: stack = (index %d, len %d), want (1024, 1024)", doc.dcStackIndex, len(doc.dcStack))
	}
}

// ---------------------------------------------------------------------------
// P2ObjectTable
// ---------------------------------------------------------------------------

func p2SuiteObjectTable(t *testing.T) {
	t.Run("CreateAndSelect", p2ObjectCreateSelect)
	t.Run("PenWidthAndStyle", p2ObjectPenStyle)
	t.Run("SelectErrors", p2ObjectSelectErrors)
	t.Run("Delete", p2ObjectDelete)
	t.Run("SlotReuse", p2ObjectSlotReuse)
	t.Run("TableFull", p2ObjectTableFull)
	t.Run("Palette", p2ObjectPalette)
}

func p2ObjectCreateSelect(t *testing.T) {
	red := ColorRef{Red: 255}
	green := ColorRef{Green: 255}
	blue := ColorRef{Blue: 255}
	recs := [][]byte{
		p2CreateFontRec(12, "Arial"),
		p2CreatePenRec(PS_DASH, 3, 2, red),
		p2CreateBrushRec(0, green, 0),
		p2CreateFontRec(24, "Times"),
		p2CreatePenRec(0x1101, 2, 0, blue),
		p2CreateBrushRec(2, blue, 3),
		p2SelectObjectRec(0),
		p2SelectObjectRec(1),
		p2SelectObjectRec(2),
		p2SelectObjectRec(4),
	}
	doc := p2MustParse(t, p1Spec(recs...), WithStrict())
	p1ExpectDiags(t, doc)
	if len(doc.objects) != 16 {
		t.Fatalf("len(objects) = %d, want 16", len(doc.objects))
	}
	f0, ok := doc.objects[0].(META_CREATEFONTINDIRECT_Record)
	if !ok || f0.Font.Height != 12 || string(bytes.TrimRight(f0.Font.Facename[:], "\x00")) != "Arial" {
		t.Errorf("objects[0] = %T %+v, want font Arial 12", doc.objects[0], f0.Font)
	}
	p1want := Pen{PenStyle: PS_DASH, Width: PointS{X: 3, Y: 2}, ColorRef: red}
	pen1, ok := doc.objects[1].(META_CREATEPENINDIRECT_Record)
	if !ok || pen1.Pen != p1want {
		t.Errorf("objects[1] = %T %+v, want pen %+v", doc.objects[1], pen1.Pen, p1want)
	}
	bwant := LogBrush{BrushStyle: 0, ColorRef: green}
	brush2, ok := doc.objects[2].(META_CREATEBRUSHINDIRECT_Record)
	if !ok || brush2.LogBrush != bwant {
		t.Errorf("objects[2] = %T %+v, want brush %+v", doc.objects[2], brush2.LogBrush, bwant)
	}
	f3, ok := doc.objects[3].(META_CREATEFONTINDIRECT_Record)
	if !ok || f3.Font.Height != 24 || string(bytes.TrimRight(f3.Font.Facename[:], "\x00")) != "Times" {
		t.Errorf("objects[3] = %T %+v, want font Times 24", doc.objects[3], f3.Font)
	}
	pen4want := Pen{PenStyle: 0x1101, Width: PointS{X: 2, Y: 0}, ColorRef: blue}
	pen4, ok := doc.objects[4].(META_CREATEPENINDIRECT_Record)
	if !ok || pen4.Pen != pen4want {
		t.Errorf("objects[4] = %T %+v, want pen %+v", doc.objects[4], pen4.Pen, pen4want)
	}
	brush5want := LogBrush{BrushStyle: 2, ColorRef: blue, BrushHatch: 3}
	brush5, ok := doc.objects[5].(META_CREATEBRUSHINDIRECT_Record)
	if !ok || brush5.LogBrush != brush5want {
		t.Errorf("objects[5] = %T %+v, want brush %+v", doc.objects[5], brush5.LogBrush, brush5want)
	}
	for i := 6; i < 16; i++ {
		if doc.objects[i] != nil {
			t.Errorf("objects[%d] = %T, want nil", i, doc.objects[i])
		}
	}

	dc := doc.dc
	if dc.selectedFont != 0 || dc.selectedPen != 4 || dc.selectedBrush != 2 || dc.selectedPalette != -1 {
		t.Errorf("selected = (font %d, pen %d, brush %d, palette %d), want (0, 4, 2, -1)", dc.selectedFont, dc.selectedPen, dc.selectedBrush, dc.selectedPalette)
	}
	if dc.font != f0.Font {
		t.Errorf("dc.font.Height = %d, want selected slot 0 height 12", dc.font.Height)
	}
	if dc.pen != pen4want {
		t.Errorf("dc.pen = %+v, want slot 4 pen %+v", dc.pen, pen4want)
	}
	if dc.brush != bwant {
		t.Errorf("dc.brush = %+v, want slot 2 brush %+v", dc.brush, bwant)
	}
	if !doc.p2ObjectSelected(0) || !doc.p2ObjectSelected(2) || !doc.p2ObjectSelected(4) {
		t.Error("p2ObjectSelected: currently selected slots 0/2/4 must report true")
	}
	for _, idx := range []int{-1, 1, 3, 5, 6, 15, 16, 100} {
		if doc.p2ObjectSelected(idx) {
			t.Errorf("p2ObjectSelected(%d) = true, want false", idx)
		}
	}
}

func p2ObjectPenStyle(t *testing.T) {
	color := ColorRef{Red: 10, Green: 20, Blue: 30}
	for _, tc := range []struct {
		style  uint16
		wx, wy int16
		wantX  int16
		wantY  int16
	}{
		{0, 0, 0, 0, 0},
		{PS_DASH, -5, -2, -5, -2},
		{PS_DASH, 1, 7, 1, 7},
		{2, 3, 0, 3, 0},
		{5, -1, -32768, -1, -32768},
		{0x1101, 2, 32767, 2, 32767},
		{0xFFFF, -32768, -1, -32768, -1},
		{0xFFFF, 32767, -5, 32767, -5},
	} {
		doc := p2MustParse(t, p1Spec(p2CreatePenRec(tc.style, tc.wx, tc.wy, color)), WithStrict())
		p1ExpectDiags(t, doc)
		want := Pen{PenStyle: tc.style, Width: PointS{X: tc.wantX, Y: tc.wantY}, ColorRef: color}
		rec, ok := doc.objects[0].(META_CREATEPENINDIRECT_Record)
		if !ok {
			t.Fatalf("style %#x: objects[0] = %T, want pen record", tc.style, doc.objects[0])
		}
		if rec.Pen != want {
			t.Errorf("style %#x width (%d,%d): stored pen = %+v, want %+v", tc.style, tc.wx, tc.wy, rec.Pen, want)
		}
		if doc.dc.pen != want {
			t.Errorf("style %#x width (%d,%d): dc.pen = %+v, want %+v", tc.style, tc.wx, tc.wy, doc.dc.pen, want)
		}
		if doc.dc.selectedPen != 0 || !doc.p2ObjectSelected(0) {
			t.Errorf("style %#x: selectedPen = %d, want 0", tc.style, doc.dc.selectedPen)
		}
	}

	// 重新选择笔对象后 DC 中的画笔与槽位一致（P3：Width.X 保留原始值，<=0 由后端按发丝线绘制）。
	red := ColorRef{Red: 255}
	green := ColorRef{Green: 255}
	penA := p2CreatePenRec(0xFFFF, 5, 0, red)
	penB := p2CreatePenRec(PS_DASH, 3, -4, green)
	doc := p2MustParse(t, p1Spec(penA, penB, p2SelectObjectRec(0)), WithStrict())
	p1ExpectDiags(t, doc)
	wantA := Pen{PenStyle: 0xFFFF, Width: PointS{X: 5, Y: 0}, ColorRef: red}
	if doc.dc.pen != wantA || doc.dc.selectedPen != 0 {
		t.Errorf("select pen A: dc.pen = %+v selectedPen = %d, want %+v / 0", doc.dc.pen, doc.dc.selectedPen, wantA)
	}
	recA := doc.objects[0].(META_CREATEPENINDIRECT_Record).Pen
	recB := doc.objects[1].(META_CREATEPENINDIRECT_Record).Pen
	if recA != wantA {
		t.Errorf("slot A pen = %+v, want %+v", recA, wantA)
	}
	wantB := Pen{PenStyle: PS_DASH, Width: PointS{X: 3, Y: -4}, ColorRef: green}
	if recB != wantB {
		t.Errorf("slot B pen = %+v, want %+v", recB, wantB)
	}
	if !doc.p2ObjectSelected(0) || doc.p2ObjectSelected(1) {
		t.Errorf("p2ObjectSelected after selecting slot 0: (0)=%v (1)=%v, want true/false", doc.p2ObjectSelected(0), doc.p2ObjectSelected(1))
	}

	doc = p2MustParse(t, p1Spec(penA, penB, p2SelectObjectRec(0), p2SelectObjectRec(1)), WithStrict())
	p1ExpectDiags(t, doc)
	if doc.dc.pen != wantB || doc.dc.selectedPen != 1 {
		t.Errorf("select pen B: dc.pen = %+v selectedPen = %d, want %+v / 1", doc.dc.pen, doc.dc.selectedPen, wantB)
	}
}

func p2ObjectBasePrefix() [][]byte {
	return [][]byte{
		p2CreateFontRec(12, "Base"),
		p2CreatePenRec(PS_SOLID, 4, 5, ColorRef{Red: 255}),
		p2CreateBrushRec(0, ColorRef{Green: 255}, 0),
		p1CreatePaletteRecord(0, 1, []byte{1, 2, 3, 0}),
	}
}

// p2CheckObjectBase 断言基础文档（字体 0、画笔 1、画刷 2、调色板 3、空槽 4）的选中状态与当前对象未被破坏。
func p2CheckObjectBase(t *testing.T, doc *WMF, label string) {
	t.Helper()
	dc := doc.dc
	if dc.selectedFont != 0 || dc.selectedPen != 1 || dc.selectedBrush != 2 || dc.selectedPalette != -1 {
		t.Errorf("%s: selected = (font %d, pen %d, brush %d, palette %d), want (0, 1, 2, -1)", label, dc.selectedFont, dc.selectedPen, dc.selectedBrush, dc.selectedPalette)
	}
	if dc.palette != nil {
		t.Errorf("%s: dc.palette = %+v, want nil", label, dc.palette)
	}
	wantFont := wmfFont{Height: 12}
	copy(wantFont.Facename[:], "Base")
	wantPen := Pen{PenStyle: PS_SOLID, Width: PointS{X: 4, Y: 5}, ColorRef: ColorRef{Red: 255}}
	wantBrush := LogBrush{BrushStyle: 0, ColorRef: ColorRef{Green: 255}}
	if dc.font != wantFont {
		t.Errorf("%s: dc.font = %+v, want %+v", label, dc.font, wantFont)
	}
	if dc.pen != wantPen || dc.brush != wantBrush {
		t.Errorf("%s: dc.pen = %+v dc.brush = %+v, want %+v / %+v", label, dc.pen, dc.brush, wantPen, wantBrush)
	}
	if len(doc.objects) != 5 {
		t.Fatalf("%s: len(objects) = %d, want 5", label, len(doc.objects))
	}
	f0, okF := doc.objects[0].(META_CREATEFONTINDIRECT_Record)
	p1r, okP := doc.objects[1].(META_CREATEPENINDIRECT_Record)
	b2, okB := doc.objects[2].(META_CREATEBRUSHINDIRECT_Record)
	pal3, okPal := doc.objects[3].(META_CREATEPALETTE_Record)
	if !okF || !okP || !okB || !okPal || doc.objects[4] != nil {
		t.Errorf("%s: slots = %v, want [font pen brush palette nil]", label, p2ObjectKinds(doc))
	} else {
		if f0.Font != wantFont || p1r.Pen != wantPen || b2.LogBrush != wantBrush {
			t.Errorf("%s: stored objects changed: font=%+v pen=%+v brush=%+v", label, f0.Font, p1r.Pen, b2.LogBrush)
		}
		if pal3.Palette.Start != 0 || pal3.Palette.NumberOfEntries != 1 || len(pal3.Palette.aPaletteEntries) != 1 || pal3.Palette.aPaletteEntries[0] != (PaletteEntry{Red: 1, Green: 2, Blue: 3}) {
			t.Errorf("%s: stored palette changed: %+v", label, pal3.Palette)
		}
	}
	if !doc.p2ObjectSelected(0) || !doc.p2ObjectSelected(1) || !doc.p2ObjectSelected(2) || doc.p2ObjectSelected(3) || doc.p2ObjectSelected(4) {
		t.Errorf("%s: p2ObjectSelected(0..4) = %v %v %v %v %v, want true true true false false", label,
			doc.p2ObjectSelected(0), doc.p2ObjectSelected(1), doc.p2ObjectSelected(2), doc.p2ObjectSelected(3), doc.p2ObjectSelected(4))
	}
}

func p2ObjectWith(t *testing.T, numObjects uint16, extra ...[]byte) p1DocSpec {
	t.Helper()
	s := p1Spec(append(p2ObjectBasePrefix(), extra...)...)
	s.numObjects = numObjects
	return s
}

func p2ObjectSelectErrors(t *testing.T) {
	for i, extra := range [][]byte{
		p2SelectObjectRec(5),
		p2SelectObjectRec(0xFFFF),
		p2SelectObjectRec(3),
		p2SelectObjectRec(4),
	} {
		s := p2ObjectWith(t, 5, extra)
		msg := []string{
			"META_SELECTOBJECT index 5 out of range (5 objects)",
			"META_SELECTOBJECT index 65535 out of range (5 objects)",
			"META_SELECTOBJECT index 3 is not a selectable object",
			"META_SELECTOBJECT index 4 is not a selectable object",
		}[i]
		doc := p2SoftAt(t, s, nil, 4, msg)
		p2CheckObjectBase(t, doc, msg)
	}
}

func p2ObjectDelete(t *testing.T) {
	// 取消选中后即可删除。
	doc := p2MustParse(t, p1Spec(
		p2CreateFontRec(12, "A"),
		p2CreateFontRec(24, "B"),
		p2SelectObjectRec(0),
		p2DeleteObjectRec(1),
	), WithStrict())
	p1ExpectDiags(t, doc)
	if len(doc.objects) != 16 {
		t.Fatalf("len(objects) = %d, want 16", len(doc.objects))
	}
	if f0, ok := doc.objects[0].(META_CREATEFONTINDIRECT_Record); !ok || f0.Font.Height != 12 {
		t.Errorf("objects[0] = %T, want font height 12", doc.objects[0])
	}
	if doc.objects[1] != nil {
		t.Errorf("objects[1] = %T, want nil after delete", doc.objects[1])
	}
	if doc.dc.selectedFont != 0 || doc.dc.font.Height != 12 {
		t.Errorf("after delete slot 1: selectedFont=%d dc.font.Height=%d, want 0/12", doc.dc.selectedFont, doc.dc.font.Height)
	}
	if !doc.p2ObjectSelected(0) || doc.p2ObjectSelected(1) {
		t.Errorf("p2ObjectSelected(0)=%v (1)=%v, want true/false", doc.p2ObjectSelected(0), doc.p2ObjectSelected(1))
	}

	// 删除当前选中的字体/画笔/画刷被拒绝，槽位与状态不变。
	for i, tc := range []struct {
		idx uint16
		msg string
	}{
		{0, "META_DELETEOBJECT index 0 is currently selected"},
		{1, "META_DELETEOBJECT index 1 is currently selected"},
		{2, "META_DELETEOBJECT index 2 is currently selected"},
	} {
		s := p2ObjectWith(t, 5, p2DeleteObjectRec(tc.idx))
		doc := p2SoftAt(t, s, nil, 4, tc.msg)
		p2CheckObjectBase(t, doc, fmt.Sprintf("delete selected case %d", i))
	}

	// 删除未选中的调色板成功：槽位置空，其余不变。
	s := p2ObjectWith(t, 5, p2DeleteObjectRec(3))
	doc = p2MustParse(t, s, WithStrict())
	p1ExpectDiags(t, doc)
	if doc.objects[3] != nil {
		t.Errorf("objects[3] = %T, want nil after deleting unselected palette", doc.objects[3])
	}
	if doc.dc.selectedFont != 0 || doc.dc.selectedPen != 1 || doc.dc.selectedBrush != 2 || doc.dc.selectedPalette != -1 {
		t.Errorf("after deleting unselected palette: selected=(%d,%d,%d,%d), want (0,1,2,-1)", doc.dc.selectedFont, doc.dc.selectedPen, doc.dc.selectedBrush, doc.dc.selectedPalette)
	}
	for i := 0; i < 3; i++ {
		if doc.objects[i] == nil {
			t.Errorf("objects[%d] unexpectedly nil after deleting palette", i)
		}
	}
	if doc.p2ObjectSelected(3) || !doc.p2ObjectSelected(0) || !doc.p2ObjectSelected(1) || !doc.p2ObjectSelected(2) {
		t.Error("selection tracking wrong after deleting unselected palette")
	}
	// 再次删除同一空槽：不是有效对象。
	s = p2ObjectWith(t, 5, p2DeleteObjectRec(3), p2DeleteObjectRec(3))
	doc = p2SoftAt(t, s, nil, 5, "META_DELETEOBJECT index 3 is not a valid object")
	if doc.objects[3] != nil {
		t.Errorf("objects[3] = %T, want nil", doc.objects[3])
	}
	if doc.dc.selectedFont != 0 || doc.dc.selectedPen != 1 || doc.dc.selectedBrush != 2 || doc.dc.selectedPalette != -1 {
		t.Errorf("after double delete: selected=(%d,%d,%d,%d), want (0,1,2,-1)", doc.dc.selectedFont, doc.dc.selectedPen, doc.dc.selectedBrush, doc.dc.selectedPalette)
	}

	// 空槽、越界。
	for i, tc := range []struct {
		idx uint16
		msg string
	}{
		{4, "META_DELETEOBJECT index 4 is not a valid object"},
		{5, "META_DELETEOBJECT index 5 out of range (5 objects)"},
		{0xFFFF, "META_DELETEOBJECT index 65535 out of range (5 objects)"},
	} {
		s := p2ObjectWith(t, 5, p2DeleteObjectRec(tc.idx))
		doc := p2SoftAt(t, s, nil, 4, tc.msg)
		p2CheckObjectBase(t, doc, fmt.Sprintf("delete error case %d", i))
	}
}

func p2ObjectSlotReuse(t *testing.T) {
	red := ColorRef{Red: 255}
	blue := ColorRef{Blue: 255}
	green := ColorRef{Green: 255}
	recs := [][]byte{
		p2CreateFontRec(12, "A"),
		p2CreateFontRec(24, "B"),
		p2DeleteObjectRec(0),
		p2CreateFontRec(36, "C"), // 复用槽 0
		p2DeleteObjectRec(1),     // 字体 B 已非当前选中
		p2CreatePenRec(PS_SOLID, 2, 1, red),
		p2CreatePenRec(PS_DASH, 4, 3, blue),
		p2DeleteObjectRec(1), // 画笔 1 已非当前选中
		p2CreateBrushRec(0, green, 0),
	}
	s := p1Spec(recs...)
	s.numObjects = 4
	doc := p2MustParse(t, s, WithStrict())
	p1ExpectDiags(t, doc)
	if len(doc.objects) != 4 {
		t.Fatalf("len(objects) = %d, want 4", len(doc.objects))
	}
	f0, ok := doc.objects[0].(META_CREATEFONTINDIRECT_Record)
	if !ok || f0.Font.Height != 36 || string(bytes.TrimRight(f0.Font.Facename[:], "\x00")) != "C" {
		t.Errorf("objects[0] = %T %+v, want reused font C height 36", doc.objects[0], f0.Font)
	}
	b1, ok := doc.objects[1].(META_CREATEBRUSHINDIRECT_Record)
	wantBrush := LogBrush{BrushStyle: 0, ColorRef: green}
	if !ok || b1.LogBrush != wantBrush {
		t.Errorf("objects[1] = %T %+v, want reused brush %+v", doc.objects[1], b1.LogBrush, wantBrush)
	}
	wantPen := Pen{PenStyle: PS_DASH, Width: PointS{X: 4, Y: 3}, ColorRef: blue}
	p2r, ok := doc.objects[2].(META_CREATEPENINDIRECT_Record)
	if !ok || p2r.Pen != wantPen {
		t.Errorf("objects[2] = %T %+v, want pen %+v", doc.objects[2], p2r.Pen, wantPen)
	}
	if doc.objects[3] != nil {
		t.Errorf("objects[3] = %T, want nil", doc.objects[3])
	}
	dc := doc.dc
	if dc.selectedFont != 0 || dc.selectedPen != 2 || dc.selectedBrush != 1 || dc.selectedPalette != -1 {
		t.Errorf("selected = (font %d, pen %d, brush %d, palette %d), want (0, 2, 1, -1)", dc.selectedFont, dc.selectedPen, dc.selectedBrush, dc.selectedPalette)
	}
	if dc.font.Height != 36 || dc.pen != wantPen || dc.brush != wantBrush {
		t.Errorf("current objects = font.h %d pen %+v brush %+v, want C/%+v/%+v", dc.font.Height, dc.pen, dc.brush, wantPen, wantBrush)
	}
	if !doc.p2ObjectSelected(0) || !doc.p2ObjectSelected(1) || !doc.p2ObjectSelected(2) || doc.p2ObjectSelected(3) {
		t.Errorf("p2ObjectSelected(0..3) = %v %v %v %v, want true true true false",
			doc.p2ObjectSelected(0), doc.p2ObjectSelected(1), doc.p2ObjectSelected(2), doc.p2ObjectSelected(3))
	}
}

func p2ObjectTableFull(t *testing.T) {
	red := ColorRef{Red: 255}
	green := ColorRef{Green: 255}

	// 字体：第二个字体未能入表，但既有回放语义仍把它设为 DC 当前字体；选中跟踪保持在槽 0。
	s := p1Spec(p2CreateFontRec(12, "First"), p2CreateFontRec(24, "Second"))
	s.numObjects = 1
	doc := p2SoftAt(t, s, nil, 1, "object table full (1 objects)")
	if len(doc.objects) != 1 {
		t.Fatalf("font full: len(objects) = %d, want 1", len(doc.objects))
	}
	if f0, ok := doc.objects[0].(META_CREATEFONTINDIRECT_Record); !ok || f0.Font.Height != 12 {
		t.Errorf("font full: objects[0] = %T, want first font height 12", doc.objects[0])
	}
	if doc.dc.font.Height != 24 || doc.dc.selectedFont != 0 {
		t.Errorf("font full: dc.font.Height=%d selectedFont=%d, want 24/0", doc.dc.font.Height, doc.dc.selectedFont)
	}
	if !doc.p2ObjectSelected(0) || doc.p2ObjectSelected(1) {
		t.Errorf("font full: p2ObjectSelected(0)=%v (1)=%v, want true/false", doc.p2ObjectSelected(0), doc.p2ObjectSelected(1))
	}

	// 画笔：表满时 selectedPen 保持 -1，既有槽 0 字体仍被保护。
	s = p1Spec(p2CreateFontRec(12, "First"), p2CreatePenRec(PS_SOLID, 9, 8, red))
	s.numObjects = 1
	doc = p2SoftAt(t, s, nil, 1, "object table full (1 objects)")
	if len(doc.objects) != 1 {
		t.Fatalf("pen full: len(objects) = %d, want 1", len(doc.objects))
	}
	if f0, ok := doc.objects[0].(META_CREATEFONTINDIRECT_Record); !ok || f0.Font.Height != 12 {
		t.Errorf("pen full: objects[0] = %T, want font height 12", doc.objects[0])
	}
	wantPen := Pen{PenStyle: PS_SOLID, Width: PointS{X: 9, Y: 8}, ColorRef: red}
	if doc.dc.pen != wantPen {
		t.Errorf("pen full: dc.pen = %+v, want new pen %+v", doc.dc.pen, wantPen)
	}
	if doc.dc.selectedPen != -1 || doc.dc.selectedFont != 0 || doc.dc.selectedBrush != -1 {
		t.Errorf("pen full: selected = (font %d, pen %d, brush %d), want (0, -1, -1)", doc.dc.selectedFont, doc.dc.selectedPen, doc.dc.selectedBrush)
	}
	if !doc.p2ObjectSelected(0) || doc.p2ObjectSelected(1) {
		t.Errorf("pen full: p2ObjectSelected(0)=%v (1)=%v, want true/false", doc.p2ObjectSelected(0), doc.p2ObjectSelected(1))
	}

	// 画刷：表满时 selectedBrush 保持 -1，槽 0 画笔仍被保护。
	s = p1Spec(p2CreatePenRec(PS_DASH, 2, 0, red), p2CreateBrushRec(0, green, 0))
	s.numObjects = 1
	doc = p2SoftAt(t, s, nil, 1, "object table full (1 objects)")
	if len(doc.objects) != 1 {
		t.Fatalf("brush full: len(objects) = %d, want 1", len(doc.objects))
	}
	if pen0, ok := doc.objects[0].(META_CREATEPENINDIRECT_Record); !ok || pen0.Pen.PenStyle != PS_DASH {
		t.Errorf("brush full: objects[0] = %T, want pen PS_DASH", doc.objects[0])
	}
	wantBrush := LogBrush{BrushStyle: 0, ColorRef: green}
	if doc.dc.brush != wantBrush || doc.dc.pen != (Pen{PenStyle: PS_DASH, Width: PointS{X: 2}, ColorRef: red}) {
		t.Errorf("brush full: dc.brush=%+v dc.pen=%+v, want %+v / pen PS_DASH", doc.dc.brush, doc.dc.pen, wantBrush)
	}
	if doc.dc.selectedBrush != -1 || doc.dc.selectedPen != 0 || doc.dc.selectedFont != -1 {
		t.Errorf("brush full: selected = (font %d, pen %d, brush %d), want (-1, 0, -1)", doc.dc.selectedFont, doc.dc.selectedPen, doc.dc.selectedBrush)
	}
	if !doc.p2ObjectSelected(0) || doc.p2ObjectSelected(1) {
		t.Errorf("brush full: p2ObjectSelected(0)=%v (1)=%v, want true/false", doc.p2ObjectSelected(0), doc.p2ObjectSelected(1))
	}

	// 调色板：表满时不入表、不设置 dc.palette，也不改变选中跟踪。
	s = p1Spec(p2CreateBrushRec(0, green, 0), p1CreatePaletteRecord(0, 1, []byte{1, 2, 3, 0}))
	s.numObjects = 1
	doc = p2SoftAt(t, s, nil, 1, "object table full (1 objects)")
	if len(doc.objects) != 1 {
		t.Fatalf("palette full: len(objects) = %d, want 1", len(doc.objects))
	}
	if _, ok := doc.objects[0].(META_CREATEBRUSHINDIRECT_Record); !ok {
		t.Errorf("palette full: objects[0] = %T, want brush", doc.objects[0])
	}
	if doc.dc.palette != nil || doc.dc.selectedPalette != -1 || doc.dc.selectedBrush != 0 {
		t.Errorf("palette full: palette=%v selectedPalette=%d selectedBrush=%d, want nil/-1/0", doc.dc.palette, doc.dc.selectedPalette, doc.dc.selectedBrush)
	}
	if doc.p2ObjectSelected(0) != true {
		t.Error("palette full: slot 0 brush should remain selected")
	}
}

func p2ObjectPalette(t *testing.T) {
	entriesA := p1Join([]byte{1, 2, 3, 0}, []byte{4, 5, 6, 7})
	entriesB := p1Join([]byte{10, 20, 30, 9})
	palA := p1CreatePaletteRecord(5, 2, entriesA)
	palB := p1CreatePaletteRecord(9, 1, entriesB)
	wantA := []PaletteEntry{{Red: 1, Green: 2, Blue: 3}, {Red: 4, Green: 5, Blue: 6, Values: 7}}
	wantB := []PaletteEntry{{Red: 10, Green: 20, Blue: 30, Values: 9}}

	// 创建调色板不自动选中。
	s := p1Spec(palA)
	s.numObjects = 2
	doc := p2MustParse(t, s, WithStrict())
	p1ExpectDiags(t, doc)
	rec, ok := doc.objects[0].(META_CREATEPALETTE_Record)
	if !ok {
		t.Fatalf("objects[0] = %T, want palette record", doc.objects[0])
	}
	if rec.Palette.Start != 5 || rec.Palette.NumberOfEntries != 2 || len(rec.Palette.aPaletteEntries) != 2 {
		t.Errorf("stored palette = start %d entries %d len %d, want 5/2/2", rec.Palette.Start, rec.Palette.NumberOfEntries, len(rec.Palette.aPaletteEntries))
	}
	for i, want := range wantA {
		if rec.Palette.aPaletteEntries[i] != want {
			t.Errorf("stored palette entry[%d] = %+v, want %+v", i, rec.Palette.aPaletteEntries[i], want)
		}
	}
	if doc.dc.selectedPalette != -1 || doc.dc.palette != nil || doc.p2ObjectSelected(0) {
		t.Errorf("palette creation auto-selected: selectedPalette=%d palette=%v selected=%v", doc.dc.selectedPalette, doc.dc.palette, doc.p2ObjectSelected(0))
	}

	// SELECTPALETTE 选中调色板；字体/画笔/画刷的选中不受影响。
	doc = p2MustParse(t, p1Spec(p2CreateFontRec(12, "F"), palA, p2SelectPaletteRec(1)), WithStrict())
	p1ExpectDiags(t, doc)
	dc := doc.dc
	if dc.selectedFont != 0 || dc.selectedPalette != 1 || dc.selectedPen != -1 || dc.selectedBrush != -1 {
		t.Errorf("select palette: selected = (font %d, pen %d, brush %d, palette %d), want (0, -1, -1, 1)", dc.selectedFont, dc.selectedPen, dc.selectedBrush, dc.selectedPalette)
	}
	if dc.palette == nil {
		t.Fatal("select palette: dc.palette = nil, want selected palette")
	}
	if dc.palette.Start != 5 || dc.palette.NumberOfEntries != 2 || len(dc.palette.aPaletteEntries) != 2 {
		t.Fatalf("select palette: dc.palette = start %d entries %d len %d, want 5/2/2", dc.palette.Start, dc.palette.NumberOfEntries, len(dc.palette.aPaletteEntries))
	}
	for i, want := range wantA {
		if dc.palette.aPaletteEntries[i] != want {
			t.Errorf("select palette: dc.palette entry[%d] = %+v, want %+v", i, dc.palette.aPaletteEntries[i], want)
		}
	}
	if !doc.p2ObjectSelected(1) || !doc.p2ObjectSelected(0) {
		t.Error("select palette: slots 0 and 1 should both be selected")
	}

	// 已选中的调色板不能被 DELETEOBJECT 删除。
	s = p1Spec(p2CreateFontRec(12, "F"), palA, p2SelectPaletteRec(1), p2DeleteObjectRec(1))
	s.numObjects = 2
	doc = p2SoftAt(t, s, nil, 3, "META_DELETEOBJECT index 1 is currently selected")
	if _, ok := doc.objects[1].(META_CREATEPALETTE_Record); !ok {
		t.Errorf("delete selected palette: objects[1] = %T, want palette still present", doc.objects[1])
	}
	if doc.dc.selectedPalette != 1 || doc.dc.palette == nil || doc.dc.palette.Start != 5 {
		t.Errorf("delete selected palette: selectedPalette=%d palette=%+v, want 1 / start 5", doc.dc.selectedPalette, doc.dc.palette)
	}

	// 切换选中：旧调色板不再受保护，可被删除；随后选中已释放的槽报“不是调色板对象”。
	recs := [][]byte{palA, palB, p2SelectPaletteRec(0), p2SelectPaletteRec(1)}
	s = p1Spec(recs...)
	s.numObjects = 2
	doc = p2MustParse(t, s, WithStrict())
	p1ExpectDiags(t, doc)
	if doc.dc.selectedPalette != 1 || doc.dc.palette == nil || doc.dc.palette.Start != 9 || doc.dc.palette.NumberOfEntries != 1 || len(doc.dc.palette.aPaletteEntries) != 1 || doc.dc.palette.aPaletteEntries[0] != wantB[0] {
		t.Errorf("switch palette: selectedPalette=%d palette=%+v, want slot 1 palette B start 9", doc.dc.selectedPalette, doc.dc.palette)
	}
	if doc.p2ObjectSelected(0) || !doc.p2ObjectSelected(1) {
		t.Errorf("switch palette: p2ObjectSelected(0)=%v (1)=%v, want false/true", doc.p2ObjectSelected(0), doc.p2ObjectSelected(1))
	}
	if _, ok := doc.objects[0].(META_CREATEPALETTE_Record); !ok {
		t.Errorf("switch palette: objects[0] = %T, want palette A still present", doc.objects[0])
	}

	s = p1Spec(palA, palB, p2SelectPaletteRec(0), p2SelectPaletteRec(1), p2DeleteObjectRec(0), p2SelectPaletteRec(0))
	s.numObjects = 2
	doc = p2SoftAt(t, s, nil, 5, "META_SELECTPALETTE index 0 is not a palette object")
	if doc.objects[0] != nil {
		t.Errorf("delete unselected palette: objects[0] = %T, want nil", doc.objects[0])
	}
	if doc.dc.selectedPalette != 1 || doc.dc.palette == nil || doc.dc.palette.Start != 9 {
		t.Errorf("delete unselected palette: selectedPalette=%d palette=%+v, want 1 / start 9", doc.dc.selectedPalette, doc.dc.palette)
	}
	if doc.p2ObjectSelected(0) || !doc.p2ObjectSelected(1) {
		t.Errorf("delete unselected palette: p2ObjectSelected(0)=%v (1)=%v, want false/true", doc.p2ObjectSelected(0), doc.p2ObjectSelected(1))
	}

	// SELECTPALETTE 错误路径：越界、非调色板类型、空槽；均不改变状态。
	prefix5 := [][]byte{
		p2CreateFontRec(12, "F"),
		p2CreatePenRec(PS_SOLID, 1, 0, ColorRef{Red: 255}),
		p2CreateBrushRec(0, ColorRef{Green: 255}, 0),
		palA,
		palB,
	}
	checkPaletteBase := func(t *testing.T, doc *WMF, label string) {
		t.Helper()
		dc := doc.dc
		if dc.selectedPalette != -1 || dc.palette != nil {
			t.Errorf("%s: selectedPalette=%d palette=%+v, want -1/nil", label, dc.selectedPalette, dc.palette)
		}
		if dc.selectedFont != 0 || dc.selectedPen != 1 || dc.selectedBrush != 2 {
			t.Errorf("%s: selected = (font %d, pen %d, brush %d), want (0, 1, 2)", label, dc.selectedFont, dc.selectedPen, dc.selectedBrush)
		}
		if len(doc.objects) != 6 {
			t.Fatalf("%s: len(objects) = %d, want 6", label, len(doc.objects))
		}
		if _, ok := doc.objects[0].(META_CREATEFONTINDIRECT_Record); !ok {
			t.Errorf("%s: objects[0] = %T, want font", label, doc.objects[0])
		}
		if _, ok := doc.objects[1].(META_CREATEPENINDIRECT_Record); !ok {
			t.Errorf("%s: objects[1] = %T, want pen", label, doc.objects[1])
		}
		if _, ok := doc.objects[2].(META_CREATEBRUSHINDIRECT_Record); !ok {
			t.Errorf("%s: objects[2] = %T, want brush", label, doc.objects[2])
		}
		if _, ok := doc.objects[3].(META_CREATEPALETTE_Record); !ok {
			t.Errorf("%s: objects[3] = %T, want palette A", label, doc.objects[3])
		}
		if _, ok := doc.objects[4].(META_CREATEPALETTE_Record); !ok {
			t.Errorf("%s: objects[4] = %T, want palette B", label, doc.objects[4])
		}
		if doc.objects[5] != nil {
			t.Errorf("%s: objects[5] = %T, want nil", label, doc.objects[5])
		}
		if doc.p2ObjectSelected(3) || doc.p2ObjectSelected(4) {
			t.Errorf("%s: palettes must not be reported selected", label)
		}
	}
	for i, tc := range []struct {
		idx uint16
		msg string
	}{
		{6, "META_SELECTPALETTE index 6 out of range (6 objects)"},
		{0xFFFF, "META_SELECTPALETTE index 65535 out of range (6 objects)"},
		{0, "META_SELECTPALETTE index 0 is not a palette object"},
		{1, "META_SELECTPALETTE index 1 is not a palette object"},
		{2, "META_SELECTPALETTE index 2 is not a palette object"},
		{5, "META_SELECTPALETTE index 5 is not a palette object"},
	} {
		recs := append(append([][]byte{}, prefix5...), p2SelectPaletteRec(tc.idx))
		s := p1Spec(recs...)
		s.numObjects = 6
		doc := p2SoftAt(t, s, nil, 5, tc.msg)
		checkPaletteBase(t, doc, fmt.Sprintf("palette error case %d", i))
	}

	// 先成功选中 A，再选非调色板槽失败：保持 A 的选中状态。
	recs = append(append([][]byte{}, prefix5...), p2SelectPaletteRec(3), p2SelectPaletteRec(1))
	s = p1Spec(recs...)
	s.numObjects = 6
	doc = p2SoftAt(t, s, nil, 6, "META_SELECTPALETTE index 1 is not a palette object")
	if doc.dc.selectedPalette != 3 || doc.dc.palette == nil || doc.dc.palette.Start != 5 || len(doc.dc.palette.aPaletteEntries) != 2 {
		t.Errorf("failed reselect: selectedPalette=%d palette=%+v, want slot 3 palette A start 5", doc.dc.selectedPalette, doc.dc.palette)
	}
	if !doc.p2ObjectSelected(3) || doc.p2ObjectSelected(4) {
		t.Errorf("failed reselect: p2ObjectSelected(3)=%v (4)=%v, want true/false", doc.p2ObjectSelected(3), doc.p2ObjectSelected(4))
	}

	// 两个调色板之间切换。
	recs = append(append([][]byte{}, prefix5...), p2SelectPaletteRec(3), p2SelectPaletteRec(4))
	s = p1Spec(recs...)
	s.numObjects = 6
	doc = p2MustParse(t, s, WithStrict())
	p1ExpectDiags(t, doc)
	if doc.dc.selectedPalette != 4 || doc.dc.palette == nil || doc.dc.palette.Start != 9 || doc.dc.palette.NumberOfEntries != 1 || len(doc.dc.palette.aPaletteEntries) != 1 || doc.dc.palette.aPaletteEntries[0] != wantB[0] {
		t.Errorf("switch A->B: selectedPalette=%d palette=%+v, want slot 4 palette B start 9", doc.dc.selectedPalette, doc.dc.palette)
	}
	if doc.p2ObjectSelected(3) || !doc.p2ObjectSelected(4) {
		t.Errorf("switch A->B: p2ObjectSelected(3)=%v (4)=%v, want false/true", doc.p2ObjectSelected(3), doc.p2ObjectSelected(4))
	}
}

// ---------------------------------------------------------------------------
// P2LogicalToDevice
// ---------------------------------------------------------------------------

func p2SuiteLogicalToDevice(t *testing.T) {
	huge := int(^uint(0) >> 1)

	// MM_TEXT：仅受窗口/视口原点与窗口缩放影响，不再隐式取绝对值；Header.Inch 无关。
	for _, inch := range []uint16{0, 96, 2540} {
		w := &WMF{Header: Header{Inch: inch}, dc: wmfDc{mapMode: MM_TEXT, wx: 10, wy: 20, wsx: 1, wsy: 1, mx: 1, my: 1}}
		p2CheckLogical(t, w, 110, 70, 100, 50, fmt.Sprintf("MM_TEXT inch=%d positive", inch))
		p2CheckLogical(t, w, -5, -10, -15, -30, fmt.Sprintf("MM_TEXT inch=%d negative", inch))
	}
	w := &WMF{Header: Header{Inch: 2540}, dc: wmfDc{mapMode: MM_TEXT, wx: 10, wy: 20, wsx: 1, wsy: 1, mx: 1, my: 1}}
	p2Almost(t, w.toAbsoluteX(110), 100, "toAbsoluteX MM_TEXT")
	p2Almost(t, w.toAbsoluteY(70), 50, "toAbsoluteY MM_TEXT")
	p2Almost(t, w.toAbsoluteX(-5), -15, "toAbsoluteX MM_TEXT negative")
	p2Almost(t, w.toAbsoluteY(-10), -30, "toAbsoluteY MM_TEXT negative")

	w.dc.wsx = 0
	w.dc.wsy = math.NaN()
	p2CheckLogical(t, w, 15, 25, 5, 5, "MM_TEXT zero/NaN ws fallback")
	w.dc.wsx = math.Inf(1)
	w.dc.wsy = math.Inf(-1)
	p2CheckLogical(t, w, 15, 25, 5, 5, "MM_TEXT inf ws fallback")

	// mapMode==0 按 MM_TEXT 语义；零值 DC 的 ws 也按 1 处理。
	w0 := &WMF{dc: wmfDc{wx: 5, wy: 5, wsx: 1, wsy: 1}}
	p2CheckLogical(t, w0, 8, 9, 3, 4, "zero mapMode")
	z := &WMF{}
	p2CheckLogical(t, z, 8, 9, 8, 9, "zero WMF")

	// MM_DPI 与未知值：与 MM_TEXT 同路径，忽略 mx/my 与 Header.Inch。
	wDPI := &WMF{Header: Header{Inch: 2540}, dc: wmfDc{mapMode: MM_DPI, wsx: 2, wsy: 4, mx: 7, my: 9, ww: 10, wh: 10, vw: 10, vh: 10}}
	p2CheckLogical(t, wDPI, 10, 20, 5, 5, "MM_DPI")
	wUnknown := &WMF{Header: Header{Inch: 96}, dc: wmfDc{mapMode: 99, wx: 2, wy: -1, wox: 3, woy: 4, wsx: 2, wsy: 0.5, vx: 10, vy: -20}}
	p2CheckLogical(t, wUnknown, 15, 4, 15, -18, "unknown map mode")

	// 公制模式：x 向右、y 向上，按 Header.Inch 换算；wsx/wsy 缩放；mx/my 与范围无关。
	metricModes := []uint16{MM_LOMETRIC, MM_HIMETRIC, MM_LOENGLISH, MM_HIENGLISH, MM_TWIPS}
	metricUnits := []float64{254, 2540, 100, 1000, 1440}
	for i, mode := range metricModes {
		unit := metricUnits[i]
		for _, inch := range []uint16{96, 254, 2540} {
			wm := &WMF{Header: Header{Inch: inch}, dc: wmfDc{mapMode: mode, wsx: 1, wsy: 1}}
			p2CheckLogical(t, wm, unit, unit, float64(inch), -float64(inch), fmt.Sprintf("metric mode=%d inch=%d", mode, inch))
			p2CheckLogical(t, wm, -unit, -unit, -float64(inch), float64(inch), fmt.Sprintf("metric mode=%d inch=%d negative", mode, inch))
		}
		// Header.Inch 缺失（0）按 96 DPI。
		wm := &WMF{Header: Header{Inch: 0}, dc: wmfDc{mapMode: mode, wsx: 1, wsy: 1}}
		p2CheckLogical(t, wm, unit, unit, 96, -96, fmt.Sprintf("metric mode=%d fallback dpi", mode))
	}

	// MM_LOENGLISH：窗口/视口原点、偏移、vx/vy、wsx/wsy 缩放综合。
	wm := &WMF{Header: Header{Inch: 96}, dc: wmfDc{mapMode: MM_LOENGLISH, wx: 10, wy: 20, wox: 5, woy: -4, wsx: 2, wsy: 4, vx: 7, vy: 8, mx: 9, my: 9, ww: 3, wh: 5, vw: 30, vh: 50}}
	// ox=15, oy=16, k=0.96
	p2CheckLogical(t, wm, 115, 116, 55, -16, "MM_LOENGLISH scaled positive")
	p2CheckLogical(t, wm, -85, -84, -41, 32, "MM_LOENGLISH scaled negative")
	p2Almost(t, wm.toAbsoluteX(115), 55, "toAbsoluteX MM_LOENGLISH")
	p2Almost(t, wm.toAbsoluteY(116), -16, "toAbsoluteY MM_LOENGLISH")

	// 公制模式下 wsx/wsy 为 0 按 1 处理。
	wmz := &WMF{Header: Header{Inch: 96}, dc: wmfDc{mapMode: MM_TWIPS, wsx: 0, wsy: 0}}
	p2CheckLogical(t, wmz, 150, 150, 10, -10, "MM_TWIPS zero ws fallback")

	// MM_ANISOTROPIC：两轴独立比例，原点/视口偏移，wsx/wsy 作用在各自轴。
	wa := &WMF{Header: Header{Inch: 96}, dc: wmfDc{mapMode: MM_ANISOTROPIC, ww: 100, wh: 200, vw: 200, vh: 50, wsx: 1, wsy: 1, wx: 10, wy: 20, wox: 4, woy: -2, vx: 5, vy: 6}}
	p2CheckLogical(t, wa, 100, 100, 177, 26.5, "anisotropic base")
	p2CheckLogical(t, wa, 0, -2, -23, 1, "anisotropic negative")
	wa.dc.wsx = 2
	wa.dc.wsy = 0.5
	p2CheckLogical(t, wa, 100, 100, 91, 47, "anisotropic ws scaling")

	wm1 := &WMF{dc: wmfDc{mapMode: MM_ANISOTROPIC, ww: 100, wh: 100, vw: -200, vh: 100, wsx: 1, wsy: 1}}
	p2CheckLogical(t, wm1, 10, 10, -20, 10, "anisotropic horizontal mirror")
	wm1.dc.vw = -200
	wm1.dc.vh = -100
	p2CheckLogical(t, wm1, 10, 10, -20, -10, "anisotropic both mirrored")

	// 范围或缓存缺失时的回退。
	for _, tc := range []struct {
		name         string
		dc           wmfDc
		wantX, wantY float64
	}{
		{"cached ratio", wmfDc{mapMode: MM_ANISOTROPIC, mx: 3, my: -4}, 30, -40},
		{"zero cache falls back to one", wmfDc{mapMode: MM_ANISOTROPIC}, 10, 10},
		{"NaN cache falls back to one", wmfDc{mapMode: MM_ANISOTROPIC, mx: math.NaN(), my: math.NaN()}, 10, 10},
		{"Inf cache falls back to one", wmfDc{mapMode: MM_ANISOTROPIC, mx: math.Inf(1), my: math.Inf(-1)}, 10, 10},
		{"partial compute and cache", wmfDc{mapMode: MM_ANISOTROPIC, ww: 100, vw: 0, mx: 3, my: 0}, 30, 10},
		{"cached ratio divided by ws", wmfDc{mapMode: MM_ANISOTROPIC, ww: 100, vw: 0, mx: 3, wsx: 2, my: -2, wsy: 4}, 15, -5},
		{"computed overrides stale cache", wmfDc{mapMode: MM_ANISOTROPIC, ww: 200, vw: 100, wh: 100, vh: 300, mx: 9, my: 9}, 5, 30},
	} {
		d := tc.dc
		d.wsx = 1
		if tc.dc.wsx != 0 {
			d.wsx = tc.dc.wsx
		}
		d.wsy = 1
		if tc.dc.wsy != 0 {
			d.wsy = tc.dc.wsy
		}
		wt := &WMF{dc: d}
		p2CheckLogical(t, wt, 10, 10, tc.wantX, tc.wantY, tc.name)
	}

	// 非有限结果在乘 scale 之前归零。
	wo := &WMF{dc: wmfDc{mapMode: MM_ANISOTROPIC, ww: 1, vw: huge, wh: 1, vh: 1, wsx: math.SmallestNonzeroFloat64, wsy: 1}}
	p2CheckLogical(t, wo, 10, 7, 0, 7, "anisotropic overflow x only")

	// MM_ISOTROPIC：取两轴比例绝对值的较小者，符号各自保留。
	wi := &WMF{Header: Header{Inch: 96}, dc: wmfDc{mapMode: MM_ISOTROPIC, ww: 100, wh: 100, vw: 200, vh: 100, wx: 10, wy: 20, wsx: 1, wsy: 1}}
	p2CheckLogical(t, wi, 110, 120, 100, 100, "isotropic min axis x")
	p2CheckLogical(t, wi, 0, 0, -10, -20, "isotropic negative coords")

	w2 := &WMF{dc: wmfDc{mapMode: MM_ISOTROPIC, ww: 100, wh: 200, vw: 200, vh: 100, wsx: 1, wsy: 1}}
	p2CheckLogical(t, w2, 100, 200, 50, 100, "isotropic min axis y")
	w2.scale = 0.5
	p2CheckLogical(t, w2, 100, 200, 25, 50, "isotropic with w.scale")
	w2.scale = 0

	// 符号：负视口范围镜像，两轴独立取符号。
	for _, tc := range []struct {
		name         string
		vw, vh       int
		wantX, wantY float64
	}{
		{"x mirrored", -200, 100, -10, 20},
		{"both mirrored", -200, -100, -10, -20},
	} {
		ws := &WMF{dc: wmfDc{mapMode: MM_ISOTROPIC, ww: 100, wh: 100, vw: tc.vw, vh: tc.vh, wsx: 1, wsy: 1}}
		p2CheckLogical(t, ws, 10, 20, tc.wantX, tc.wantY, "isotropic "+tc.name)
	}
	// 不同量级的异号比例：取较小绝对值，符号分别保留。
	ws := &WMF{dc: wmfDc{mapMode: MM_ISOTROPIC, ww: 400, wh: 100, vw: 200, vh: -50, wsx: 1, wsy: 1}}
	p2CheckLogical(t, ws, 100, 100, 50, -50, "isotropic opposite signs")

	// wsx/wsy 先作用于各自轴的比例，再取等比例。
	ws = &WMF{dc: wmfDc{mapMode: MM_ISOTROPIC, ww: 100, wh: 100, vw: 200, vh: 100, wsx: 2, wsy: 1}}
	p2CheckLogical(t, ws, 10, 10, 10, 10, "isotropic wsx equalizes")
	ws = &WMF{dc: wmfDc{mapMode: MM_ISOTROPIC, ww: 100, wh: 100, vw: 200, vh: 100, wsx: 1, wsy: 4}}
	p2CheckLogical(t, ws, 100, 100, 25, 25, "isotropic wsy equalizes")

	// 回退缓存与符号。
	ws = &WMF{dc: wmfDc{mapMode: MM_ISOTROPIC, mx: 3, my: -4}}
	p2CheckLogical(t, ws, 10, 10, 30, -30, "isotropic cached ratio")
	ws = &WMF{dc: wmfDc{mapMode: MM_ISOTROPIC}}
	p2CheckLogical(t, ws, 10, 10, 10, 10, "isotropic zero cache")
	ws = &WMF{dc: wmfDc{mapMode: MM_ISOTROPIC, mx: math.NaN(), my: math.NaN()}}
	p2CheckLogical(t, ws, 10, 10, 10, 10, "isotropic NaN cache")
	ws = &WMF{dc: wmfDc{mapMode: MM_ISOTROPIC, mx: 2, my: 0}}
	p2CheckLogical(t, ws, 10, 10, 10, 10, "isotropic zero my falls back to one")
	ws = &WMF{dc: wmfDc{mapMode: MM_ISOTROPIC, mx: 0, my: -4}}
	p2CheckLogical(t, ws, 10, 10, 10, -10, "isotropic zero mx falls back to one")

	// 原点、偏移与视口原点。
	ws = &WMF{dc: wmfDc{mapMode: MM_ISOTROPIC, ww: 100, wh: 100, vw: 200, vh: 200, wsx: 1, wsy: 1, wx: 5, wy: 5, wox: 1, woy: 1, vx: 10, vy: 20}}
	p2CheckLogical(t, ws, 16, 26, 30, 60, "isotropic origins")
	p2Almost(t, ws.toAbsoluteX(16), 30, "toAbsoluteX isotropic")
	p2Almost(t, ws.toAbsoluteY(26), 60, "toAbsoluteY isotropic")

	// 非有限归一化：两轴都溢出归零；单轴溢出被较小比例钳制为有限值。
	ws = &WMF{dc: wmfDc{mapMode: MM_ISOTROPIC, ww: 1, wh: 1, vw: huge, vh: huge, wsx: math.SmallestNonzeroFloat64, wsy: math.SmallestNonzeroFloat64}}
	p2CheckLogical(t, ws, 10, 10, 0, 0, "isotropic both overflow")
	ws = &WMF{dc: wmfDc{mapMode: MM_ISOTROPIC, ww: 1, wh: 1, vw: huge, vh: 1, wsx: math.SmallestNonzeroFloat64, wsy: 1}}
	p2CheckLogical(t, ws, 10, 10, 10, 10, "isotropic huge axis clamped to finite axis")

	// w.scale 对像素后端画布的缩放：仅 scale > 0 且 != 1 时生效。
	ws = &WMF{dc: wmfDc{mapMode: MM_TEXT, wx: 10, wy: 10, wsx: 1, wsy: 1}, scale: 0.5}
	p2CheckLogical(t, ws, 20, 30, 5, 10, "MM_TEXT scale 0.5")
	p2Almost(t, ws.toAbsoluteX(20), 5, "toAbsoluteX scaled")
	p2Almost(t, ws.toAbsoluteY(30), 10, "toAbsoluteY scaled")
	for _, sc := range []float64{0, 1, -2} {
		ws.scale = sc
		p2CheckLogical(t, ws, 20, 30, 10, 20, fmt.Sprintf("MM_TEXT scale %v ignored", sc))
	}
	ws.scale = 2
	p2CheckLogical(t, ws, 20, 30, 20, 40, "MM_TEXT scale 2")

	// 溢出归零发生在乘 scale 之前。
	wo = &WMF{dc: wmfDc{mapMode: MM_TEXT, wsx: math.SmallestNonzeroFloat64, wsy: 1}, scale: 2}
	p2CheckLogical(t, wo, 10, 10, 0, 20, "overflow reset before scale")
}

// ---------------------------------------------------------------------------
// P2SamplesRegression
// ---------------------------------------------------------------------------

func p2SuiteSamplesRegression(t *testing.T) {
	t.Run("2doorvan", p2Sample2Doorvan)
	t.Run("image1", p2SampleImage1)
	t.Run("image4", p2SampleImage4)
}

func p2Sample2Doorvan(t *testing.T) {
	data := p2SampleData(t, "2doorvan.wmf")
	doc := p2Parse(t, data)
	p1ExpectDiags(t, doc, p1RecDiag(7746, 319, 0, "trailing 46 bytes after EOF"))

	if _, err := NewWMF(data, WithStrict()); err == nil {
		t.Fatal("strict: expected trailing-bytes error, got nil")
	} else {
		p1ExpectRecordError(t, err, 7746, 319, 0, "trailing 46 bytes after EOF")
	}

	dc := doc.dc
	if dc.mapMode != MM_TEXT || dc.rop2 != R2_COPYPEN || dc.stretchMode != COLORONCOLOR || dc.charExtra != 0 {
		t.Errorf("dc = mapMode %d rop2 %d stretchMode %d charExtra %d, want defaults 1/13/3/0", dc.mapMode, dc.rop2, dc.stretchMode, dc.charExtra)
	}
	if dc.textAlign != "left" || dc.verticalAlign != "top" || dc.textAlignMode != 0 {
		t.Errorf("align = (%q, %q, %#x), want (left, top, 0)", dc.textAlign, dc.verticalAlign, dc.textAlignMode)
	}
	if dc.wx != -8 || dc.wy != -8 || dc.ww != 1905 || dc.wh != 692 {
		t.Errorf("window = (wx %d, wy %d, ww %d, wh %d), want (-8, -8, 1905, 692)", dc.wx, dc.wy, dc.ww, dc.wh)
	}
	if dc.wox != 0 || dc.woy != 0 || dc.vx != 0 || dc.vy != 0 || dc.vw != 0 || dc.vh != 0 {
		t.Errorf("offsets/viewport = (%d,%d,%d,%d,%d,%d), want zeros", dc.wox, dc.woy, dc.vx, dc.vy, dc.vw, dc.vh)
	}
	if dc.wsx != 1 || dc.wsy != 1 || dc.mx != 1 || dc.my != 1 {
		t.Errorf("ws/mapping = (%v,%v,%v,%v), want all 1", dc.wsx, dc.wsy, dc.mx, dc.my)
	}
	if dc.selectedBrush != -1 || dc.selectedPen != -1 || dc.selectedFont != -1 || dc.selectedPalette != -1 {
		t.Errorf("selected = (%d,%d,%d,%d), want all -1", dc.selectedBrush, dc.selectedPen, dc.selectedFont, dc.selectedPalette)
	}
	if dc.palette != nil || dc.fillMode != OPAQUE || dc.polyfillmode != ALTERNATE || dc.textColor != "#000" || dc.fillColor != (ColorRef{}) {
		t.Errorf("dc fill/text = palette %v fillMode %d polyfillmode %d textColor %q fillColor %+v, want defaults", dc.palette, dc.fillMode, dc.polyfillmode, dc.textColor, dc.fillColor)
	}
	if dc.font != (wmfFont{}) || dc.brush != (LogBrush{BrushStyle: BS_NULL}) || dc.pen != (Pen{Width: PointS{X: 1}}) {
		t.Errorf("default objects changed: font=%+v brush=%+v pen=%+v", dc.font, dc.brush, dc.pen)
	}
	if doc.scale != 1 || doc.dcStackIndex != 0 || len(doc.dcStack) != 0 {
		t.Errorf("scale=%v stackIndex=%d stackLen=%d, want 1/0/0", doc.scale, doc.dcStackIndex, len(doc.dcStack))
	}

	// 对象表：槽 0 画刷、槽 1 画笔、其余为空。
	if len(doc.objects) != 4 {
		t.Fatalf("len(objects) = %d, want 4", len(doc.objects))
	}
	brush0, ok := doc.objects[0].(META_CREATEBRUSHINDIRECT_Record)
	if !ok || brush0.LogBrush != (LogBrush{BrushStyle: BS_NULL}) {
		t.Errorf("objects[0] = %T %+v, want BS_NULL brush", doc.objects[0], brush0.LogBrush)
	}
	pen1, ok := doc.objects[1].(META_CREATEPENINDIRECT_Record)
	wantPen := Pen{PenStyle: 5, Width: PointS{X: 0, Y: 0}, ColorRef: ColorRef{Red: 255, Green: 255, Blue: 255}}
	if !ok || pen1.Pen != wantPen {
		t.Errorf("objects[1] = %T %+v, want pen %+v", doc.objects[1], pen1.Pen, wantPen)
	}
	for i := 2; i < 4; i++ {
		if doc.objects[i] != nil {
			t.Errorf("objects[%d] = %T, want nil", i, doc.objects[i])
		}
	}
	for i := range doc.objects {
		if doc.p2ObjectSelected(i) {
			t.Errorf("p2ObjectSelected(%d) = true, want false (no object selected)", i)
		}
	}

	dx, dy := doc.logicalToDevice(100, 100)
	p2Almost(t, dx, 108, "2doorvan logicalToDevice dx")
	p2Almost(t, dy, 108, "2doorvan logicalToDevice dy")
	p2Almost(t, doc.toAbsoluteX(100), 108, "2doorvan toAbsoluteX")
	p2Almost(t, doc.toAbsoluteY(100), 108, "2doorvan toAbsoluteY")
}

func p2SampleImage1(t *testing.T) {
	data := p2SampleData(t, "image1.wmf")
	doc := p2Parse(t, data)
	p1ExpectDiags(t, doc)
	strict := p2Parse(t, data, WithStrict())
	p1ExpectDiags(t, strict)
	if strict.dc != doc.dc {
		t.Errorf("strict and compatible DC differ:\n strict=%+v\n compat=%+v", strict.dc, doc.dc)
	}
	if strict.scale != doc.scale || strict.scale != 1 {
		t.Errorf("scale strict=%v compat=%v, want 1", strict.scale, doc.scale)
	}

	dc := doc.dc
	if dc.mapMode != MM_TEXT || dc.rop2 != R2_COPYPEN || dc.stretchMode != COLORONCOLOR || dc.charExtra != 0 {
		t.Errorf("dc = mapMode %d rop2 %d stretchMode %d charExtra %d, want defaults 1/13/3/0", dc.mapMode, dc.rop2, dc.stretchMode, dc.charExtra)
	}
	if dc.textAlign != "left" || dc.verticalAlign != "baseline" || dc.textAlignMode != 0x18 {
		t.Errorf("align = (%q, %q, %#x), want (left, baseline, 0x18)", dc.textAlign, dc.verticalAlign, dc.textAlignMode)
	}
	if dc.wx != 0 || dc.wy != 0 || dc.wox != 0 || dc.woy != 0 || dc.ww != 11008 || dc.wh != 672 {
		t.Errorf("window = (wx %d, wy %d, ww %d, wh %d, wox %d, woy %d), want (0,0,11008,672,0,0)", dc.wx, dc.wy, dc.ww, dc.wh, dc.wox, dc.woy)
	}
	if dc.vx != 0 || dc.vy != 0 || dc.vw != 0 || dc.vh != 0 || dc.wsx != 1 || dc.wsy != 1 || dc.mx != 1 || dc.my != 1 {
		t.Errorf("viewport/ws/mapping unexpected: v(%d,%d,%d,%d) ws(%v,%v) m(%v,%v)", dc.vx, dc.vy, dc.vw, dc.vh, dc.wsx, dc.wsy, dc.mx, dc.my)
	}
	if dc.selectedBrush != -1 || dc.selectedPen != -1 || dc.selectedFont != 0 || dc.selectedPalette != -1 {
		t.Errorf("selected = (brush %d, pen %d, font %d, palette %d), want (-1,-1,0,-1)", dc.selectedBrush, dc.selectedPen, dc.selectedFont, dc.selectedPalette)
	}
	if dc.palette != nil || dc.fillMode != TRANSPARENT || dc.polyfillmode != ALTERNATE || dc.textColor != "#000000" || dc.fillColor != (ColorRef{Red: 255, Green: 255, Blue: 255}) {
		t.Errorf("dc fill/text = palette %v fillMode %d polyfillmode %d textColor %q fillColor %+v", dc.palette, dc.fillMode, dc.polyfillmode, dc.textColor, dc.fillColor)
	}
	if dc.font.Height != 16 || dc.font.Width != 7 || dc.font.Weight != 700 || dc.font.Italic != 0 {
		t.Errorf("dc.font = h %d w %d weight %d italic %d, want 16/7/700/0", dc.font.Height, dc.font.Width, dc.font.Weight, dc.font.Italic)
	}
	if dc.brush != (LogBrush{BrushStyle: BS_NULL}) || dc.pen != (Pen{Width: PointS{X: 1}}) {
		t.Errorf("default brush/pen changed: brush=%+v pen=%+v", dc.brush, dc.pen)
	}
	if doc.scale != 1 || doc.dcStackIndex != 0 || len(doc.dcStack) != 0 {
		t.Errorf("scale=%v stackIndex=%d stackLen=%d, want 1/0/0", doc.scale, doc.dcStackIndex, len(doc.dcStack))
	}
	if len(doc.objects) != 2 {
		t.Fatalf("len(objects) = %d, want 2", len(doc.objects))
	}
	font0, ok := doc.objects[0].(META_CREATEFONTINDIRECT_Record)
	if !ok || font0.Font != dc.font {
		t.Errorf("objects[0] = %T %+v, want selected font record", doc.objects[0], font0.Font)
	}
	if doc.objects[1] != nil {
		t.Errorf("objects[1] = %T, want nil", doc.objects[1])
	}
	if !doc.p2ObjectSelected(0) || doc.p2ObjectSelected(1) {
		t.Errorf("p2ObjectSelected(0)=%v (1)=%v, want true/false", doc.p2ObjectSelected(0), doc.p2ObjectSelected(1))
	}

	dx, dy := doc.logicalToDevice(100, 100)
	p2Almost(t, dx, 100, "image1 logicalToDevice dx")
	p2Almost(t, dy, 100, "image1 logicalToDevice dy")
	p2Almost(t, doc.toAbsoluteX(100), 100, "image1 toAbsoluteX")
	p2Almost(t, doc.toAbsoluteY(100), 100, "image1 toAbsoluteY")
}

func p2SampleImage4(t *testing.T) {
	data := p2SampleData(t, "image4.wmf")
	doc := p2Parse(t, data)
	p1ExpectDiags(t, doc)
	strict := p2Parse(t, data, WithStrict())
	p1ExpectDiags(t, strict)
	if strict.dc != doc.dc {
		t.Errorf("strict and compatible DC differ:\n strict=%+v\n compat=%+v", strict.dc, doc.dc)
	}
	if strict.scale != doc.scale || strict.scale != 1 {
		t.Errorf("scale strict=%v compat=%v, want 1", strict.scale, doc.scale)
	}

	dc := doc.dc
	if dc.mapMode != MM_TEXT || dc.rop2 != R2_COPYPEN || dc.stretchMode != COLORONCOLOR || dc.charExtra != 0 {
		t.Errorf("dc = mapMode %d rop2 %d stretchMode %d charExtra %d, want defaults 1/13/3/0", dc.mapMode, dc.rop2, dc.stretchMode, dc.charExtra)
	}
	if dc.textAlign != "left" || dc.verticalAlign != "baseline" || dc.textAlignMode != 0x18 {
		t.Errorf("align = (%q, %q, %#x), want (left, baseline, 0x18)", dc.textAlign, dc.verticalAlign, dc.textAlignMode)
	}
	if dc.wx != 0 || dc.wy != 0 || dc.wox != 0 || dc.woy != 0 || dc.ww != 2752 || dc.wh != 1664 {
		t.Errorf("window = (wx %d, wy %d, ww %d, wh %d, wox %d, woy %d), want (0,0,2752,1664,0,0)", dc.wx, dc.wy, dc.ww, dc.wh, dc.wox, dc.woy)
	}
	if dc.vx != 0 || dc.vy != 0 || dc.vw != 0 || dc.vh != 0 || dc.wsx != 1 || dc.wsy != 1 || dc.mx != 1 || dc.my != 1 {
		t.Errorf("viewport/ws/mapping unexpected: v(%d,%d,%d,%d) ws(%v,%v) m(%v,%v)", dc.vx, dc.vy, dc.vw, dc.vh, dc.wsx, dc.wsy, dc.mx, dc.my)
	}
	if dc.selectedBrush != -1 || dc.selectedPen != 0 || dc.selectedFont != 2 || dc.selectedPalette != -1 {
		t.Errorf("selected = (brush %d, pen %d, font %d, palette %d), want (-1,0,2,-1)", dc.selectedBrush, dc.selectedPen, dc.selectedFont, dc.selectedPalette)
	}
	if dc.palette != nil || dc.fillMode != TRANSPARENT || dc.polyfillmode != ALTERNATE || dc.textColor != "#000000" || dc.fillColor != (ColorRef{Red: 255, Green: 255, Blue: 255}) {
		t.Errorf("dc fill/text = palette %v fillMode %d polyfillmode %d textColor %q fillColor %+v", dc.palette, dc.fillMode, dc.polyfillmode, dc.textColor, dc.fillColor)
	}
	if dc.font.Height != 16 || dc.font.Width != 7 || dc.font.Weight != 700 || dc.font.Italic != 0 {
		t.Errorf("dc.font = h %d w %d weight %d italic %d, want 16/7/700/0", dc.font.Height, dc.font.Width, dc.font.Weight, dc.font.Italic)
	}
	if dc.brush != (LogBrush{BrushStyle: BS_NULL}) {
		t.Errorf("default brush changed: %+v", dc.brush)
	}
	if dc.pen != (Pen{Width: PointS{X: 16}}) {
		t.Errorf("dc.pen = %+v, want solid width 16", dc.pen)
	}
	if doc.scale != 1 || doc.dcStackIndex != 0 || len(doc.dcStack) != 0 {
		t.Errorf("scale=%v stackIndex=%d stackLen=%d, want 1/0/0", doc.scale, doc.dcStackIndex, len(doc.dcStack))
	}

	if len(doc.objects) != 3 {
		t.Fatalf("len(objects) = %d, want 3", len(doc.objects))
	}
	pen0, ok := doc.objects[0].(META_CREATEPENINDIRECT_Record)
	wantPen := Pen{Width: PointS{X: 16}}
	if !ok || pen0.Pen != wantPen {
		t.Errorf("objects[0] = %T %+v, want pen %+v", doc.objects[0], pen0.Pen, wantPen)
	}
	if doc.objects[1] != nil {
		t.Errorf("objects[1] = %T, want nil", doc.objects[1])
	}
	font2, ok := doc.objects[2].(META_CREATEFONTINDIRECT_Record)
	if !ok || font2.Font != dc.font {
		t.Errorf("objects[2] = %T %+v, want selected font record", doc.objects[2], font2.Font)
	}
	if !doc.p2ObjectSelected(0) || doc.p2ObjectSelected(1) || !doc.p2ObjectSelected(2) {
		t.Errorf("p2ObjectSelected(0..2) = %v %v %v, want true false true", doc.p2ObjectSelected(0), doc.p2ObjectSelected(1), doc.p2ObjectSelected(2))
	}

	dx, dy := doc.logicalToDevice(100, 100)
	p2Almost(t, dx, 100, "image4 logicalToDevice dx")
	p2Almost(t, dy, 100, "image4 logicalToDevice dy")
	p2Almost(t, doc.toAbsoluteX(100), 100, "image4 toAbsoluteX")
	p2Almost(t, doc.toAbsoluteY(100), 100, "image4 toAbsoluteY")
}
