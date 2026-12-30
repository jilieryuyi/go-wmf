package wmf

import (
	"bytes"
	"fmt"
	"image/color"
	"reflect"
	"strings"
	"testing"
)

// runP4Suite 覆盖 P4：区域几何运算、区域对象、剪裁（栅格/SVG/设备同步）、漫水填充与样本回归。
// 入口由 wmf_test.go 的 TestNewWMFTestdata 调用，避免新增顶层 Test* 影响覆盖清单。
func runP4Suite(t *testing.T) {
	t.Run("P4RegionMath", p4SuiteRegionMath)
	t.Run("P4RegionObjects", p4SuiteRegionObjects)
	t.Run("P4RegionPaint", p4SuiteRegionPaint)
	t.Run("P4RasterClip", p4SuiteRasterClip)
	t.Run("P4FloodFill", p4SuiteFloodFill)
	t.Run("P4SVGRegion", p4SuiteSVGRegion)
	t.Run("P4DeviceErrors", p4SuiteDeviceErrors)
}

// ---------------------------------------------------------------------------
// 记录构建器与断言辅助
// ---------------------------------------------------------------------------

// p4Scan 描述 CREATEREGION 中一个 Scan Object 的输入：top/bottom 为带范围，pairs 为成对的 left,right。
type p4Scan struct {
	top, bottom int16
	count       uint16
	count2      uint16
	xs          []int16
}

func p4ScanPairs(top, bottom int16, pairs ...int16) p4Scan {
	return p4Scan{top: top, bottom: bottom, count: uint16(len(pairs)), count2: uint16(len(pairs)), xs: pairs}
}

// p4RegionRaw 构造原始 Region Object 负载（不含 baseRecord），便于测试各类畸形输入。
func p4RegionRaw(objectType int16, scanCount int16, scans ...p4Scan) []byte {
	var b []byte
	b = append(b, p1U16(0)...)
	b = append(b, p1I16(objectType)...)
	b = append(b, p1U32(0)...)
	b = append(b, p1I16(0)...)
	b = append(b, p1I16(scanCount)...)
	b = append(b, p1I16(1)...)
	b = append(b, p1I16(0, 0, 0, 0)...)
	for _, sc := range scans {
		b = append(b, p1U16(sc.count)...)
		b = append(b, p1I16(sc.top, sc.bottom)...)
		b = append(b, p1I16(sc.xs...)...)
		b = append(b, p1U16(sc.count2)...)
	}
	return b
}

func p4RegionCreateRaw(raw []byte) []byte {
	return p1Rec(META_CREATEREGION, raw)
}

func p4RegionCreateScans(scans ...p4Scan) []byte {
	return p4RegionCreateRaw(p4RegionRaw(0x0006, int16(len(scans)), scans...))
}

// p4RingRegion 构造一个矩形外框并在其中挖去内洞的区域对象（要求洞严格位于外框内部）。
func p4RingRegion(left, top, right, bottom, holeLeft, holeTop, holeRight, holeBottom int16) []byte {
	return p4RegionCreateScans(
		p4ScanPairs(top, holeTop, left, right),
		p4ScanPairs(holeTop, holeBottom, left, holeLeft, holeRight, right),
		p4ScanPairs(holeBottom, bottom, left, right),
	)
}

// p4RegionCreateRec 生成单带单区间的区域对象。
func p4RegionCreateRec(left, top, right, bottom int16) []byte {
	return p4RegionCreateRaw(p4RegionRaw(0x0006, 1, p4ScanPairs(top, bottom, left, right)))
}

func p4FillRegionRec(region, brush uint16) []byte {
	return p1Rec(META_FILLREGION, p1U16(region, brush))
}

func p4FrameRegionRec(region, brush uint16, height, width int16) []byte {
	return p1Rec(META_FRAMEREGION, p1U16(region, brush), p1I16(height, width))
}

func p4InvertRegionRec(region uint16) []byte {
	return p1Rec(META_INVERTREGION, p1U16(region))
}

func p4PaintRegionRec(region uint16) []byte {
	return p1Rec(META_PAINTREGION, p1U16(region))
}

func p4SelectClipRegionRec(region uint16) []byte {
	return p1Rec(META_SELECTCLIPREGION, p1U16(region))
}

func p4OffsetClipRgnRec(yOffset, xOffset int16) []byte {
	return p1Rec(META_OFFSETCLIPRGN, p1I16(yOffset, xOffset))
}

func p4IntersectClipRectRec(left, top, right, bottom int16) []byte {
	return rec(META_INTERSECTCLIPRECT, bottom, right, top, left)
}

func p4ExcludeClipRectRec(left, top, right, bottom int16) []byte {
	return rec(META_EXCLUDECLIPRECT, bottom, right, top, left)
}

func p4FloodFillRec(c ColorRef, y, x int16) []byte {
	return p1Rec(META_FLOODFILL, p2ColorBytes(c), p1I16(y, x))
}

func p4ExtFloodFillRec(mode uint16, c ColorRef, y, x int16) []byte {
	return p1Rec(META_EXTFLOODFILL, p1U16(mode), p2ColorBytes(c), p1I16(y, x))
}

func p4Rects(r p4Region) [][4]float64 { return r.rects() }

func p4WantRects(t *testing.T, got p4Region, want ...[4]float64) {
	t.Helper()
	if want == nil {
		want = [][4]float64{}
	}
	if !reflect.DeepEqual(got.rects(), want) {
		t.Errorf("region rects = %v, want %v", got.rects(), want)
	}
}

func p4WantSpans(t *testing.T, got []p4Span, want ...p4Span) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("spans = %v, want %v", got, want)
		return
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("spans = %v, want %v", got, want)
			return
		}
	}
}

func p4Rect(x0, y0, x1, y1 float64) p4Region { return p4RectRegion(x0, y0, x1, y1) }

func p4DiagAt(t *testing.T, doc *WMF, records [][]byte, idx int, fn uint16, msg string) {
	t.Helper()
	offs := p2Offsets(records...)
	p1ExpectDiags(t, doc, p1RecDiag(offs[idx], idx, fn, msg))
}

// p4SolidDIB 生成自上而下存储的 24 位 DIB 像素数据（每行 4 字节对齐）。
func p4SolidDIB(w, h int, b, g, r byte) []byte {
	row := (w*3 + 3) &^ 3
	out := make([]byte, 0, row*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out = append(out, b, g, r)
		}
		for i := w * 3; i < row; i++ {
			out = append(out, 0)
		}
	}
	return out
}

// p4ClipRecordDevice 是同时实现 ClipDevice 的记录桩，用于验证 RenderBackend 的剪裁同步。
type p4ClipRecordDevice struct {
	*p3RecordDevice
	events   []string
	rectSets [][][4]float64
	clears   int
}

var _ ClipDevice = (*p4ClipRecordDevice)(nil)

func newP4ClipRecordDevice() *p4ClipRecordDevice {
	return &p4ClipRecordDevice{p3RecordDevice: &p3RecordDevice{}}
}

func (d *p4ClipRecordDevice) SetClipRects(rects [][4]float64) {
	d.rectSets = append(d.rectSets, append([][4]float64(nil), rects...))
	d.events = append(d.events, fmt.Sprintf("SetClipRects(%v)", rects))
}

func (d *p4ClipRecordDevice) ClearClip() {
	d.clears++
	d.events = append(d.events, "ClearClip()")
}

// p4HatchClipDevice 同时实现 ClipDevice 与 HatchFillDevice，记录填充与剪裁调用。
type p4HatchClipDevice struct {
	*p4ClipRecordDevice
	hatchCalls []string
}

var _ HatchFillDevice = (*p4HatchClipDevice)(nil)

func newP4HatchClipDevice() *p4HatchClipDevice {
	return &p4HatchClipDevice{p4ClipRecordDevice: newP4ClipRecordDevice()}
}

func (d *p4HatchClipDevice) SetHatchFill(hatch uint16, fg, bg color.RGBA, opaque bool) {
	d.hatchCalls = append(d.hatchCalls, fmt.Sprintf("SetHatchFill(%d %v %v %t)", hatch, fg, bg, opaque))
}

// ---------------------------------------------------------------------------
// P4RegionMath：区域表示与几何运算真值表
// ---------------------------------------------------------------------------

func p4SuiteRegionMath(t *testing.T) {
	t.Run("SortedUnique", func(t *testing.T) {
		if got := p4SortedUnique(nil); got != nil {
			t.Errorf("p4SortedUnique(nil) = %v, want nil", got)
		}
		if got := p4SortedUnique([]float64{}); got != nil {
			t.Errorf("p4SortedUnique(empty) = %v, want nil", got)
		}
		v := []float64{3, 1, 2, 1, 3, 2}
		got := p4SortedUnique(v)
		if !reflect.DeepEqual(got, []float64{1, 2, 3}) {
			t.Errorf("p4SortedUnique = %v, want [1 2 3]", got)
		}
		// 原地排序：入参底层数组被改写。
		if v[0] != 1 || v[5] != 3 {
			t.Errorf("p4SortedUnique did not sort in place: %v", v)
		}
	})

	t.Run("SpansEqual", func(t *testing.T) {
		a := []p4Span{{0, 1}, {2, 3}}
		if !p4SpansEqual(a, []p4Span{{0, 1}, {2, 3}}) {
			t.Error("equal spans reported unequal")
		}
		if p4SpansEqual(a, []p4Span{{0, 1}}) {
			t.Error("different length spans reported equal")
		}
		if p4SpansEqual(a, []p4Span{{0, 1}, {2, 4}}) {
			t.Error("different value spans reported equal")
		}
		if !p4SpansEqual(nil, []p4Span{}) {
			t.Error("nil and empty spans should be equal")
		}
	})

	t.Run("MergeSpans", func(t *testing.T) {
		if got := p4MergeSpans(nil); got != nil {
			t.Errorf("p4MergeSpans(nil) = %v, want nil", got)
		}
		if got := p4MergeSpans([]p4Span{}); got != nil {
			t.Errorf("p4MergeSpans(empty) = %v, want nil", got)
		}
		// 退化区间被丢弃，输入不被修改。
		in := []p4Span{{5, 5}, {7, 3}, {10, 12}}
		got := p4MergeSpans(in)
		p4WantSpans(t, got, p4Span{10, 12})
		if in[0] != (p4Span{5, 5}) || in[2] != (p4Span{10, 12}) {
			t.Errorf("p4MergeSpans modified its input: %v", in)
		}
		// 乱序、重叠、相邻与包含。
		got = p4MergeSpans([]p4Span{{8, 10}, {0, 3}, {3, 5}, {1, 2}, {6, 9}, {20, 21}})
		p4WantSpans(t, got, p4Span{0, 5}, p4Span{6, 10}, p4Span{20, 21})
		// 全部退化：返回空（长度为 0），不 panic。
		if got := p4MergeSpans([]p4Span{{1, 1}, {4, 2}}); len(got) != 0 {
			t.Errorf("merged all-degenerate = %v, want empty", got)
		}
	})

	t.Run("SpanSetOps", func(t *testing.T) {
		a := []p4Span{{0, 4}, {6, 10}}
		b := []p4Span{{2, 8}, {12, 14}}
		p4WantSpans(t, p4SpanUnion(a, b), p4Span{0, 10}, p4Span{12, 14})
		p4WantSpans(t, p4SpanIntersect(a, b), p4Span{2, 4}, p4Span{6, 8})
		// a\b: [0,4)\[2,8) = [0,2)；[6,10)\[2,8) = [8,10)
		p4WantSpans(t, p4SpanDifference(a, b), p4Span{0, 2}, p4Span{8, 10})
		// 被完全切除：结果为空切片（长度 0）。
		if got := p4SpanDifference([]p4Span{{2, 3}}, []p4Span{{0, 10}}); len(got) != 0 {
			t.Errorf("fully covered difference = %v, want empty", got)
		}
		// 空操作数。
		p4WantSpans(t, p4SpanUnion(nil, nil))
		p4WantSpans(t, p4SpanIntersect(a, nil))
		p4WantSpans(t, p4SpanDifference(a, nil), a...)
		// 相邻但不相交的半开区间不产生交集。
		p4WantSpans(t, p4SpanIntersect([]p4Span{{0, 5}}, []p4Span{{5, 10}}))
		// b 中的多段切分同一段 a。
		p4WantSpans(t, p4SpanDifference([]p4Span{{0, 20}}, []p4Span{{2, 4}, {6, 8}, {10, 30}}), p4Span{0, 2}, p4Span{4, 6}, p4Span{8, 10})
		// 相邻结果保持分离（合并在区域规范化时进行）。
		p4WantSpans(t, p4SpanDifference([]p4Span{{0, 10}}, []p4Span{{4, 6}}), p4Span{0, 4}, p4Span{6, 10})
	})

	t.Run("NormalizeBands", func(t *testing.T) {
		if r := p4NormalizeBands(nil); !r.isEmpty() {
			t.Errorf("normalize(nil) = %v, want empty", r)
		}
		if r := p4NormalizeBands([]p4Band{{y0: 5, y1: 5, spans: []p4Span{{0, 1}}}}); !r.isEmpty() {
			t.Errorf("normalize(degenerate band) = %v, want empty", r)
		}
		// 重叠带取并集并合并相邻同形带。
		r := p4NormalizeBands([]p4Band{
			{y0: 0, y1: 10, spans: []p4Span{{0, 5}}},
			{y0: 10, y1: 20, spans: []p4Span{{0, 5}}},
			{y0: 2, y1: 4, spans: []p4Span{{3, 8}}},
		})
		p4WantRects(t, r, [4]float64{0, 0, 5, 2}, [4]float64{0, 2, 8, 4}, [4]float64{0, 4, 5, 20})
		if len(r.bands) != 3 {
			t.Errorf("normalize produced %d bands, want 3: %+v", len(r.bands), r.bands)
		}
		// 相邻但形状不同不合并。
		r = p4NormalizeBands([]p4Band{
			{y0: 0, y1: 5, spans: []p4Span{{0, 5}}},
			{y0: 5, y1: 10, spans: []p4Span{{0, 6}}},
		})
		p4WantRects(t, r, [4]float64{0, 0, 5, 5}, [4]float64{0, 5, 6, 10})
		// 带内多个重叠/相邻区间被合并。
		r = p4NormalizeBands([]p4Band{{y0: 0, y1: 1, spans: []p4Span{{4, 6}, {0, 4}, {8, 9}}}})
		p4WantRects(t, r, [4]float64{0, 0, 6, 1}, [4]float64{8, 0, 9, 1})
	})

	t.Run("RectRegion", func(t *testing.T) {
		p4WantRects(t, p4Rect(10, 20, 30, 40), [4]float64{10, 20, 30, 40})
		if !p4Rect(10, 20, 10, 40).isEmpty() {
			t.Error("zero-width rect should be empty")
		}
		if !p4Rect(10, 20, 30, 20).isEmpty() {
			t.Error("zero-height rect should be empty")
		}
		if !p4Rect(10, 20, 5, 40).isEmpty() {
			t.Error("inverted rect should be empty")
		}
	})

	t.Run("UnionIntersectDifference", func(t *testing.T) {
		a := p4Rect(0, 0, 10, 10)
		b := p4Rect(5, 5, 15, 15)
		p4WantRects(t, a.union(b),
			[4]float64{0, 0, 10, 5},
			[4]float64{0, 5, 15, 10},
			[4]float64{5, 10, 15, 15},
		)
		p4WantRects(t, a.intersect(b), [4]float64{5, 5, 10, 10})
		p4WantRects(t, a.difference(b),
			[4]float64{0, 0, 10, 5},
			[4]float64{0, 5, 5, 10},
		)
		p4WantRects(t, b.difference(a),
			[4]float64{10, 5, 15, 10},
			[4]float64{5, 10, 15, 15},
		)
		// 不相交。
		c := p4Rect(100, 100, 110, 110)
		p4WantRects(t, a.intersect(c))
		p4WantRects(t, a.difference(c), [4]float64{0, 0, 10, 10})
		// 短路语义：空操作数。
		var empty p4Region
		p4WantRects(t, empty.union(a), [4]float64{0, 0, 10, 10})
		if got := a.union(empty); !reflect.DeepEqual(got.rects(), a.rects()) {
			t.Errorf("union with empty = %v", got.rects())
		}
		if !empty.intersect(a).isEmpty() || !a.intersect(empty).isEmpty() {
			t.Error("intersect with empty should be empty")
		}
		if !empty.difference(a).isEmpty() {
			t.Error("empty minus something should be empty")
		}
		if got := a.difference(empty); !reflect.DeepEqual(got.rects(), a.rects()) {
			t.Errorf("difference with empty = %v", got.rects())
		}
		// 相同区域。
		if !a.difference(a).isEmpty() {
			t.Errorf("a-a should be empty, got %v", a.difference(a).rects())
		}
		// 带洞：外框 0..20² 减去中心 5..15²。
		ring := p4Rect(0, 0, 20, 20).difference(p4Rect(5, 5, 15, 15))
		p4WantRects(t, ring,
			[4]float64{0, 0, 20, 5},
			[4]float64{0, 5, 5, 15},
			[4]float64{15, 5, 20, 15},
			[4]float64{0, 15, 20, 20},
		)
		// 并集恢复为完整矩形（相邻同形带合并为单带）。
		back := ring.union(p4Rect(5, 5, 15, 15))
		p4WantRects(t, back, [4]float64{0, 0, 20, 20})
		if len(back.bands) != 1 {
			t.Errorf("union should merge into a single band, got %d", len(back.bands))
		}
	})

	t.Run("LShapedUnionIntersectDifference", func(t *testing.T) {
		// L 形：(0..30)×(0..10) ∪ (0..10)×(10..30)
		l := p4Rect(0, 0, 30, 10).union(p4Rect(0, 10, 10, 30))
		p4WantRects(t, l, [4]float64{0, 0, 30, 10}, [4]float64{0, 10, 10, 30})
		if len(l.bands) != 2 {
			t.Fatalf("L shape bands = %d, want 2", len(l.bands))
		}
		// 与右上角方块相交为空。
		if !l.intersect(p4Rect(15, 15, 25, 25)).isEmpty() {
			t.Error("L shape should not intersect its empty corner")
		}
		// 与 (5..25)×(5..25) 的交集：横条部分 (5..25)×(5..10) 与竖条部分 (5..10)×(10..25)。
		p4WantRects(t, l.intersect(p4Rect(5, 5, 25, 25)), [4]float64{5, 5, 25, 10}, [4]float64{5, 10, 10, 25})
		// L 减去 (0..30)×(0..5)：下方横条 (0..30)×(5..10) 保留，竖条下半部 (0..10)×(10..30) 保留。
		p4WantRects(t, l.difference(p4Rect(0, 0, 30, 5)), [4]float64{0, 5, 30, 10}, [4]float64{0, 10, 10, 30})
		// L 减去右下角 (10..30)×(10..30) 不变。
		if !reflect.DeepEqual(l.difference(p4Rect(10, 10, 30, 30)).rects(), l.rects()) {
			t.Errorf("L minus its empty corner changed: %v", l.difference(p4Rect(10, 10, 30, 30)).rects())
		}
		// 移位、不相邻的带在 union 后按 y 排序。
		u := p4Rect(50, 50, 60, 60).union(p4Rect(0, 0, 10, 10))
		p4WantRects(t, u, [4]float64{0, 0, 10, 10}, [4]float64{50, 50, 60, 60})
	})

	t.Run("Offset", func(t *testing.T) {
		r := p4Rect(10, 20, 30, 40)
		if got := r.offset(0, 0); !reflect.DeepEqual(got.rects(), r.rects()) {
			t.Errorf("zero offset changed region: %v", got.rects())
		}
		p4WantRects(t, r.offset(5, -10), [4]float64{15, 10, 35, 30})
		if !(p4Region{}).offset(3, 4).isEmpty() {
			t.Error("offset of empty region should be empty")
		}
		// 多带形状整体平移后保持多带结构。
		l := p4Rect(0, 0, 30, 10).union(p4Rect(0, 10, 10, 30))
		p4WantRects(t, l.offset(100, 200), [4]float64{100, 200, 130, 210}, [4]float64{100, 210, 110, 230})
	})

	t.Run("Bounds", func(t *testing.T) {
		if _, _, _, _, ok := (p4Region{}).bounds(); ok {
			t.Error("empty region bounds should report ok=false")
		}
		r := p4Rect(10, 20, 30, 40)
		x0, y0, x1, y1, ok := r.bounds()
		if !ok || x0 != 10 || y0 != 20 || x1 != 30 || y1 != 40 {
			t.Errorf("bounds = (%v,%v,%v,%v,%v)", x0, y0, x1, y1, ok)
		}
		// 多带、多区间取极值：中间带向右伸出更远，末带向左伸出更远。
		m := p4NormalizeBands([]p4Band{
			{y0: 0, y1: 10, spans: []p4Span{{5, 15}}},
			{y0: 10, y1: 20, spans: []p4Span{{-10, 50}}},
			{y0: 20, y1: 30, spans: []p4Span{{-30, 20}, {60, 70}}},
		})
		x0, y0, x1, y1, ok = m.bounds()
		if !ok || x0 != -30 || y0 != 0 || x1 != 70 || y1 != 30 {
			t.Errorf("bounds = (%v,%v,%v,%v,%v), want (-30,0,70,30,true)", x0, y0, x1, y1, ok)
		}
	})

	t.Run("ContainsPoint", func(t *testing.T) {
		r := p4Rect(10, 20, 30, 40)
		cases := []struct {
			x, y float64
			want bool
		}{
			{10, 20, true},
			{29.999, 39.999, true},
			{20, 30, true},
			{30, 20, false},
			{10, 40, false},
			{30, 40, false},
			{9.999, 30, false},
			{20, 19.999, false},
			{20, 40.5, false},
			{0, 0, false},
			{100, 100, false},
		}
		for _, c := range cases {
			if got := r.containsPoint(c.x, c.y); got != c.want {
				t.Errorf("containsPoint(%v,%v) = %v, want %v", c.x, c.y, got, c.want)
			}
		}
		if (p4Region{}).containsPoint(0, 0) {
			t.Error("empty region should contain no point")
		}
		// 带洞形状：洞内与带间隙均为 false。
		ring := p4Rect(0, 0, 20, 20).difference(p4Rect(5, 5, 15, 15))
		for _, p := range [][2]float64{{0, 0}, {5, 4.9}, {4.9, 10}, {15, 10}, {19.9, 19.9}} {
			if !ring.containsPoint(p[0], p[1]) {
				t.Errorf("ring should contain (%v,%v)", p[0], p[1])
			}
		}
		// 洞的半开区间 [5,15)×[5,15) 之外的点属于环；左/上边界 x=5、y=5 仍属于环，右/下边界 15 不属于。
		for _, p := range [][2]float64{{5, 5}, {10, 10}, {14.9, 14.9}, {5, 14.99}} {
			if ring.containsPoint(p[0], p[1]) {
				t.Errorf("ring should not contain (%v,%v)", p[0], p[1])
			}
		}
		for _, p := range [][2]float64{{15, 5}, {5, 15}, {15, 10}, {10, 15}, {4.99, 5}} {
			if !ring.containsPoint(p[0], p[1]) {
				t.Errorf("ring should contain (%v,%v)", p[0], p[1])
			}
		}
		// 多个不相邻带：带之间的空隙不属于区域。
		two := p4Rect(0, 0, 10, 10).union(p4Rect(0, 20, 10, 30))
		if two.containsPoint(5, 15) || two.containsPoint(5, 10) {
			t.Error("gap between bands must not be contained")
		}
		if !two.containsPoint(5, 20) || !two.containsPoint(5, 9.99) {
			t.Error("points inside either band must be contained")
		}
	})

	t.Run("RectsAndSpanContains", func(t *testing.T) {
		empty := (p4Region{}).rects()
		if empty == nil || len(empty) != 0 {
			t.Errorf("empty region rects = %#v, want non-nil empty slice", empty)
		}
		ring := p4Rect(0, 0, 20, 20).difference(p4Rect(5, 5, 15, 15))
		p4WantRects(t, ring,
			[4]float64{0, 0, 20, 5},
			[4]float64{0, 5, 5, 15},
			[4]float64{15, 5, 20, 15},
			[4]float64{0, 15, 20, 20},
		)
		spans := []p4Span{{0, 5}, {10, 15}}
		if !p4SpansContainX(spans, 0) || !p4SpansContainX(spans, 4.9) || !p4SpansContainX(spans, 14.9) {
			t.Error("p4SpansContainX should include left-inclusive points")
		}
		if p4SpansContainX(spans, 5) || p4SpansContainX(spans, 7) || p4SpansContainX(spans, 15) || p4SpansContainX(nil, 0) {
			t.Error("p4SpansContainX should exclude right boundary and gaps")
		}
	})

	t.Run("SpansAt", func(t *testing.T) {
		r := p4Rect(0, 0, 10, 10).union(p4Rect(0, 20, 10, 30))
		p4WantSpans(t, r.spansAt(0), p4Span{0, 10})
		p4WantSpans(t, r.spansAt(10))
		p4WantSpans(t, r.spansAt(15))
		p4WantSpans(t, r.spansAt(30))
		p4WantSpans(t, r.spansAt(29.99), p4Span{0, 10})
	})

	t.Run("ErodeRegion", func(t *testing.T) {
		r := p4Rect(20, 20, 80, 80)
		p4WantRects(t, p4ErodeRegion(r, 4, 4), [4]float64{24, 24, 76, 76})
		p4WantRects(t, p4ErodeRegion(r, -4, -4), [4]float64{24, 24, 76, 76})
		p4WantRects(t, p4ErodeRegion(r, 4, 0), [4]float64{24, 20, 76, 80})
		p4WantRects(t, p4ErodeRegion(r, 0, 4), [4]float64{20, 24, 80, 76})
		p4WantRects(t, p4ErodeRegion(r, 0, 0), [4]float64{20, 20, 80, 80})
		// 内缩量达到或超过半宽时腐蚀为空。
		if !p4ErodeRegion(r, 30, 0).isEmpty() {
			t.Errorf("erode 30 horizontally should be empty, got %v", p4ErodeRegion(r, 30, 0).rects())
		}
		if !p4ErodeRegion(r, 0, 31).isEmpty() {
			t.Errorf("erode 31 vertically should be empty, got %v", p4ErodeRegion(r, 0, 31).rects())
		}
		if !p4ErodeRegion(p4Region{}, 1, 1).isEmpty() {
			t.Error("erode of empty region should be empty")
		}
		// L 形：水平内缩 2 后，上方横条的右端 30→28，竖条 (2..8)×(10..30) 保持对齐。
		l := p4Rect(0, 0, 30, 10).union(p4Rect(0, 10, 10, 30))
		p4WantRects(t, p4ErodeRegion(l, 2, 0), [4]float64{2, 0, 28, 10}, [4]float64{2, 10, 8, 30})
		// 双向内缩 2：横条 (2..28)×(2..8) 与竖条 (2..8)×(2..28) 在拐角处连成阶梯形。
		p4WantRects(t, p4ErodeRegion(l, 2, 2), [4]float64{2, 2, 28, 8}, [4]float64{2, 8, 8, 28})
	})

	t.Run("FrameRegion", func(t *testing.T) {
		r := p4Rect(20, 20, 80, 80)
		f := p4FrameRegion(r, 4, 4)
		p4WantRects(t, f,
			[4]float64{20, 20, 80, 24},
			[4]float64{20, 24, 24, 76},
			[4]float64{76, 24, 80, 76},
			[4]float64{20, 76, 80, 80},
		)
		// 负值与正值等价。
		p4WantRects(t, p4FrameRegion(r, -4, -4), f.rects()...)
		// 仅水平方向或仅垂直方向的边框。
		p4WantRects(t, p4FrameRegion(r, 0, 4), [4]float64{20, 20, 80, 24}, [4]float64{20, 76, 80, 80})
		p4WantRects(t, p4FrameRegion(r, 4, 0), [4]float64{20, 20, 24, 80}, [4]float64{76, 20, 80, 80})
		// 0 厚度为空；空区域为空。
		if !p4FrameRegion(r, 0, 0).isEmpty() {
			t.Error("zero-thickness frame should be empty")
		}
		if !p4FrameRegion(p4Region{}, 4, 4).isEmpty() {
			t.Error("frame of empty region should be empty")
		}
		// 厚度达到区域半宽时腐蚀为空，整个区域都成为边框。
		p4WantRects(t, p4FrameRegion(r, 40, 4), [4]float64{20, 20, 80, 80})
		// 边框是区域与腐蚀结果之差：边框面积 + 腐蚀面积 = 原面积。
		const eps = 1e-9
		for _, th := range [][2]float64{{4, 4}, {5, 7}, {0, 6}, {9, 0}} {
			frame := p4FrameRegion(r, th[0], th[1])
			eroded := p4ErodeRegion(r, th[0], th[1])
			if got, want := p4Area(frame)+p4Area(eroded), p4Area(r); !p2AlmostEqual(got, want) {
				t.Errorf("frame(%v)+eroded = %v, want %v", th, got, want)
			}
			if !(p4Area(frame) > 0) {
				t.Errorf("frame(%v) should have positive area", th)
			}
			if overlap := frame.intersect(eroded); !overlap.isEmpty() {
				t.Errorf("frame(%v) overlaps eroded interior: %v", th, overlap.rects())
			}
			if union := frame.union(eroded); !p2AlmostEqual(p4Area(union), p4Area(r)) || !(p4Area(frame)+p4Area(eroded)-p4Area(union) < eps) {
				t.Errorf("frame(%v) union eroded area = %v, want %v", th, p4Area(union), p4Area(r))
			}
			// 边框完全位于区域内部：逐带校验。
			for _, b := range frame.bands {
				for _, sp := range b.spans {
					mx, my := (sp.x0+sp.x1)/2, (b.y0+b.y1)/2
					if !r.containsPoint(mx, b.y0) || !r.containsPoint(mx, b.y1-1e-7) || !r.containsPoint(sp.x0, my) || !r.containsPoint(sp.x1-1e-7, my) {
						t.Errorf("frame(%v) band %v outside region", th, b)
					}
				}
			}
		}
	})

	t.Run("RegionToDevice", func(t *testing.T) {
		doc := p2Parse(t, p3Canvas())
		if got := p4RegionToDevice(nil, p4Rect(0, 0, 10, 10)); !got.isEmpty() {
			t.Errorf("nil document should map to empty: %v", got.rects())
		}
		if got := p4RegionToDevice(doc, p4Region{}); !got.isEmpty() {
			t.Errorf("empty region should map to empty: %v", got.rects())
		}
		// MM_TEXT 恒等。
		p4WantRects(t, p4RegionToDevice(doc, p4Rect(20, 20, 80, 80)), [4]float64{20, 20, 80, 80})
		// L 形转换后保持形状。
		l := p4Rect(0, 0, 30, 10).union(p4Rect(0, 10, 10, 30))
		p4WantRects(t, p4RegionToDevice(doc, l), [4]float64{0, 0, 30, 10}, [4]float64{0, 10, 10, 30})

		// MM_ANISOTROPIC：100x100 逻辑窗口映射到 200x200 视口（放大 2 倍）。
		aniso := p2Parse(t, p3Canvas(p2SetMapModeRec(MM_ANISOTROPIC), p2SetWindowExtRec(100, 100), p2SetViewportExtRec(200, 200)))
		p4WantRects(t, p4RegionToDevice(aniso, p4Rect(10, 20, 40, 50)), [4]float64{20, 40, 80, 100})
		// 负比例（翻转）时端点重新排序。
		flip := p2Parse(t, p3Canvas(p2SetMapModeRec(MM_ANISOTROPIC), p2SetWindowExtRec(100, 100), p2SetViewportExtRec(-200, -200)))
		p4WantRects(t, p4RegionToDevice(flip, p4Rect(10, 20, 40, 50)), [4]float64{-80, -100, -20, -40})

		// MM_LOMETRIC：y 轴向上，逻辑 y 增大时设备 y 减小。
		metric := p2Parse(t, p3Canvas(p2SetMapModeRec(MM_LOMETRIC)))
		got := p4RegionToDevice(metric, p4Rect(10, 20, 40, 50))
		want := [4]float64{metric.toAbsoluteX(10), metric.toAbsoluteY(50), metric.toAbsoluteX(40), metric.toAbsoluteY(20)}
		p4WantRects(t, got, want)
		if !(got.rects()[0][1] < got.rects()[0][3]) {
			t.Errorf("metric mapping should yield y0<y1, got %v", got.rects())
		}
		// 96 DPI 下 1 逻辑毫米 = 96/254 设备像素；y 轴向上。
		if !p2AlmostEqual(want[0], 10*96.0/254.0) || !p2AlmostEqual(want[3], -20*96.0/254.0) {
			t.Errorf("MM_LOMETRIC logical unit factor unexpected: %v", want)
		}

		// 窗口/视口原点偏移：SETWINDOWORG 与 SETVIEWPORTORG 共同平移设备坐标。
		org := p2Parse(t, p3Canvas(p2SetWindowOrgRec(10, 20), p2SetViewportOrgRec(30, 40)))
		p4WantRects(t, p4RegionToDevice(org, p4Rect(20, 10, 60, 30)), [4]float64{40, 30, 80, 50})
	})

	t.Run("LogicalRectAndCanvasBounds", func(t *testing.T) {
		doc := p2Parse(t, p3Canvas())
		p4WantRects(t, doc.p4LogicalRectToDevice(80, 80, 20, 20), [4]float64{20, 20, 80, 80})
		p4WantRects(t, doc.p4LogicalRectToDevice(10, 10, 10, 50))
		// 命令行默认设备（emptyDevice）没有画布：回退到逻辑窗口 [0,ww)x[0,wh)。
		p4WantRects(t, doc.p4CanvasBounds(), [4]float64{0, 0, 200, 200})
		// 栅格设备使用实际图像尺寸。
		dev := p3RasterLimited(t, 100, 100)
		doc = p2Parse(t, p3Canvas(), WithDevice(dev))
		p4WantRects(t, doc.p4CanvasBounds(), [4]float64{0, 0, 100, 100})
	})

	t.Run("RasterPaintBrushHelpers", func(t *testing.T) {
		dc := &wmfDc{fillMode: OPAQUE, fillColor: ColorRef{Blue: 255}}
		if _, ok := p4RasterPaintBrush(dc, LogBrush{BrushStyle: BS_NULL}); ok {
			t.Error("BS_NULL should not produce a paint")
		}
		paint, ok := p4RasterPaintBrush(dc, LogBrush{BrushStyle: BS_SOLID, ColorRef: p3RefRed})
		if !ok || paint.isHatch || paint.solid != p3Red {
			t.Errorf("solid brush paint = %+v, %v", paint, ok)
		}
		paint, ok = p4RasterPaintBrush(dc, LogBrush{BrushStyle: BS_HATCHED, ColorRef: p3RefRed, BrushHatch: HS_CROSS})
		if !ok || !paint.isHatch || paint.fg != p3Red || paint.bg != p3Blue || !paint.opaque || paint.hatch != HS_CROSS {
			t.Errorf("hatch brush paint = %+v, %v", paint, ok)
		}
		dc.fillMode = TRANSPARENT
		paint, _ = p4RasterPaintBrush(dc, LogBrush{BrushStyle: BS_HATCHED, ColorRef: p3RefRed, BrushHatch: HS_DIAGCROSS})
		if paint.opaque || paint.hatch != HS_DIAGCROSS {
			t.Errorf("transparent hatch paint = %+v", paint)
		}
		// 未支持的样式（PATTERN 等）退化为黑色，与 P3 的既有行为一致。
		paint, ok = p4RasterPaintBrush(dc, LogBrush{BrushStyle: BS_PATTERN, ColorRef: p3RefRed})
		if !ok || paint.isHatch || paint.solid != p3Black {
			t.Errorf("pattern brush fallback paint = %+v, %v", paint, ok)
		}
	})
}

// p4Area 返回区域的总面积（带与区间均互不相交）。
func p4Area(r p4Region) float64 {
	area := 0.0
	for _, b := range r.bands {
		for _, sp := range b.spans {
			area += (sp.x1 - sp.x0) * (b.y1 - b.y0)
		}
	}
	return area
}

var _ = bytes.MinRead

// p4CountInRect 统计半开像素矩形 [x0,x1)×[y0,y1) 内等于 want 的像素数。
func p4CountInRect(dev *RasterDevice, x0, y0, x1, y1 int, want color.RGBA) int {
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if p3At(dev, x, y) == want {
				n++
			}
		}
	}
	return n
}

// p4WantAllOutsideWhite 断言给定像素矩形之外全部为白（用于验证剪裁/区域没有泄漏）。
func p4WantAllOutsideWhite(t *testing.T, dev *RasterDevice, inside [][4]int, label string) {
	t.Helper()
	b := dev.img.Bounds()
	for _, rc := range inside {
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				if x >= rc[0] && x < rc[2] && y >= rc[1] && y < rc[3] {
					continue
				}
				if c := p3At(dev, x, y); c != p3White {
					t.Fatalf("%s: pixel(%d,%d) = %+v outside allowed rects, want white", label, x, y, c)
				}
			}
		}
	}
}

// ---------------------------------------------------------------------------
// P4RegionPaint：FILLREGION / FRAMEREGION / PAINTREGION / INVERTREGION 的栅格绘制
// ---------------------------------------------------------------------------

func p4SuiteRegionPaint(t *testing.T) {
	red := p2CreateBrushRec(BS_SOLID, p3RefRed, 0)
	reg := p4RegionCreateRec(20, 20, 80, 80)

	t.Run("FillRegionSolid", func(t *testing.T) {
		dev := p3Raster(t, red, reg, p4FillRegionRec(1, 0))
		if got := p3CountColor(dev, p3Red); got != 3600 {
			t.Errorf("red pixels = %d, want 3600", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-3600 {
			t.Errorf("white pixels = %d, want %d", got, 40000-3600)
		}
		for _, p := range [][2]int{{20, 20}, {79, 79}, {50, 20}, {20, 50}} {
			p3WantPixel(t, dev, p[0], p[1], p3Red, "inside region")
		}
		for _, p := range [][2]int{{19, 20}, {80, 20}, {20, 19}, {20, 80}, {0, 0}, {199, 199}} {
			p3WantPixel(t, dev, p[0], p[1], p3White, "outside region")
		}
	})

	t.Run("FillRegionExplicitBrushVersusPaintRegionDCCurrent", func(t *testing.T) {
		// 槽 0 红画刷创建后成为 DC 当前画刷；槽 1 蓝画刷同样成为 DC 当前画刷；FILLREGION 用显式槽 0。
		blue := p2CreateBrushRec(BS_SOLID, p3RefBlue, 0)
		dev := p3Raster(t, red, blue, p4RegionCreateRec(20, 20, 80, 80), p4FillRegionRec(2, 0))
		if got := p3CountColor(dev, p3Red); got != 3600 {
			t.Errorf("FILLREGION explicit red brush: red = %d, want 3600", got)
		}
		if got := p3CountColor(dev, p3Blue); got != 0 {
			t.Errorf("FILLREGION must not use DC brush: blue = %d", got)
		}
		// PAINTREGION 使用 DC 当前画刷（槽 1 蓝）。
		dev = p3Raster(t, red, blue, p4RegionCreateRec(20, 20, 80, 80), p4PaintRegionRec(2))
		if got := p3CountColor(dev, p3Blue); got != 3600 {
			t.Errorf("PAINTREGION DC blue brush: blue = %d, want 3600", got)
		}
		if got := p3CountColor(dev, p3Red); got != 0 {
			t.Errorf("PAINTREGION must not use explicit red: red = %d", got)
		}
		// SELECTOBJECT 切回槽 0：DC 当前恢复为红。
		dev = p3Raster(t, red, blue, p4RegionCreateRec(20, 20, 80, 80), p2SelectObjectRec(0), p4PaintRegionRec(2))
		if got := p3CountColor(dev, p3Red); got != 3600 {
			t.Errorf("PAINTREGION after SELECTOBJECT(0): red = %d, want 3600", got)
		}
	})

	t.Run("FillRegionNullAndEmptyAreNoOps", func(t *testing.T) {
		dev := p3Raster(t, p2CreateBrushRec(BS_NULL, p3RefBlack, 0), reg, p4FillRegionRec(1, 0))
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("BS_NULL brush fill must leave canvas untouched")
		}
		dev = p3Raster(t, red, p4RegionCreateScans(), p4FillRegionRec(1, 0))
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("empty region fill must leave canvas untouched")
		}
		// 默认 DC 画刷为 BS_NULL：PAINTREGION 在无画刷时为 no-op。
		dev = p3Raster(t, reg, p4PaintRegionRec(0))
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("PAINTREGION with DC default BS_NULL brush must be a no-op")
		}
	})

	t.Run("FillRegionHatchCrossOpaqueAndTransparent", func(t *testing.T) {
		hatch := p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS)
		dev := p3Raster(t, p2SetBkColorRec(p3RefBlue), hatch, reg, p4FillRegionRec(1, 0))
		if got := p3CountColor(dev, p3Red); got != 791 {
			t.Errorf("hatch cross foreground pixels = %d, want 791", got)
		}
		if got := p3CountColor(dev, p3Blue); got != 2809 {
			t.Errorf("hatch cross background pixels = %d, want 2809", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-3600 {
			t.Errorf("hatch fill outside region = %d, want %d", got, 40000-3600)
		}
		// CROSS 以设备原点为锚，8×8 块内 fx==0 或 fy==0 命中：区域内命中点如 (24,20)、(20,24)，未命中点如 (20,20)、(21,20)。
		p3WantPixel(t, dev, 24, 20, p3Red, "hatch cross vertical hit")
		p3WantPixel(t, dev, 20, 24, p3Red, "hatch cross horizontal hit")
		p3WantPixel(t, dev, 20, 20, p3Blue, "hatch cross miss gets opaque background")
		p3WantPixel(t, dev, 21, 20, p3Blue, "hatch cross miss gets opaque background")
		p3WantPixel(t, dev, 20, 19, p3White, "hatch outside region untouched")

		// 默认背景色为黑。
		dev = p3Raster(t, hatch, reg, p4FillRegionRec(1, 0))
		if got := p3CountColor(dev, p3Black); got != 2809 {
			t.Errorf("hatch default opaque background black = %d, want 2809", got)
		}
		// TRANSPARENT：未命中保持原白。
		dev = p3Raster(t, p2SetBkModeRec(TRANSPARENT), p2SetBkColorRec(p3RefBlue), hatch, reg, p4FillRegionRec(1, 0))
		if got := p3CountColor(dev, p3Red); got != 791 {
			t.Errorf("transparent hatch foreground = %d, want 791", got)
		}
		if got := p3CountColor(dev, p3Blue); got != 0 {
			t.Errorf("transparent hatch must not paint background: blue = %d", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-791 {
			t.Errorf("transparent hatch white = %d, want %d", got, 40000-791)
		}
		p3WantPixel(t, dev, 21, 20, p3White, "transparent hatch miss keeps canvas")
		p3WantPixel(t, dev, 24, 20, p3Red, "transparent hatch hit")
	})

	t.Run("FillRegionMultiBandHole", func(t *testing.T) {
		hole := p4RegionCreateScans(
			p4ScanPairs(0, 30, 0, 100),
			p4ScanPairs(30, 70, 0, 30, 70, 100),
			p4ScanPairs(70, 100, 0, 100),
		)
		dev := p3Raster(t, red, hole, p4FillRegionRec(1, 0))
		if got := p3CountColor(dev, p3Red); got != 8400 {
			t.Errorf("hole region fill red = %d, want 8400", got)
		}
		p3WantPixel(t, dev, 50, 50, p3White, "hole untouched")
		p3WantPixel(t, dev, 15, 50, p3Red, "left bar filled")
		p3WantPixel(t, dev, 85, 50, p3Red, "right bar filled")
		p3WantPixel(t, dev, 50, 10, p3Red, "top band filled")
		p3WantPixel(t, dev, 50, 90, p3Red, "bottom band filled")
		p3WantPixel(t, dev, 30, 50, p3White, "hole left edge")
		p3WantPixel(t, dev, 69, 50, p3White, "hole right edge")
		p3WantPixel(t, dev, 70, 50, p3Red, "right bar inner edge")
	})

	t.Run("FillRegionScaledCanvas", func(t *testing.T) {
		dev := p3RasterLimited(t, 100, 100, red, reg, p4FillRegionRec(1, 0))
		if got := p3CountColor(dev, p3Red); got != 900 {
			t.Errorf("scaled red pixels = %d, want 900", got)
		}
		p3WantPixel(t, dev, 10, 10, p3Red, "scaled inside")
		p3WantPixel(t, dev, 39, 39, p3Red, "scaled inside")
		p3WantPixel(t, dev, 9, 10, p3White, "scaled outside")
		p3WantPixel(t, dev, 40, 10, p3White, "scaled outside")
	})

	t.Run("FrameRegionThicknessAndNegatives", func(t *testing.T) {
		dev := p3Raster(t, red, reg, p4FrameRegionRec(1, 0, 4, 4))
		if got := p3CountColor(dev, p3Red); got != 896 {
			t.Errorf("frame 4x4 red = %d, want 896", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-896 {
			t.Errorf("frame white = %d, want %d", got, 40000-896)
		}
		for _, p := range [][2]int{{20, 20}, {23, 20}, {50, 20}, {79, 20}, {23, 24}, {20, 50}, {23, 75}, {76, 24}, {79, 50}, {76, 75}, {23, 79}, {50, 79}, {76, 79}, {24, 23}, {47, 76}} {
			p3WantPixel(t, dev, p[0], p[1], p3Red, "frame ring")
		}
		for _, p := range [][2]int{{24, 24}, {75, 24}, {24, 50}, {75, 50}, {24, 75}, {75, 75}, {19, 20}, {20, 19}, {80, 20}, {20, 80}} {
			p3WantPixel(t, dev, p[0], p[1], p3White, "frame interior/outside")
		}

		// 负值取绝对值，结果与正值一致。
		dev = p3Raster(t, red, reg, p4FrameRegionRec(1, 0, -4, -4))
		if got := p3CountColor(dev, p3Red); got != 896 {
			t.Errorf("negative frame red = %d, want 896", got)
		}
		p3WantPixel(t, dev, 20, 20, p3Red, "negative frame top-left")
		p3WantPixel(t, dev, 24, 24, p3White, "negative frame interior")

		// Height=0 仅左右竖条：2×4×60 = 480。
		dev = p3Raster(t, red, reg, p4FrameRegionRec(1, 0, 0, 4))
		if got := p3CountColor(dev, p3Red); got != 480 {
			t.Errorf("vertical-only frame red = %d, want 480", got)
		}
		p3WantPixel(t, dev, 22, 50, p3Red, "left bar")
		p3WantPixel(t, dev, 78, 50, p3Red, "right bar")
		p3WantPixel(t, dev, 50, 20, p3White, "no top bar")
		p3WantPixel(t, dev, 50, 79, p3White, "no bottom bar")

		// Width=0 仅上下横条：2×4×60 = 480。
		dev = p3Raster(t, red, reg, p4FrameRegionRec(1, 0, 4, 0))
		if got := p3CountColor(dev, p3Red); got != 480 {
			t.Errorf("horizontal-only frame red = %d, want 480", got)
		}
		p3WantPixel(t, dev, 50, 22, p3Red, "top bar")
		p3WantPixel(t, dev, 50, 78, p3Red, "bottom bar")
		p3WantPixel(t, dev, 20, 50, p3White, "no left bar")
		p3WantPixel(t, dev, 79, 50, p3White, "no right bar")

		// Height=Width=0：空边框 no-op。
		dev = p3Raster(t, red, reg, p4FrameRegionRec(1, 0, 0, 0))
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("zero-thickness frame must be a no-op")
		}

		// 边框比区域一半还厚：整个区域都是边框。
		dev = p3Raster(t, red, reg, p4FrameRegionRec(1, 0, 30, 30))
		if got := p3CountColor(dev, p3Red); got != 3600 {
			t.Errorf("thick frame red = %d, want whole region 3600", got)
		}

		// 显式 brush（槽 0 红）而非 DC 当前蓝（槽 1）。
		blue := p2CreateBrushRec(BS_SOLID, p3RefBlue, 0)
		dev = p3Raster(t, red, blue, reg, p4FrameRegionRec(2, 0, 4, 4))
		if got := p3CountColor(dev, p3Red); got != 896 {
			t.Errorf("frame explicit red = %d, want 896", got)
		}
		if got := p3CountColor(dev, p3Blue); got != 0 {
			t.Errorf("frame must not use DC blue brush: blue = %d", got)
		}

		// BS_NULL 画笔：no-op。
		dev = p3Raster(t, p2CreateBrushRec(BS_NULL, p3RefBlack, 0), reg, p4FrameRegionRec(1, 0, 4, 4))
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("BS_NULL frame must be a no-op")
		}
	})

	t.Run("InvertRegionColorsAndAlpha", func(t *testing.T) {
		// 红区反转：红 -> 青，外部保持红色。
		dev := p3Raster(t, red, p4RegionCreateRec(0, 0, 100, 100), p4FillRegionRec(1, 0), p4RegionCreateRec(20, 20, 80, 80), p4InvertRegionRec(2))
		p3WantPixel(t, dev, 50, 50, color.RGBA{R: 0, G: 255, B: 255, A: 255}, "red inverts to cyan")
		p3WantPixel(t, dev, 10, 10, p3Red, "outside region unchanged red")
		p3WantPixel(t, dev, 100, 50, p3White, "outside filled block stays white")

		// 蓝色 -> 黄色。
		dev = p3Raster(t, p2CreateBrushRec(BS_SOLID, p3RefBlue, 0), p4RegionCreateRec(0, 0, 100, 100), p4FillRegionRec(1, 0), p4RegionCreateRec(20, 20, 80, 80), p4InvertRegionRec(2))
		p3WantPixel(t, dev, 50, 50, color.RGBA{R: 255, G: 255, B: 0, A: 255}, "blue inverts to yellow")

		// 黑块反转 -> 白（与白底融合），区域外保持白。
		dev = p3Raster(t, p2CreateBrushRec(BS_SOLID, p3RefBlack, 0), p4RegionCreateRec(20, 20, 80, 80), p4FillRegionRec(1, 0), p4InvertRegionRec(1))
		if got := p3CountColor(dev, p3Black); got != 0 {
			t.Errorf("black pixels after inversion = %d, want 0", got)
		}
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("inverted black block on white should yield all white")
		}

		// 白底变黑：反转整个画布。
		dev = p3Raster(t, p4RegionCreateRec(0, 0, 200, 200), p4InvertRegionRec(0))
		if !p3AllPixelsAre(dev, p3Black) {
			t.Error("inverting white canvas must yield all black")
		}
		// 再反转一次恢复原状（对合性）。
		dev = p3Raster(t, p4RegionCreateRec(0, 0, 200, 200), p4InvertRegionRec(0), p4InvertRegionRec(0))
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("double inversion must restore white canvas")
		}
	})

	t.Run("InvertRegionAlphaPreserved", func(t *testing.T) {
		// 文档解析完成后预置半透明像素，再通过文档的映射直接调用 invertRegion。
		dev := NewRasterDevice(720, 720)
		doc := p2Parse(t, p3Canvas(p4RegionCreateRec(20, 20, 80, 80)), WithDevice(dev))
		semi := color.RGBA{R: 10, G: 200, B: 100, A: 128}
		dev.img.SetRGBA(50, 50, semi)
		dev.img.SetRGBA(10, 10, semi)
		region := doc.objects[0].(META_CREATEREGION_Record).Region
		dev.invertRegion(doc, region)
		p3WantPixel(t, dev, 50, 50, color.RGBA{R: 245, G: 55, B: 155, A: 128}, "semi-transparent region pixel keeps alpha")
		p3WantPixel(t, dev, 10, 10, semi, "semi-transparent outside region unchanged")
	})

	t.Run("InvertRegionIgnoresBrushAndRespectsClip", func(t *testing.T) {
		paint := color.RGBA{R: 0, G: 255, B: 255, A: 255}
		// INVERTREGION 不依赖 DC 当前画刷；显式 FILLREGION 使用的画刷不会影响反转。
		dev := p3Raster(t, red, p4RegionCreateRec(0, 0, 200, 200), p4FillRegionRec(1, 0), p4RegionCreateRec(20, 20, 80, 80), p4InvertRegionRec(2))
		if got := p3CountColor(dev, paint); got != 3600 {
			t.Errorf("inverted region cyan = %d, want 3600", got)
		}
		if got := p3CountColor(dev, p3Red); got != 40000-3600 {
			t.Errorf("red pixels = %d, want %d", got, 40000-3600)
		}
		if got := p3CountColor(dev, p3White); got != 0 {
			t.Errorf("white pixels = %d, want 0", got)
		}
		// 带洞区域反转只影响区域本身。
		hole := p4RegionCreateScans(p4ScanPairs(0, 30, 0, 100), p4ScanPairs(30, 70, 0, 30, 70, 100), p4ScanPairs(70, 100, 0, 100))
		dev = p3Raster(t, red, p4RegionCreateRec(0, 0, 200, 200), p4FillRegionRec(1, 0), hole, p4InvertRegionRec(2))
		if got := p3CountColor(dev, paint); got != 8400 {
			t.Errorf("inverted hole region cyan = %d, want 8400", got)
		}
		if got := p3CountColor(dev, p3Red); got != 40000-8400 {
			t.Errorf("red pixels = %d, want %d", got, 40000-8400)
		}
		if got := p3CountColor(dev, p3White); got != 0 {
			t.Errorf("white pixels = %d, want 0", got)
		}
		p3WantPixel(t, dev, 50, 50, p3Red, "hole stays red")
		p3WantPixel(t, dev, 15, 50, paint, "left bar inverted")
	})

	t.Run("PaintRegionUsesDCCurrentHatch", func(t *testing.T) {
		hatch := p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS)
		dev := p3Raster(t, p2SetBkColorRec(p3RefBlue), hatch, reg, p4PaintRegionRec(1))
		if got := p3CountColor(dev, p3Red); got != 791 {
			t.Errorf("PAINTREGION hatch red = %d, want 791", got)
		}
		if got := p3CountColor(dev, p3Blue); got != 2809 {
			t.Errorf("PAINTREGION hatch blue = %d, want 2809", got)
		}
	})
}

// ---------------------------------------------------------------------------
// P4RegionObjects：CREATEREGION / SELECTCLIPREGION / 对象表与 DC 栈
// ---------------------------------------------------------------------------

func p4SuiteRegionObjects(t *testing.T) {
	t.Run("CreateRegionStoredInObjectTable", func(t *testing.T) {
		s := p1Spec(p2SetWindowExtRec(200, 200), p4RegionCreateRec(20, 20, 80, 80))
		s.maxRecord = 4096
		doc := p2MustParse(t, s)
		obj, ok := doc.objects[0].(META_CREATEREGION_Record)
		if !ok {
			t.Fatalf("objects[0] = %T, want META_CREATEREGION_Record", doc.objects[0])
		}
		p4WantRects(t, obj.Region, [4]float64{20, 20, 80, 80})
		if len(obj.Region.bands) != 1 || len(obj.Region.bands[0].spans) != 1 {
			t.Errorf("region should normalize to a single band/span: %+v", obj.Region.bands)
		}
		// 创建区域不会自动把它设为剪裁区域或选中区域。
		if doc.dc.clip != nil || doc.dc.selectedRegion != -1 {
			t.Errorf("clip=%v selectedRegion=%d, want nil/-1", doc.dc.clip, doc.dc.selectedRegion)
		}
		if len(doc.Diagnostics()) != 0 {
			t.Errorf("unexpected diagnostics: %+v", doc.Diagnostics())
		}
	})

	t.Run("CreateRegionMultiBandAndScans", func(t *testing.T) {
		// 回字形：外框 (10..90)² 减去 (30..70)²；用 4 个扫描带描述。
		rec := p4RegionCreateScans(
			p4ScanPairs(10, 30, 10, 90),
			p4ScanPairs(30, 70, 10, 30, 70, 90),
			p4ScanPairs(70, 90, 10, 90),
		)
		s := p1Spec(p2SetWindowExtRec(200, 200), rec)
		s.maxRecord = 4096
		doc := p2MustParse(t, s)
		obj := doc.objects[0].(META_CREATEREGION_Record)
		p4WantRects(t, obj.Region,
			[4]float64{10, 10, 90, 30},
			[4]float64{10, 30, 30, 70},
			[4]float64{70, 30, 90, 70},
			[4]float64{10, 70, 90, 90},
		)
	})

	t.Run("CreateRegionNormalizesOverlappingScans", func(t *testing.T) {
		// 重叠扫描带取并集；相邻同形带合并；Bottom<=Top 与 right<=left 的输入被忽略。
		rec := p4RegionCreateScans(
			p4ScanPairs(0, 10, 0, 20),
			p4ScanPairs(5, 15, 10, 30),
			p4ScanPairs(15, 20, 0, 20),
			p4ScanPairs(30, 30, 0, 50),
			p4ScanPairs(40, 50, 50, 50, 80, 60),
		)
		s := p1Spec(p2SetWindowExtRec(200, 200), rec)
		s.maxRecord = 4096
		doc := p2MustParse(t, s)
		obj := doc.objects[0].(META_CREATEREGION_Record)
		// (0..10) 与 (5..15) 重叠于 5..10，而 10..15 仅由第二条扫描覆盖，因此 (10..15) 带只保留 (10..30)。
		p4WantRects(t, obj.Region,
			[4]float64{0, 0, 20, 5},
			[4]float64{0, 5, 30, 10},
			[4]float64{10, 10, 30, 15},
			[4]float64{0, 15, 20, 20},
		)
	})

	t.Run("CreateRegionEmptyAndMalformedObject", func(t *testing.T) {
		scripts := []struct {
			name string
			raw  []byte
		}{
			{"EmptyScanList", p4RegionRaw(0x0006, 0)},
			{"OnlyDegenerateScans", p4RegionRaw(0x0006, 2,
				p4ScanPairs(30, 30, 0, 50),
				p4ScanPairs(40, 50, 10, 10, 60, 60),
			)},
		}
		for _, sc := range scripts {
			t.Run(sc.name, func(t *testing.T) {
				s := p1Spec(p2SetWindowExtRec(200, 200), p4RegionCreateRaw(sc.raw))
				s.maxRecord = 4096
				doc := p2MustParse(t, s)
				obj, ok := doc.objects[0].(META_CREATEREGION_Record)
				if !ok {
					t.Fatalf("objects[0] = %T, want region object even when empty", doc.objects[0])
				}
				if !obj.Region.isEmpty() {
					t.Errorf("region = %v, want empty", obj.Region.rects())
				}
				// 先建一个画刷占据槽位 0，使空区域落在槽位 1 并可被 SELECTCLIPREGION 选中。
				// 空区域选中后仍安装非 nil 的空剪裁：任何绘制都不可见。
				doc = p2Parse(t, p3Canvas(p2CreateBrushRec(BS_SOLID, p3RefRed, 0), p4RegionCreateRaw(sc.raw), p4SelectClipRegionRec(1)))
				if doc.dc.clip == nil {
					t.Fatal("selected empty region should still install a clip")
				}
				if !doc.dc.clip.isEmpty() {
					t.Errorf("clip = %v, want empty region", doc.dc.clip.rects())
				}
				if doc.dc.selectedRegion != 1 {
					t.Errorf("selectedRegion = %d, want 1", doc.dc.selectedRegion)
				}
			})
		}
	})

	t.Run("CreateRegionRejectsInvalidObjectType", func(t *testing.T) {
		s := p1Spec(p4RegionCreateRaw(p4RegionRaw(5, 0)))
		s.maxRecord = 4096
		p2SoftAt(t, s, nil, 0, "META_CREATEREGION invalid region object type 5")
	})

	t.Run("CreateRegionRejectsNegativeScanCount", func(t *testing.T) {
		s := p1Spec(p4RegionCreateRaw(p4RegionRaw(0x0006, -1)))
		s.maxRecord = 4096
		p2SoftAt(t, s, nil, 0, "META_CREATEREGION negative scan count -1")
	})

	t.Run("CreateRegionScanHeaderExceedsPayload", func(t *testing.T) {
		// 声明 1 个扫描，但区域头之后没有任何扫描数据。
		s := p1Spec(p4RegionCreateRaw(p4RegionRaw(0x0006, 1)))
		s.maxRecord = 4096
		p2SoftAt(t, s, nil, 0, "META_CREATEREGION scan 0 header exceeds record payload")
		// 第二个扫描缺少头部：第一个扫描合法读完后剩余不足 8 字节。
		raw := p4RegionRaw(0x0006, 2, p4ScanPairs(0, 10, 0, 20))
		raw = append(raw, p1U16(2)...)
		s = p1Spec(p4RegionCreateRaw(raw))
		s.maxRecord = 4096
		p2SoftAt(t, s, nil, 0, "META_CREATEREGION scan 1 header exceeds record payload")
	})

	t.Run("CreateRegionRejectsOddScanlineCount", func(t *testing.T) {
		raw := p4RegionRaw(0x0006, 1, p4Scan{top: 0, bottom: 10, count: 1, count2: 1, xs: []int16{0}})
		s := p1Spec(p4RegionCreateRaw(raw))
		s.maxRecord = 4096
		p2SoftAt(t, s, nil, 0, "META_CREATEREGION scan 0 has odd scanline count 1")
	})

	t.Run("CreateRegionEnforcesMaxPoints", func(t *testing.T) {
		s := p1Spec(p4RegionCreateRaw(p4RegionRaw(0x0006, 1, p4ScanPairs(0, 10, 0, 5, 10, 15, 20, 25))))
		s.maxRecord = 4096
		p2SoftAt(t, s, []Option{WithLimits(Limits{MaxPoints: 2})}, 0, "META_CREATEREGION scanline coordinates exceed limit 2")
		// 上限恰好等于坐标总数时允许。
		s = p1Spec(p4RegionCreateRaw(p4RegionRaw(0x0006, 1, p4ScanPairs(0, 10, 0, 5, 10, 15))))
		s.maxRecord = 4096
		doc := p2MustParse(t, s, WithLimits(Limits{MaxPoints: 4}))
		obj := doc.objects[0].(META_CREATEREGION_Record)
		p4WantRects(t, obj.Region, [4]float64{0, 0, 5, 10}, [4]float64{10, 0, 15, 10})
		// 跨扫描累计坐标数也受限：每个扫描各 2 个，共 4 个 > 上限 3。
		raw := p4RegionRaw(0x0006, 2, p4ScanPairs(0, 10, 0, 5), p4ScanPairs(10, 20, 0, 5))
		s = p1Spec(p4RegionCreateRaw(raw))
		s.maxRecord = 4096
		p2SoftAt(t, s, []Option{WithLimits(Limits{MaxPoints: 3})}, 0, "META_CREATEREGION scanline coordinates exceed limit 3")
	})

	t.Run("CreateRegionScanExceedsPayload", func(t *testing.T) {
		// 头部剩余量满足 >=8，Count=4 为偶数且未超上限，但坐标+Count2 需要 10 字节而只提供 6 字节。
		raw := p4RegionRaw(0x0006, 1, p4Scan{top: 0, bottom: 10, count: 4, count2: 4, xs: []int16{1, 2}})
		s := p1Spec(p4RegionCreateRaw(raw))
		s.maxRecord = 4096
		p2SoftAt(t, s, nil, 0, "META_CREATEREGION scan 0 exceeds record payload")
	})

	t.Run("CreateRegionCount2Mismatch", func(t *testing.T) {
		raw := p4RegionRaw(0x0006, 1, p4Scan{top: 0, bottom: 10, count: 2, count2: 4, xs: []int16{0, 20}})
		s := p1Spec(p4RegionCreateRaw(raw))
		s.maxRecord = 4096
		p2SoftAt(t, s, nil, 0, "META_CREATEREGION scan 0 Count2 4 does not match Count 2")
	})

	// CREATEREGION 解析器直接读取底层 reader，不按记录负载长度设限：负载截断时会借读下一条
	// 记录的字节，随后由 parseRecords 的后置边界检查（软错误）或 reader 的 io 错误（硬错误）兜底。
	t.Run("CreateRegionTruncatedPayload", func(t *testing.T) {
		buildDoc := func(payload []byte) ([]byte, int64) {
			recs := [][]byte{p4RegionCreateRaw(payload), p2SetWindowExtRec(300, 300)}
			s := p1Spec(recs...)
			s.maxRecord = 4096
			return s.build(), p2Offsets(recs...)[0]
		}
		t.Run("OnlyBaseRecord", func(t *testing.T) {
			// 没有任何负载：读完 22 字节对象头需要借读下一条记录的 14 字节负载与 6 字节 EOF 记录，
			// 仍差 2 字节命中 EOF，返回 io 错误（两种模式都是硬错误）。
			data, off := buildDoc(nil)
			p1CheckHardRecord(t, data, nil, off, 0, META_CREATEREGION, "unexpected EOF")
		})
		t.Run("ShortHeader", func(t *testing.T) {
			// 仅 20 字节头部：不足的 2 字节取自下一条记录，ScanCount 被读成 1，随后扫描头不足
			// 记录内剩余字节（其实是借读的下一条记录字节）；最终由后置检查报告越界 2 字节。
			data, off := buildDoc(p4RegionRaw(0x0006, 0)[:20])
			p1CheckSoftRecord(t, data, nil, off, 0, META_CREATEREGION, "parser read 2 bytes past record boundary")
		})
		t.Run("TruncatedHeaderStopsAtEOF", func(t *testing.T) {
			// 作为文档唯一记录（其后只有自动追加的 EOF 记录）：16 字节头部读完 22 字节对象头需要
			// 借读 EOF 记录的 6 字节；ScanCount=0，解析正常返回，由后置检查报告越界 6 字节。
			recs := [][]byte{p4RegionCreateRaw(p4RegionRaw(0x0006, 0)[:16])}
			s := p1Spec(recs...)
			s.maxRecord = 4096
			p1CheckSoftRecord(t, s.build(), nil, p2Offsets(recs...)[0], 0, META_CREATEREGION, "parser read 6 bytes past record boundary")
		})
		t.Run("TooShortEvenWithTrailingEOF", func(t *testing.T) {
			// 文档唯一记录的头部只剩 8 或 12 字节时，加尾部 EOF 记录也不足 22 字节对象头，
			// reader 返回 io 错误，两种模式都是硬错误。
			for _, trunc := range []int{8, 12} {
				recs := [][]byte{p4RegionCreateRaw(p4RegionRaw(0x0006, 0)[:trunc])}
				s := p1Spec(recs...)
				s.maxRecord = 4096
				p1CheckHardRecord(t, s.build(), nil, p2Offsets(recs...)[0], 0, META_CREATEREGION, "unexpected EOF")
			}
		})
	})

	t.Run("CreateRegionSoftErrorDoesNotAllocateObject", func(t *testing.T) {
		// 第一个区域畸形（不占槽、不报致命错），第二个区域合法，应占据槽位 0，画刷随后占槽位 1。
		s := p1Spec(
			p2SetWindowExtRec(200, 200),
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p4RegionCreateRaw(p4RegionRaw(5, 0)),
			p4RegionCreateRec(20, 20, 80, 80),
			p4SelectClipRegionRec(1),
		)
		s.maxRecord = 4096
		doc, err := NewWMF(s.build())
		if err != nil {
			t.Fatalf("NewWMF: %v", err)
		}
		p4DiagAt(t, doc, s.records, 2, META_CREATEREGION, "META_CREATEREGION invalid region object type 5")
		if _, ok := doc.objects[0].(META_CREATEBRUSHINDIRECT_Record); !ok {
			t.Fatalf("objects[0] = %T, want the brush", doc.objects[0])
		}
		obj, ok := doc.objects[1].(META_CREATEREGION_Record)
		if !ok {
			t.Fatalf("objects[1] = %T, want the valid region (malformed region must not take a slot)", doc.objects[1])
		}
		p4WantRects(t, obj.Region, [4]float64{20, 20, 80, 80})
		for i := 2; i < len(doc.objects); i++ {
			if doc.objects[i] != nil {
				t.Errorf("objects[%d] = %T, want all remaining slots nil", i, doc.objects[i])
			}
		}
		if doc.dc.clip == nil {
			t.Fatal("SELECTCLIPREGION 1 should select the valid region in slot 1")
		}
		p4WantRects(t, *doc.dc.clip, [4]float64{20, 20, 80, 80})
		if doc.dc.selectedRegion != 1 {
			t.Errorf("selectedRegion = %d, want 1", doc.dc.selectedRegion)
		}
	})

	t.Run("ObjectTableFullOnRegion", func(t *testing.T) {
		s := p1Spec(
			p2SetWindowExtRec(200, 200),
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p4RegionCreateRec(20, 20, 80, 80),
		)
		s.numObjects = 1
		s.maxRecord = 4096
		p2SoftAt(t, s, nil, 2, "object table full (1 objects)")
		// 已占用的槽位保持为画刷。
		doc, err := NewWMF(s.build())
		if err != nil {
			t.Fatalf("NewWMF: %v", err)
		}
		if _, ok := doc.objects[0].(META_CREATEBRUSHINDIRECT_Record); !ok {
			t.Errorf("objects[0] = %T, want brush", doc.objects[0])
		}
	})

	// 返回一个占用槽位 0（红色画刷）、槽位 1（区域 (20..80)²）的记录集合。
	base := func(extra ...[]byte) [][]byte {
		recs := [][]byte{
			p2SetWindowExtRec(200, 200),
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p4RegionCreateRec(20, 20, 80, 80),
		}
		return append(recs, extra...)
	}

	t.Run("SelectAndDeleteRegion", func(t *testing.T) {
		recs := base(p2DeleteObjectRec(1))
		s := p1Spec(recs...)
		s.maxRecord = 4096
		doc := p2MustParse(t, s)
		if doc.objects[1] != nil {
			t.Errorf("objects[1] = %v, want nil after delete", doc.objects[1])
		}
		p1ExpectDiags(t, doc)
		// 再次删除同一槽位报无效对象。
		recs = base(p2DeleteObjectRec(1), p2DeleteObjectRec(1))
		s = p1Spec(recs...)
		s.maxRecord = 4096
		p2SoftAt(t, s, nil, 4, "META_DELETEOBJECT index 1 is not a valid object")
	})

	t.Run("DeleteSelectedClipRegionIsRejected", func(t *testing.T) {
		recs := base(p4SelectClipRegionRec(1), p2DeleteObjectRec(1))
		s := p1Spec(recs...)
		s.maxRecord = 4096
		doc := p2SoftAt(t, s, nil, 4, "META_DELETEOBJECT index 1 is currently selected")
		if doc.objects[1] == nil {
			t.Error("selected region must not be removed from the object table")
		}
		if doc.dc.selectedRegion != 1 || doc.dc.clip == nil {
			t.Errorf("selectedRegion=%d clip=%v, want 1 and non-nil", doc.dc.selectedRegion, doc.dc.clip)
		}
	})

	t.Run("SelectClipRegionZeroClearsClip", func(t *testing.T) {
		recs := base(p4SelectClipRegionRec(1), p4SelectClipRegionRec(0))
		s := p1Spec(recs...)
		s.maxRecord = 4096
		doc := p2MustParse(t, s)
		if doc.objects[1] == nil {
			t.Error("SELECTCLIPREGION 0 must not delete region object in slot 1")
		}
		if doc.dc.clip != nil || doc.dc.selectedRegion != -1 {
			t.Errorf("clip=%v selectedRegion=%d, want nil/-1", doc.dc.clip, doc.dc.selectedRegion)
		}
		p1ExpectDiags(t, doc)
		// 无剪裁时再次清除也不报错。
		recs = base(p4SelectClipRegionRec(0), p4SelectClipRegionRec(0))
		s = p1Spec(recs...)
		s.maxRecord = 4096
		doc = p2MustParse(t, s)
		if doc.dc.clip != nil || doc.dc.selectedRegion != -1 {
			t.Errorf("clip=%v selectedRegion=%d, want nil/-1", doc.dc.clip, doc.dc.selectedRegion)
		}
	})

	t.Run("SelectClipRegionErrors", func(t *testing.T) {
		recs := base(p4SelectClipRegionRec(16))
		s := p1Spec(recs...)
		s.maxRecord = 4096
		p2SoftAt(t, s, nil, 3, "META_SELECTCLIPREGION index 16 out of range (16 objects)")

		// 槽位 3 为空槽：非区域对象。
		recs = base(p4SelectClipRegionRec(3))
		s = p1Spec(recs...)
		s.maxRecord = 4096
		doc := p2SoftAt(t, s, nil, 3, "META_SELECTCLIPREGION index 3 is not a region object")
		if doc.dc.clip != nil || doc.dc.selectedRegion != -1 {
			t.Errorf("failed selection must leave clip/selectedRegion untouched: clip=%v sel=%d", doc.dc.clip, doc.dc.selectedRegion)
		}

		// 用 SELECTOBJECT 选择区域对象被拒绝（区域只能通过 SELECTCLIPREGION 使用）。
		recs = base(p2SelectObjectRec(1))
		s = p1Spec(recs...)
		s.maxRecord = 4096
		doc = p2SoftAt(t, s, nil, 3, "META_SELECTOBJECT index 1 is not a selectable object")
		if doc.dc.clip != nil || doc.dc.selectedRegion != -1 {
			t.Errorf("SELECTOBJECT on region changed clip state: clip=%v sel=%d", doc.dc.clip, doc.dc.selectedRegion)
		}
		if doc.objects[1] == nil {
			t.Error("SELECTOBJECT on region must not delete it")
		}
	})

	t.Run("FailedSelectionPreservesPreviousClip", func(t *testing.T) {
		// 先选中区域 1，再尝试选中空槽 3：失败后原剪裁与选中状态保持不变。
		recs := base(p4SelectClipRegionRec(1), p4SelectClipRegionRec(3))
		s := p1Spec(recs...)
		s.maxRecord = 4096
		doc := p2SoftAt(t, s, nil, 4, "META_SELECTCLIPREGION index 3 is not a region object")
		if doc.dc.clip == nil {
			t.Fatal("previous clip should be preserved")
		}
		p4WantRects(t, *doc.dc.clip, [4]float64{20, 20, 80, 80})
		if doc.dc.selectedRegion != 1 {
			t.Errorf("selectedRegion = %d, want 1", doc.dc.selectedRegion)
		}
	})

	t.Run("SaveRestoreDCPreservesRegionClip", func(t *testing.T) {
		// 建立 clip -> 保存 DC -> 清除 clip -> 恢复 DC -> 删除区域应再次报“正在使用”。
		recs := base(
			p4SelectClipRegionRec(1),
			p2SaveDCRec(),
			p4SelectClipRegionRec(0),
			p2RestoreDCRec(1),
		)
		s := p1Spec(recs...)
		s.maxRecord = 4096
		doc := p2MustParse(t, s)
		if doc.dc.clip == nil || doc.dc.selectedRegion != 1 {
			t.Errorf("after restore: clip=%v selectedRegion=%d, want non-nil/1", doc.dc.clip, doc.dc.selectedRegion)
		}
		p4WantRects(t, *doc.dc.clip, [4]float64{20, 20, 80, 80})

		// 相对负索引 -1 表示最近保存的状态。
		recs = base(
			p4SelectClipRegionRec(1),
			p2SaveDCRec(),
			p4SelectClipRegionRec(0),
			p2RestoreDCRec(-1),
		)
		s = p1Spec(recs...)
		s.maxRecord = 4096
		doc = p2MustParse(t, s)
		if doc.dc.clip == nil || doc.dc.selectedRegion != 1 {
			t.Errorf("relative restore: clip=%v selectedRegion=%d, want non-nil/1", doc.dc.clip, doc.dc.selectedRegion)
		}

		// 保存时的剪裁深拷贝：保存后继续求交不应影响已保存的状态。
		recs = base(
			p4SelectClipRegionRec(1),
			p2SaveDCRec(),
			p4IntersectClipRectRec(0, 0, 40, 40),
			p2RestoreDCRec(1),
		)
		s = p1Spec(recs...)
		s.maxRecord = 4096
		doc = p2MustParse(t, s)
		if doc.dc.clip == nil {
			t.Fatal("restored clip is nil")
		}
		p4WantRects(t, *doc.dc.clip, [4]float64{20, 20, 80, 80})
	})

	t.Run("RestoreDCClearedAfterRestore", func(t *testing.T) {
		recs := base(p4SelectClipRegionRec(1), p2SaveDCRec(), p4SelectClipRegionRec(0), p2RestoreDCRec(1), p2DeleteObjectRec(1))
		s := p1Spec(recs...)
		s.maxRecord = 4096
		p2SoftAt(t, s, nil, 7, "META_DELETEOBJECT index 1 is currently selected")
	})

	t.Run("RestoreDCWithoutSaveReportsInvalidIndex", func(t *testing.T) {
		recs := base(p2RestoreDCRec(1))
		s := p1Spec(recs...)
		s.maxRecord = 4096
		p2SoftAt(t, s, nil, 3, "META_RESTOREDC with empty DC stack (index=0)")
		// 有空栈之外的情况：保存 1 层后请求恢复到第 2 层，超出当前深度。
		recs = base(p2SaveDCRec(), p2RestoreDCRec(2))
		s = p1Spec(recs...)
		s.maxRecord = 4096
		p2SoftAt(t, s, nil, 4, "META_RESTOREDC invalid saved DC index 2 (depth 1)")
	})

	t.Run("RegionObjectSlotsAreReused", func(t *testing.T) {
		recs := base(p2DeleteObjectRec(1), p4RegionCreateRec(30, 30, 50, 50), p4SelectClipRegionRec(1))
		s := p1Spec(recs...)
		s.maxRecord = 4096
		doc := p2MustParse(t, s)
		if doc.dc.clip == nil {
			t.Fatal("re-created region in slot 1 was not selected")
		}
		p4WantRects(t, *doc.dc.clip, [4]float64{30, 30, 50, 50})
	})

	t.Run("FillFramePaintInvertResolveErrors", func(t *testing.T) {
		type tc struct {
			name string
			rec  []byte
			msg  string
		}
		cases := []tc{
			{"FillRegionOutOfRange", p4FillRegionRec(16, 0), "META_FILLREGION index 16 out of range (16 objects)"},
			{"FillRegionNotRegion", p4FillRegionRec(0, 0), "META_FILLREGION index 0 is not a region object"},
			{"FillRegionNotBrush", p4FillRegionRec(1, 1), "META_FILLREGION index 1 is not a brush object"},
			{"FillRegionBrushOutOfRange", p4FillRegionRec(1, 16), "META_FILLREGION index 16 out of range (16 objects)"},
			{"FrameRegionOutOfRange", p4FrameRegionRec(16, 0, 1, 1), "META_FRAMEREGION index 16 out of range (16 objects)"},
			{"FrameRegionNotRegion", p4FrameRegionRec(0, 0, 1, 1), "META_FRAMEREGION index 0 is not a region object"},
			{"FrameRegionNotBrush", p4FrameRegionRec(1, 1, 1, 1), "META_FRAMEREGION index 1 is not a brush object"},
			{"FrameRegionBrushOutOfRange", p4FrameRegionRec(1, 16, 1, 1), "META_FRAMEREGION index 16 out of range (16 objects)"},
			{"PaintRegionOutOfRange", p4PaintRegionRec(16), "META_PAINTREGION index 16 out of range (16 objects)"},
			{"PaintRegionNotRegion", p4PaintRegionRec(0), "META_PAINTREGION index 0 is not a region object"},
			{"InvertRegionOutOfRange", p4InvertRegionRec(16), "META_INVERTREGION index 16 out of range (16 objects)"},
			{"InvertRegionNotRegion", p4InvertRegionRec(0), "META_INVERTREGION index 0 is not a region object"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				recs := base(c.rec)
				s := p1Spec(recs...)
				s.maxRecord = 4096
				p2SoftAt(t, s, nil, 3, c.msg)
			})
		}
	})

	t.Run("FillRegionReportsBothInvalidOperands", func(t *testing.T) {
		// 区域与画刷均无效：兼容模式按 region 在前、brush 在后记录两条诊断，严格模式在 region 处失败。
		recs := base(p4FillRegionRec(0, 1))
		s := p1Spec(recs...)
		s.maxRecord = 4096
		data := s.build()
		offs := p2Offsets(recs...)
		want := []Diagnostic{
			p1RecDiag(offs[3], 3, META_FILLREGION, "META_FILLREGION index 0 is not a region object"),
			p1RecDiag(offs[3], 3, META_FILLREGION, "META_FILLREGION index 1 is not a brush object"),
		}
		compat, err := NewWMF(data)
		if err != nil {
			t.Fatalf("compatible: %v", err)
		}
		p1ExpectDiags(t, compat, want...)
		_, err = NewWMF(data, WithStrict())
		p1ExpectRecordError(t, err, offs[3], 3, META_FILLREGION, want[0].Message)

		// 区域有效但画刷无效：只报一条，且不绘制。
		recs = base(p4FillRegionRec(1, 2))
		s = p1Spec(recs...)
		s.maxRecord = 4096
		p2SoftAt(t, s, nil, 3, "META_FILLREGION index 2 is not a brush object")
	})

	t.Run("ExtFloodFillModeValidation", func(t *testing.T) {
		for _, mode := range []uint16{2, 0xFFFF} {
			recs := base(p4ExtFloodFillRec(mode, p3RefBlack, 10, 10))
			s := p1Spec(recs...)
			s.maxRecord = 4096
			p2SoftAt(t, s, nil, 3, fmt.Sprintf("META_EXTFLOODFILL invalid fill mode %d", mode))
		}
		// 合法模式（BORDER=0、SURFACE=1）不产生诊断。
		recs := base(p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack), p4ExtFloodFillRec(p4FloodFillBorder, p3RefBlack, 10, 10), p4ExtFloodFillRec(p4FloodFillSurface, p3RefBlack, 10, 10))
		s := p1Spec(recs...)
		s.maxRecord = 4096
		doc := p2MustParse(t, s)
		p1ExpectDiags(t, doc)
	})

	t.Run("DeletedRegionCannotBePainted", func(t *testing.T) {
		recs := base(p2DeleteObjectRec(1), p4FillRegionRec(1, 0))
		s := p1Spec(recs...)
		s.maxRecord = 4096
		p2SoftAt(t, s, nil, 4, "META_FILLREGION index 1 is not a region object")
	})
}

// p4SuiteRasterClip 验证剪裁记录在 Raster 后端上的语义：剪裁安装、清除、相交、排除、平移、缩放与 DC 栈恢复。
func p4SuiteRasterClip(t *testing.T) {
	red := p2CreateBrushRec(BS_SOLID, p3RefRed, 0)
	green := p2CreateBrushRec(BS_SOLID, p3RefGreen, 0)
	nullPen := p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack)
	bluePen := p2CreatePenRec(PS_SOLID, 1, 1, p3RefBlue)
	reg := p4RegionCreateRec(20, 20, 80, 80)
	rect150 := rec(META_RECTANGLE, 150, 150, 0, 0)
	crossDIB := p1StretchDIBRecord(ropSRCCOPY, DIB_RGB_COLORS, [8]int16{8, 8, 0, 0, 150, 150, 0, 0}, p1DIB(8, 8, 24, p4SolidDIB(8, 8, 0, 0, 255)))
	hole := p4RegionCreateScans(
		p4ScanPairs(0, 30, 0, 100),
		p4ScanPairs(30, 70, 0, 30, 70, 100),
		p4ScanPairs(70, 100, 0, 100),
	)

	t.Run("SelectClipRegionInstallsDeviceClip", func(t *testing.T) {
		dev := NewRasterDevice(720, 720)
		doc := p2Parse(t, p3Canvas(red, reg, p4SelectClipRegionRec(1)), WithDevice(dev))
		p1ExpectDiags(t, doc)
		if doc.dc.clip == nil {
			t.Fatal("SELECTCLIPREGION must install a clip region on the DC")
		}
		p4WantRects(t, *doc.dc.clip, [4]float64{20, 20, 80, 80})
		if doc.dc.selectedRegion != 1 {
			t.Errorf("selectedRegion = %d, want 1", doc.dc.selectedRegion)
		}
		// SELECTCLIPREGION(0) 清除剪裁。
		doc = p2Parse(t, p3Canvas(red, reg, p4SelectClipRegionRec(1), p4SelectClipRegionRec(0)), WithDevice(NewRasterDevice(720, 720)))
		p1ExpectDiags(t, doc)
		if doc.dc.clip != nil {
			t.Errorf("SELECTCLIPREGION(0) must clear the DC clip, got %v", doc.dc.clip.rects())
		}
	})

	t.Run("EmptyClipRegionBlocksAllDrawing", func(t *testing.T) {
		dev := NewRasterDevice(720, 720)
		doc := p2Parse(t, p3Canvas(red, p4RegionCreateScans(), p4SelectClipRegionRec(1), nullPen, rect150), WithDevice(dev))
		p1ExpectDiags(t, doc)
		if doc.dc.clip == nil {
			t.Fatal("selecting an empty region must still install a non-nil clip")
		}
		if len(doc.dc.clip.rects()) != 0 {
			t.Errorf("empty clip rects = %v, want none", doc.dc.clip.rects())
		}
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("empty clip must suppress every drawing operation")
		}
	})

	t.Run("RectangleAndSetPixelClipped", func(t *testing.T) {
		dev := p3Raster(t, red, reg, p4SelectClipRegionRec(1), nullPen, rect150)
		if got := p3CountColor(dev, p3Red); got != 3600 {
			t.Errorf("clipped rectangle red = %d, want 3600", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-3600 {
			t.Errorf("clipped rectangle white = %d, want %d", got, 40000-3600)
		}
		p4WantAllOutsideWhite(t, dev, [][4]int{{20, 20, 80, 80}}, "clipped rectangle")

		// SETPIXEL 命中剪裁内/外。
		dev = p3Raster(t, red, reg, p4SelectClipRegionRec(1), p3SetPixelRec(p3RefRed, 50, 50), p3SetPixelRec(p3RefRed, 10, 10))
		if got := p3CountColor(dev, p3Red); got != 1 {
			t.Errorf("clipped SETPIXEL red = %d, want 1", got)
		}
		p3WantPixel(t, dev, 50, 50, p3Red, "SETPIXEL inside clip")
		p3WantPixel(t, dev, 10, 10, p3White, "SETPIXEL outside clip")
	})

	t.Run("PatBltRespectsClip", func(t *testing.T) {
		dev := p3Raster(t, red, reg, p4SelectClipRegionRec(1), recU32(META_PATBLT, ropBLACKNESS, 200, 200, 0, 0))
		if got := p3CountColor(dev, p3Black); got != 3600 {
			t.Errorf("BLACKNESS in clip = %d, want 3600", got)
		}
		p4WantAllOutsideWhite(t, dev, [][4]int{{20, 20, 80, 80}}, "BLACKNESS")

		dev = p3Raster(t, green, reg, p4SelectClipRegionRec(1), recU32(META_PATBLT, ropPATCOPY, 200, 200, 0, 0))
		if got := p3CountColor(dev, p3Green); got != 3600 {
			t.Errorf("PATCOPY green in clip = %d, want 3600", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-3600 {
			t.Errorf("PATCOPY white = %d, want %d", got, 40000-3600)
		}
		p4WantAllOutsideWhite(t, dev, [][4]int{{20, 20, 80, 80}}, "PATCOPY")

		// 先无剪裁地把 150×150 涂红，再安装剪裁并 WHITENESS：只有剪裁内被擦白。
		dev = p3Raster(t, red, nullPen, rect150, reg, p4SelectClipRegionRec(2), recU32(META_PATBLT, ropWHITENESS, 200, 200, 0, 0))
		if got := p3CountColor(dev, p3Red); got != 150*150-3600 {
			t.Errorf("WHITENESS remaining red = %d, want %d", got, 150*150-3600)
		}
		if got := p3CountColor(dev, p3White); got != 40000-(150*150-3600) {
			t.Errorf("WHITENESS white = %d, want %d", got, 40000-(150*150-3600))
		}
		p3WantPixel(t, dev, 50, 50, p3White, "WHITENESS inside clip erases to white")
		p3WantPixel(t, dev, 10, 10, p3Red, "WHITENESS outside clip keeps red")
	})

	t.Run("StrokesAndFillsClipped", func(t *testing.T) {
		// 1px 竖线穿过剪裁：只保留剪裁内 60 行像素。
		dev := p3Raster(t, red, reg, p4SelectClipRegionRec(1), bluePen, rec(META_MOVETO, 50, 0), rec(META_LINETO, 50, 199))
		if got := p3CountColor(dev, p3Blue); got != 60 {
			t.Errorf("clipped line blue = %d, want 60", got)
		}
		p3WantPixel(t, dev, 50, 49, p3Blue, "line stroke inside clip")
		p3WantPixel(t, dev, 50, 50, p3White, "line only covers its 1px scanline")
		p3WantPixel(t, dev, 10, 50, p3White, "line outside clip left")
		p3WantPixel(t, dev, 100, 50, p3White, "line outside clip right")

		dev = p3Raster(t, red, reg, p4SelectClipRegionRec(1), bluePen, rec(META_ELLIPSE, 80, 80, 20, 20))
		if got := p3CountColor(dev, p3Red); got != 2724 {
			t.Errorf("clipped ellipse red = %d, want 2724", got)
		}
		if got := p3CountColor(dev, p3Blue); got != 188 {
			t.Errorf("clipped ellipse blue = %d, want 188", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-2724-188 {
			t.Errorf("clipped ellipse white = %d, want %d", got, 40000-2724-188)
		}
		p4WantAllOutsideWhite(t, dev, [][4]int{{20, 20, 80, 80}}, "ellipse")

		// 多边形填充与描边均受剪裁。
		dev = p3Raster(t, red, reg, p4SelectClipRegionRec(1), bluePen, p3SquareRec(0, 0, 150, 150))
		if got := p3CountColor(dev, p3Red); got != 3600 {
			t.Errorf("clipped polygon red = %d, want 3600", got)
		}
		if got := p3CountColor(dev, p3Blue); got != 0 {
			t.Errorf("clipped polygon stroke blue = %d, want 0", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-3600 {
			t.Errorf("clipped polygon white = %d, want %d", got, 40000-3600)
		}
		p3WantPixel(t, dev, 79, 50, p3Red, "polygon inside clip")
		p3WantPixel(t, dev, 19, 50, p3White, "polygon outside clip left")
		p3WantPixel(t, dev, 80, 50, p3White, "polygon outside clip right")

		dev = p3Raster(t, red, reg, p4SelectClipRegionRec(1), nullPen, rec(META_ROUNDRECT, 20, 20, 150, 150, 0, 0))
		if got := p3CountColor(dev, p3Red); got != 3600 {
			t.Errorf("clipped round rect red = %d, want 3600", got)
		}
		p4WantAllOutsideWhite(t, dev, [][4]int{{20, 20, 80, 80}}, "round rect")

		dev = p3Raster(t, red, reg, p4SelectClipRegionRec(1), bluePen, rec(META_PIE, 50, 100, 10, 50, 150, 150, 0, 0))
		if got := p3CountColor(dev, p3Red); got != 814 {
			t.Errorf("clipped pie red = %d, want 814", got)
		}
		if got := p3CountColor(dev, p3Blue); got != 60 {
			t.Errorf("clipped pie outline blue = %d, want 60", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-814-60 {
			t.Errorf("clipped pie white = %d, want %d", got, 40000-814-60)
		}
		p4WantAllOutsideWhite(t, dev, [][4]int{{20, 20, 80, 80}}, "pie")

		// ARC/CHORD 使用能落入剪裁范围的几何参数；ARC 只描边不填充。
		dev = p3Raster(t, red, reg, p4SelectClipRegionRec(1), bluePen, rec(META_ARC, 50, 100, 10, 50, 80, 80, 20, 20))
		if got := p3CountColor(dev, p3Red); got != 0 {
			t.Errorf("clipped arc must not fill: red = %d, want 0", got)
		}
		p4WantAllOutsideWhite(t, dev, [][4]int{{0, 0, 200, 200}}, "arc")

		dev = p3Raster(t, red, reg, p4SelectClipRegionRec(1), bluePen, rec(META_CHORD, 50, 100, 10, 50, 80, 80, 20, 20))
		if got := p3CountColor(dev, p3Red); got == 0 {
			t.Error("clipped chord drew no fill")
		}
		p4WantAllOutsideWhite(t, dev, [][4]int{{20, 20, 80, 80}}, "chord")
	})

	t.Run("TextAndDibClipped", func(t *testing.T) {
		dev := p3Raster(t, red, reg, p4SelectClipRegionRec(1), p2SetTextColorRec(p3RefRed), p1ExtTextOutValid(38, 10, []byte("MM"), 0, nil, nil))
		if got := p3CountColor(dev, p3Red); got != 36 {
			t.Errorf("clipped text red = %d, want 36", got)
		}
		if got := p3CountColor(dev, p3Black); got != 0 {
			t.Errorf("clipped text black = %d, want 0", got)
		}
		p3WantPixel(t, dev, 20, 26, p3Red, "text glyph pixel inside clip")
		p3WantPixel(t, dev, 22, 37, p3Red, "text glyph lower pixel inside clip")
		p3WantPixel(t, dev, 20, 38, p3White, "text below glyph box")
		p3WantPixel(t, dev, 23, 26, p3White, "text clipped at clip right edge")
		p4WantAllOutsideWhite(t, dev, [][4]int{{20, 26, 23, 38}}, "text")

		dev = p3Raster(t, red, reg, p4SelectClipRegionRec(1), crossDIB)
		if got := p3CountColor(dev, p3Red); got != 3600 {
			t.Errorf("clipped DIB red = %d, want 3600", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-3600 {
			t.Errorf("clipped DIB white = %d, want %d", got, 40000-3600)
		}
		p4WantAllOutsideWhite(t, dev, [][4]int{{20, 20, 80, 80}}, "DIB")
	})

	t.Run("ClippedHoleRegion", func(t *testing.T) {
		dev := p3Raster(t, red, hole, p4SelectClipRegionRec(1), nullPen, rect150)
		if got := p3CountColor(dev, p3Red); got != 8400 {
			t.Errorf("hole clip red = %d, want 8400", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-8400 {
			t.Errorf("hole clip white = %d, want %d", got, 40000-8400)
		}
		p3WantPixel(t, dev, 50, 50, p3White, "clip hole untouched")
		p3WantPixel(t, dev, 15, 50, p3Red, "clip left bar painted")
	})

	t.Run("ExcludeClipRect", func(t *testing.T) {
		dev := NewRasterDevice(720, 720)
		doc := p2Parse(t, p3Canvas(red, reg, p4SelectClipRegionRec(1), nullPen, p4ExcludeClipRectRec(40, 40, 60, 60), rect150), WithDevice(dev))
		p1ExpectDiags(t, doc)
		if got := p3CountColor(dev, p3Red); got != 3200 {
			t.Errorf("exclude from existing clip red = %d, want 3200", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-3200 {
			t.Errorf("exclude from existing clip white = %d, want %d", got, 40000-3200)
		}
		p3WantPixel(t, dev, 45, 45, p3White, "excluded hole stays white")
		p3WantPixel(t, dev, 30, 30, p3Red, "clip remainder still painted")

		// 无剪裁时：以画布为基准减去矩形。
		dev = NewRasterDevice(720, 720)
		doc = p2Parse(t, p3Canvas(red, nullPen, p4ExcludeClipRectRec(20, 20, 80, 80), rect150), WithDevice(dev))
		p1ExpectDiags(t, doc)
		if doc.dc.clip == nil {
			t.Fatal("EXCLUDECLIPRECT must install a clip region")
		}
		if got := p3CountColor(dev, p3Red); got != 22500-3600 {
			t.Errorf("exclude from canvas red = %d, want %d", got, 22500-3600)
		}
		if got := p3CountColor(dev, p3White); got != 40000-(22500-3600) {
			t.Errorf("exclude from canvas white = %d, want %d", got, 40000-(22500-3600))
		}
		p3WantPixel(t, dev, 50, 50, p3White, "excluded rect untouched")
		p3WantPixel(t, dev, 10, 10, p3Red, "outside excluded rect painted")
		p3WantPixel(t, dev, 85, 100, p3Red, "right of excluded rect painted")
	})

	t.Run("IntersectClipRect", func(t *testing.T) {
		// 首次 INTERSECTCLIPRECT 直接以给定矩形为剪裁。
		dev := NewRasterDevice(720, 720)
		doc := p2Parse(t, p3Canvas(red, nullPen, p4IntersectClipRectRec(20, 20, 80, 80), rect150), WithDevice(dev))
		p1ExpectDiags(t, doc)
		if doc.dc.clip == nil {
			t.Fatal("INTERSECTCLIPRECT must install a clip region even without a prior clip")
		}
		p4WantRects(t, *doc.dc.clip, [4]float64{20, 20, 80, 80})
		if got := p3CountColor(dev, p3Red); got != 3600 {
			t.Errorf("first intersect red = %d, want 3600", got)
		}
		p4WantAllOutsideWhite(t, dev, [][4]int{{20, 20, 80, 80}}, "first intersect")

		// 已有剪裁时取交：[20,80)² ∩ [50,120)² = [50,80)²。
		dev = p3Raster(t, red, reg, p4SelectClipRegionRec(1), nullPen, p4IntersectClipRectRec(50, 50, 120, 120), rect150)
		if got := p3CountColor(dev, p3Red); got != 900 {
			t.Errorf("chained intersect red = %d, want 900", got)
		}
		p4WantAllOutsideWhite(t, dev, [][4]int{{50, 50, 80, 80}}, "chained intersect")

		// left>right 经映射归一化为有效矩形。
		dev = p3Raster(t, red, nullPen, p4IntersectClipRectRec(80, 20, 20, 80), rect150)
		if got := p3CountColor(dev, p3Red); got != 3600 {
			t.Errorf("swapped-corner intersect red = %d, want 3600", got)
		}
		p4WantAllOutsideWhite(t, dev, [][4]int{{20, 20, 80, 80}}, "swapped-corner intersect")

		// 零宽矩形产生空剪裁：不绘制任何像素，但 DC clip 非 nil。
		dev = NewRasterDevice(720, 720)
		doc = p2Parse(t, p3Canvas(red, nullPen, p4IntersectClipRectRec(20, 20, 20, 80), rect150), WithDevice(dev))
		p1ExpectDiags(t, doc)
		if doc.dc.clip == nil {
			t.Fatal("zero-width INTERSECTCLIPRECT must still set a non-nil clip")
		}
		if len(doc.dc.clip.rects()) != 0 {
			t.Errorf("zero-width clip rects = %v, want none", doc.dc.clip.rects())
		}
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("zero-width clip must suppress drawing")
		}

		// 不相交链也得到空剪裁。
		dev = p3Raster(t, red, reg, p4SelectClipRegionRec(1), nullPen, p4IntersectClipRectRec(100, 100, 150, 150), rect150)
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("disjoint intersect must produce an empty clip")
		}
	})

	t.Run("OffsetClipRgn", func(t *testing.T) {
		// 已有剪裁平移 (x+10, y+5)：[20,80)² → [30,90)×[25,85)。
		dev := NewRasterDevice(720, 720)
		doc := p2Parse(t, p3Canvas(red, reg, p4SelectClipRegionRec(1), p4OffsetClipRgnRec(5, 10), nullPen, rect150), WithDevice(dev))
		p1ExpectDiags(t, doc)
		p4WantRects(t, *doc.dc.clip, [4]float64{30, 25, 90, 85})
		if got := p3CountColor(dev, p3Red); got != 3600 {
			t.Errorf("offset existing clip red = %d, want 3600", got)
		}
		for _, p := range [][2]int{{30, 50}, {50, 30}, {89, 84}, {30, 25}} {
			p3WantPixel(t, dev, p[0], p[1], p3Red, "inside offset clip")
		}
		for _, p := range [][2]int{{29, 50}, {90, 50}, {30, 24}, {30, 85}, {50, 85}, {89, 85}} {
			p3WantPixel(t, dev, p[0], p[1], p3White, "outside offset clip")
		}

		// 无剪裁：以画布为基准平移，得到整画布平移后的区域（不裁剪到画布）。
		dev = NewRasterDevice(720, 720)
		doc = p2Parse(t, p3Canvas(red, p4OffsetClipRgnRec(0, 10), nullPen, rect150), WithDevice(dev))
		p1ExpectDiags(t, doc)
		if doc.dc.clip == nil {
			t.Fatal("OFFSETCLIPRGN without existing clip must install one based on the canvas")
		}
		p4WantRects(t, *doc.dc.clip, [4]float64{10, 0, 210, 200})
		if got := p3CountColor(dev, p3Red); got != 150*140 {
			t.Errorf("offset canvas clip red = %d, want %d", got, 150*140)
		}
		p3WantPixel(t, dev, 0, 10, p3White, "region shifted past left edge")
		p3WantPixel(t, dev, 10, 10, p3Red, "shifted clip inside canvas")
		p3WantPixel(t, dev, 149, 149, p3Red, "shifted clip covers old right edge")

		// 偏移 (0,0)：显式安装整画布剪裁。
		dev = NewRasterDevice(720, 720)
		doc = p2Parse(t, p3Canvas(red, p4OffsetClipRgnRec(0, 0), nullPen, rect150), WithDevice(dev))
		p1ExpectDiags(t, doc)
		if doc.dc.clip == nil {
			t.Fatal("OFFSETCLIPRGN(0,0) without clip must install the canvas clip")
		}
		p4WantRects(t, *doc.dc.clip, [4]float64{0, 0, 200, 200})
		if got := p3CountColor(dev, p3Red); got != 22500 {
			t.Errorf("offset(0,0) red = %d, want 22500", got)
		}
	})

	t.Run("ClearClipAndRestoreDC", func(t *testing.T) {
		dev := p3Raster(t, red, reg, p4SelectClipRegionRec(1), nullPen, rect150, p4SelectClipRegionRec(0), rect150)
		if got := p3CountColor(dev, p3Red); got != 22500 {
			t.Errorf("red after clearing clip = %d, want full 22500", got)
		}
		p3WantPixel(t, dev, 10, 10, p3Red, "drawing unclipped after SELECTCLIPREGION(0)")

		// SAVEDC/RESTOREDC：保存带剪裁的 DC，清除后整幅涂绿，恢复后红色只能落在剪裁内。
		dev = NewRasterDevice(720, 720)
		doc := p2Parse(t, p3Canvas(
			red, green, reg, nullPen,
			p4SelectClipRegionRec(2),
			p2SaveDCRec(),
			p4SelectClipRegionRec(0),
			p2SelectObjectRec(1), rect150,
			p2RestoreDCRec(-1),
			p3SetPixelRec(p3RefRed, 50, 50), p3SetPixelRec(p3RefRed, 10, 10),
		), WithDevice(dev))
		p1ExpectDiags(t, doc)
		if doc.dc.clip == nil {
			t.Fatal("RESTOREDC must restore the saved clip")
		}
		p4WantRects(t, *doc.dc.clip, [4]float64{20, 20, 80, 80})
		if doc.dc.selectedRegion != 2 {
			t.Errorf("selectedRegion after restore = %d, want 2", doc.dc.selectedRegion)
		}
		// 恢复的是 SAVEDC 时的 DC 状态：槽 0 红画刷创建后成为当前画刷，槽 1 绿画刷随后成为当前画刷。
		if doc.dc.selectedBrush != 1 {
			t.Errorf("selectedBrush after restore = %d, want 1 (green, the DC brush at SAVEDC)", doc.dc.selectedBrush)
		}
		if got := p3CountColor(dev, p3Green); got != 22500-1 {
			t.Errorf("green fill while clip cleared = %d, want %d (one pixel already red)", got, 22500-1)
		}
		if got := p3CountColor(dev, p3Red); got != 1 {
			t.Errorf("red after restore = %d, want 1 (only the clipped SETPIXEL)", got)
		}
		p3WantPixel(t, dev, 50, 50, p3Red, "SETPIXEL inside restored clip")
		p3WantPixel(t, dev, 10, 10, p3Green, "SETPIXEL outside restored clip suppressed")
	})

	t.Run("AnisotropicMapping", func(t *testing.T) {
		dev := p3Raster(t, red, p2SetMapModeRec(MM_ANISOTROPIC), p2SetWindowExtRec(100, 100), p2SetViewportExtRec(200, 200), nullPen,
			p4IntersectClipRectRec(10, 20, 40, 50), rect150)
		if got := p3CountColor(dev, p3Red); got != 3600 {
			t.Errorf("anisotropic clip fill red = %d, want 3600", got)
		}
		p3WantPixel(t, dev, 20, 40, p3Red, "device-space clip top-left")
		p3WantPixel(t, dev, 19, 40, p3White, "left of device clip")
		p3WantPixel(t, dev, 20, 39, p3White, "above device clip")
		p3WantPixel(t, dev, 79, 99, p3Red, "device-space clip bottom-right")
		p3WantPixel(t, dev, 80, 99, p3White, "right of device clip")
		p4WantAllOutsideWhite(t, dev, [][4]int{{20, 40, 80, 100}}, "anisotropic clip")
	})

	t.Run("FullCanvasRectangleUsesCurrentBrushAndClip", func(t *testing.T) {
		// red 画刷是 DC 当前画刷（BS_SOLID）：全画布矩形仍按当前画刷填充，但只落在剪裁内。
		dev := p3Raster(t, red, reg, p4SelectClipRegionRec(1), nullPen, rec(META_RECTANGLE, 200, 200, 0, 0))
		if got := p3CountColor(dev, p3Red); got != 3600 {
			t.Errorf("full-canvas rectangle red = %d, want 3600", got)
		}
		p4WantAllOutsideWhite(t, dev, [][4]int{{20, 20, 80, 80}}, "full-canvas rectangle")

		// 当前画刷为 BS_NULL 且矩形覆盖全画布：画面框声明为 no-op，即使存在剪裁也不绘制。
		nullBrush := p2CreateBrushRec(BS_NULL, p3RefBlack, 0)
		dev = p3Raster(t, red, reg, nullBrush, p4SelectClipRegionRec(1), rec(META_RECTANGLE, 200, 200, 0, 0))
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("full-canvas BS_NULL rectangle must remain a no-op even with a clip installed")
		}
	})
}

// p4SuiteFloodFill 验证 FLOODFILL / EXTFLOODFILL 在 Raster 后端上的连通填充语义。
func p4SuiteFloodFill(t *testing.T) {
	whiteRef := ColorRef{Red: 255, Green: 255, Blue: 255}
	// FLOODFILL 的 ColorRef 是边界色：白色画布上用黑色作边界色。
	borderRef := p3RefBlack
	red := p2CreateBrushRec(BS_SOLID, p3RefRed, 0)
	blue := p2CreateBrushRec(BS_SOLID, p3RefBlue, 0)

	t.Run("FloodFillFillsConnectedWhiteCanvas", func(t *testing.T) {
		dev := p3Raster(t, red, p4FloodFillRec(borderRef, 50, 50))
		if got := p3CountColor(dev, p3Red); got != 40000 {
			t.Errorf("flood-filled white canvas red = %d, want 40000", got)
		}
		if got := p3CountColor(dev, p3White); got != 0 {
			t.Errorf("white pixels = %d, want 0", got)
		}
		// 再次填充：边界色仍为黑，此时整幅已是红色（!= 黑），全部被替换为蓝色（DC 当前画刷）。
		dev = p3Raster(t, red, p4FloodFillRec(borderRef, 50, 50), blue, p4FloodFillRec(borderRef, 50, 50))
		if got := p3CountColor(dev, p3Blue); got != 40000 {
			t.Errorf("second flood fill blue = %d, want 40000", got)
		}
		if got := p3CountColor(dev, p3Red); got != 0 {
			t.Errorf("red after second fill = %d, want 0", got)
		}
		// 种子色本身等于边界色（全白画布以白为边界色）：no-op。
		dev = p3Raster(t, red, p4FloodFillRec(whiteRef, 50, 50))
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("FLOODFILL with boundary colour equal to the canvas colour must be a no-op")
		}
	})

	t.Run("FloodFillStopsAtBorderColor", func(t *testing.T) {
		// 蓝色环（外 20..80 方形，内洞 30..70）把画布分成外部白区与内部白区。
		ring := p4RegionCreateScans(
			p4ScanPairs(20, 30, 20, 80),
			p4ScanPairs(30, 70, 20, 30, 70, 80),
			p4ScanPairs(70, 80, 20, 80),
		)
		// 槽 0 蓝刷、槽 1 红刷（DC 当前）、槽 2 环区域。
		dev := p3Raster(t, blue, red, ring, p4FillRegionRec(2, 0), p4FloodFillRec(p3RefBlue, 40, 40))
		if got := p3CountColor(dev, p3Red); got != 1600 {
			t.Errorf("interior fill red = %d, want 1600", got)
		}
		if got := p3CountColor(dev, p3Blue); got != 2000 {
			t.Errorf("ring blue = %d, want 2000", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-3600 {
			t.Errorf("exterior white = %d, want %d", got, 40000-3600)
		}
		p3WantPixel(t, dev, 50, 50, p3Red, "interior filled")
		p3WantPixel(t, dev, 30, 30, p3Red, "interior corner filled")
		p3WantPixel(t, dev, 25, 25, p3Blue, "ring not overwritten")
		p3WantPixel(t, dev, 5, 5, p3White, "exterior separated by ring stays white")
		p3WantPixel(t, dev, 199, 199, p3White, "canvas far corner stays white")

		// 种子在环外：只填充外部区域，内部保持白。
		dev = p3Raster(t, blue, red, ring, p4FillRegionRec(2, 0), p4FloodFillRec(p3RefBlue, 5, 5))
		if got := p3CountColor(dev, p3Red); got != 40000-3600 {
			t.Errorf("exterior fill red = %d, want %d", got, 40000-3600)
		}
		if got := p3CountColor(dev, p3White); got != 1600 {
			t.Errorf("interior left white = %d, want 1600", got)
		}
		p3WantPixel(t, dev, 5, 5, p3Red, "exterior seed area filled")
		p3WantPixel(t, dev, 50, 50, p3White, "interior stays white when seeded outside")

		// 种子色等于边界色（种子落在边界本身上）：no-op。
		dev = p3Raster(t, blue, red, ring, p4FillRegionRec(2, 0), p4FloodFillRec(p3RefBlue, 25, 25))
		if got := p3CountColor(dev, p3Red); got != 0 {
			t.Errorf("border-seeded fill painted red = %d, want 0", got)
		}
		if got := p3CountColor(dev, p3Blue); got != 2000 {
			t.Errorf("ring blue after border-seeded fill = %d, want 2000", got)
		}
		if got := p3CountColor(dev, p3White); got != 38000 {
			t.Errorf("white after border-seeded fill = %d, want 38000", got)
		}
	})

	t.Run("FloodFillSeedOutOfBoundsNoOp", func(t *testing.T) {
		for _, p := range [][2]int{{-5, 10}, {10, -5}, {200, 10}, {10, 200}, {1000, 1000}} {
			dev := p3Raster(t, red, p4FloodFillRec(borderRef, int16(p[0]), int16(p[1])))
			if !p3AllPixelsAre(dev, p3White) {
				t.Errorf("flood fill with out-of-bounds seed (%d,%d) modified the canvas", p[0], p[1])
			}
		}
	})

	t.Run("FloodFillFourConnectivityDiagonalBarrier", func(t *testing.T) {
		// 从左上到右下的蓝色对角像素链在 4 邻域下不可穿越：只填充左下三角 (x<y)。
		recs := [][]byte{blue}
		for i := 0; i < 200; i++ {
			recs = append(recs, p3SetPixelRec(p3RefBlue, int16(i), int16(i)))
		}
		recs = append(recs, red, p4FloodFillRec(p3RefBlue, 190, 10))
		dev := p3Raster(t, recs...)
		if got := p3CountColor(dev, p3Red); got != 19900 {
			t.Errorf("lower-left triangle red = %d, want 19900 (4-connected fill must not leak across diagonal)", got)
		}
		if got := p3CountColor(dev, p3Blue); got != 200 {
			t.Errorf("diagonal barrier blue = %d, want 200", got)
		}
		if got := p3CountColor(dev, p3White); got != 19900 {
			t.Errorf("upper-right triangle white = %d, want 19900", got)
		}
		p3WantPixel(t, dev, 10, 190, p3Red, "seed side filled")
		p3WantPixel(t, dev, 100, 100, p3Blue, "diagonal pixel kept as border")
		p3WantPixel(t, dev, 190, 10, p3White, "other side unreachable")
	})

	t.Run("FloodFillStopsAtWideBarrier", func(t *testing.T) {
		// 横向蓝色条带 y∈[100,102) 贯穿画布：种子上方只填上方 200×100 区域。
		bar := p4RegionCreateRec(0, 100, 200, 102)
		dev := p3Raster(t, blue, bar, red, p4FillRegionRec(1, 0), p4FloodFillRec(p3RefBlue, 50, 50))
		if got := p3CountColor(dev, p3Red); got != 20000 {
			t.Errorf("area above barrier red = %d, want 20000", got)
		}
		if got := p3CountColor(dev, p3Blue); got != 400 {
			t.Errorf("barrier blue = %d, want 400", got)
		}
		if got := p3CountColor(dev, p3White); got != 19600 {
			t.Errorf("area below barrier white = %d, want 19600", got)
		}
		p3WantPixel(t, dev, 100, 101, p3Blue, "barrier intact")
		p3WantPixel(t, dev, 100, 150, p3White, "below barrier unreachable")
	})

	t.Run("ExtFloodFillBorderAndSurface", func(t *testing.T) {
		ring := p4RegionCreateScans(
			p4ScanPairs(20, 30, 20, 80),
			p4ScanPairs(30, 70, 20, 30, 70, 80),
			p4ScanPairs(70, 80, 20, 80),
		)
		// BORDER 模式（0）：与 FLOODFILL 一致，ref 是边界色。
		dev := p3Raster(t, blue, red, ring, p4FillRegionRec(2, 0), p4ExtFloodFillRec(p4FloodFillBorder, p3RefBlue, 40, 40))
		if got := p3CountColor(dev, p3Red); got != 1600 {
			t.Errorf("EXTFLOODFILL border red = %d, want 1600", got)
		}
		if got := p3CountColor(dev, p3Blue); got != 2000 {
			t.Errorf("EXTFLOODFILL border ring blue = %d, want 2000", got)
		}
		p3WantPixel(t, dev, 50, 50, p3Red, "interior filled in border mode")
		p3WantPixel(t, dev, 5, 5, p3White, "exterior untouched in border mode")

		// SURFACE 模式（1）：ref 是待替换的表面色；只替换蓝色方块。
		block := p4RegionCreateRec(20, 20, 80, 80)
		recs := [][]byte{blue, red, block, p4FillRegionRec(2, 0)}
		dev = p3Raster(t, append(append([][]byte{}, recs...), p4ExtFloodFillRec(p4FloodFillSurface, p3RefBlue, 40, 40))...)
		if got := p3CountColor(dev, p3Red); got != 3600 {
			t.Errorf("EXTFLOODFILL surface replaced blue block red = %d, want 3600", got)
		}
		if got := p3CountColor(dev, p3Blue); got != 0 {
			t.Errorf("EXTFLOODFILL surface remaining blue = %d, want 0", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-3600 {
			t.Errorf("EXTFLOODFILL surface white = %d, want %d", got, 40000-3600)
		}
		p3WantPixel(t, dev, 50, 50, p3Red, "surface seed area replaced")
		p3WantPixel(t, dev, 19, 50, p3White, "outside block untouched")
		p3WantPixel(t, dev, 80, 50, p3White, "outside block untouched")

		// SURFACE 种子颜色不是 ref：no-op。
		dev = p3Raster(t, append(append([][]byte{}, recs...), p4ExtFloodFillRec(p4FloodFillSurface, p3RefBlue, 5, 5))...)
		if got := p3CountColor(dev, p3Blue); got != 3600 {
			t.Errorf("surface fill with mismatched seed changed blue = %d, want 3600", got)
		}
		if got := p3CountColor(dev, p3Red); got != 0 {
			t.Errorf("surface fill with mismatched seed painted red = %d, want 0", got)
		}

		// SURFACE ref=白：只替换蓝色方块之外的白区为红，蓝色方块保留。
		dev = p3Raster(t, append(append([][]byte{}, recs...), p4ExtFloodFillRec(p4FloodFillSurface, whiteRef, 5, 5))...)
		if got := p3CountColor(dev, p3Red); got != 40000-3600 {
			t.Errorf("surface ref=white red = %d, want %d", got, 40000-3600)
		}
		if got := p3CountColor(dev, p3Blue); got != 3600 {
			t.Errorf("surface ref=white must keep blue block = %d, want 3600", got)
		}
		if got := p3CountColor(dev, p3White); got != 0 {
			t.Errorf("surface ref=white white = %d, want 0", got)
		}
		p3WantPixel(t, dev, 50, 50, p3Blue, "blue block untouched when ref is white")
		p3WantPixel(t, dev, 5, 5, p3Red, "white outside replaced")
	})

	t.Run("FloodFillUsesDCCurrentBrush", func(t *testing.T) {
		// DC 默认画刷 BS_NULL：no-op。
		dev := p3Raster(t, p4FloodFillRec(whiteRef, 50, 50))
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("flood fill with default BS_NULL DC brush must be a no-op")
		}
		// 显式把 BS_NULL 选为 DC 当前画刷：仍为 no-op。
		nullBrush := p2CreateBrushRec(BS_NULL, p3RefBlack, 0)
		dev = p3Raster(t, blue, nullBrush, p4FloodFillRec(whiteRef, 50, 50))
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("flood fill with selected BS_NULL DC brush must be a no-op")
		}
		// DC 当前为绿色实心画刷：ColorRef 只是边界色，填充色取自 DC 画刷。
		green := p2CreateBrushRec(BS_SOLID, p3RefGreen, 0)
		dev = p3Raster(t, green, p4FloodFillRec(borderRef, 50, 50))
		if got := p3CountColor(dev, p3Green); got != 40000 {
			t.Errorf("flood fill with green DC brush = %d green pixels, want 40000", got)
		}
		if got := p3CountColor(dev, p3White); got != 0 {
			t.Errorf("white pixels = %d, want 0", got)
		}
		// EXTFLOODFILL 同样使用 DC 当前画刷。
		dev = p3Raster(t, green, p4ExtFloodFillRec(p4FloodFillSurface, whiteRef, 50, 50))
		if got := p3CountColor(dev, p3Green); got != 40000 {
			t.Errorf("EXTFLOODFILL with green DC brush = %d green pixels, want 40000", got)
		}
		dev = p3Raster(t, p4ExtFloodFillRec(p4FloodFillSurface, whiteRef, 50, 50))
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("EXTFLOODFILL with default BS_NULL DC brush must be a no-op")
		}
	})

	t.Run("FloodFillHatchBrush", func(t *testing.T) {
		// HS_CROSS 以设备原点为锚：命中 x%8==0 或 y%8==0，200×200 共 200*25 + 200*25 - 25*25 = 9375 像素。
		const hits = 9375
		hatch := p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS)
		dev := p3Raster(t, p2SetBkColorRec(p3RefBlue), hatch, p4FloodFillRec(borderRef, 50, 50))
		if got := p3CountColor(dev, p3Red); got != hits {
			t.Errorf("hatch flood foreground = %d, want %d", got, hits)
		}
		if got := p3CountColor(dev, p3Blue); got != 40000-hits {
			t.Errorf("hatch flood opaque background = %d, want %d", got, 40000-hits)
		}
		if got := p3CountColor(dev, p3White); got != 0 {
			t.Errorf("opaque hatch flood white = %d, want 0 (all pixels replaced)", got)
		}
		p3WantPixel(t, dev, 24, 20, p3Red, "hit (x%8==0)")
		p3WantPixel(t, dev, 20, 24, p3Red, "hit (y%8==0)")
		p3WantPixel(t, dev, 20, 20, p3Blue, "miss gets opaque background")
		p3WantPixel(t, dev, 21, 20, p3Blue, "miss gets opaque background")

		// TRANSPARENT：未命中保持底色但不阻止扩散，仍遍历整个画布。
		dev = p3Raster(t, p2SetBkModeRec(TRANSPARENT), p2SetBkColorRec(p3RefBlue), p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS), p4FloodFillRec(borderRef, 50, 50))
		if got := p3CountColor(dev, p3Red); got != hits {
			t.Errorf("transparent hatch flood foreground = %d, want %d", got, hits)
		}
		if got := p3CountColor(dev, p3Blue); got != 0 {
			t.Errorf("transparent hatch must not paint background: blue = %d", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-hits {
			t.Errorf("transparent hatch flood white = %d, want %d", got, 40000-hits)
		}
		p3WantPixel(t, dev, 24, 20, p3Red, "transparent hatch hit")
		p3WantPixel(t, dev, 21, 20, p3White, "transparent hatch miss keeps canvas")
		p3WantPixel(t, dev, 199, 199, p3White, "transparent hatch miss at far corner also reached")
	})

	t.Run("FloodFillRespectsClip", func(t *testing.T) {
		reg := p4RegionCreateRec(20, 20, 80, 80)
		// 种子在剪裁内：只填充剪裁区域内的白像素，剪裁外不可见、不可穿越。
		dev := p3Raster(t, red, reg, p4SelectClipRegionRec(1), p4FloodFillRec(borderRef, 50, 50))
		if got := p3CountColor(dev, p3Red); got != 3600 {
			t.Errorf("clipped flood red = %d, want 3600", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-3600 {
			t.Errorf("clipped flood white = %d, want %d", got, 40000-3600)
		}
		p4WantAllOutsideWhite(t, dev, [][4]int{{20, 20, 80, 80}}, "clipped flood")

		// 种子在剪裁外：no-op。
		dev = p3Raster(t, red, reg, p4SelectClipRegionRec(1), p4FloodFillRec(borderRef, 10, 10))
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("flood fill seeded outside the clip must be a no-op")
		}

		// 带洞剪裁：环状带宽 x∈[0,30)∪[70,100) 或 y∈[0,30)∪[70,100)；洞为 (30..70)²。
		hole := p4RingRegion(0, 0, 100, 100, 30, 30, 70, 70)

		// 仅带洞剪裁时：种子位于左侧条带，4 邻域沿环带扩散填满 8400 像素，洞内与剪裁外保持白。
		// 种子 (y=15,x=50) 在顶部条带内。
		dev = p3Raster(t, red, hole, p4SelectClipRegionRec(1), p4FloodFillRec(borderRef, 15, 50))
		if got := p3CountColor(dev, p3Red); got != 8400 {
			t.Errorf("hole-clipped flood red = %d, want 8400", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-8400 {
			t.Errorf("hole-clipped flood white = %d, want %d", got, 40000-8400)
		}
		p3WantPixel(t, dev, 50, 50, p3White, "clip hole not painted")
		p3WantPixel(t, dev, 5, 5, p3Red, "clip outer corner painted")
		p3WantPixel(t, dev, 150, 150, p3White, "area outside the clip is not painted")
		p3WantPixel(t, dev, 100, 50, p3White, "just past the clip's right edge stays white")
		p3WantPixel(t, dev, 15, 50, p3Red, "left bar painted")
		p3WantPixel(t, dev, 85, 50, p3Red, "right bar reached through connected clip")
		p3WantPixel(t, dev, 50, 10, p3Red, "top band reached")
		p3WantPixel(t, dev, 50, 90, p3Red, "bottom band reached")

		// 带洞剪裁 + 洞内先铺异色：先在无剪裁时铺一个 150×150 的蓝色方块，再装上带洞剪裁。
		// 剪裁内全部是蓝色，从种子 (15,50) 以黑为边界色开始填充：整个连通环带（包括洞四周）被红覆盖，
		// 洞内蓝色与剪裁外蓝色均不可触及，保持蓝色。
		// 槽位：0 蓝刷、1 红刷、2 带洞区域、3 150×150 方形区域。
		square := p4RegionCreateRec(0, 0, 150, 150)
		recs := [][]byte{blue, red, hole, square,
			p4FillRegionRec(3, 0),
			p4SelectClipRegionRec(2),
			p4FloodFillRec(borderRef, 15, 50),
		}
		dev = p3Raster(t, recs...)
		if got := p3CountColor(dev, p3Red); got != 8400 {
			t.Errorf("clipped flood over blue square red = %d, want 8400", got)
		}
		if got := p3CountColor(dev, p3Blue); got != 150*150-8400 {
			t.Errorf("blue outside the clip = %d, want %d", got, 150*150-8400)
		}
		if got := p3CountColor(dev, p3White); got != 40000-150*150 {
			t.Errorf("white outside the blue square = %d, want %d", got, 40000-150*150)
		}
		p3WantPixel(t, dev, 50, 50, p3Blue, "clip hole keeps the underlying blue")
		p3WantPixel(t, dev, 15, 50, p3Red, "blue bar inside clip is repainted red")
		p3WantPixel(t, dev, 85, 50, p3Red, "blue bar on the right also repainted")
		p3WantPixel(t, dev, 149, 149, p3Blue, "blue square outside the clip is untouched")
		p3WantPixel(t, dev, 160, 160, p3White, "area outside the blue square stays white")
		p4WantAllOutsideWhite(t, dev, [][4]int{{0, 0, 150, 150}}, "region flood inside square")
	})

	t.Run("FloodFillScaledCanvas", func(t *testing.T) {
		// 画布缩放 0.5：逻辑条带 [0,200)×[0,40) 映射为设备 [0,100)×[0,20) 蓝色。
		top := p4RegionCreateRec(0, 0, 200, 40)
		green := p2CreateBrushRec(BS_SOLID, p3RefRed, 0)
		// 槽 0 蓝、槽 1 顶条、槽 2 红（DC 当前）。
		dev := p3RasterLimited(t, 100, 100, blue, top, green, p4FillRegionRec(1, 0), p4FloodFillRec(p3RefBlue, 50, 50))
		if got := p3CountColor(dev, p3Red); got != 8000 {
			t.Errorf("scaled flood red = %d, want 8000", got)
		}
		if got := p3CountColor(dev, p3Blue); got != 2000 {
			t.Errorf("scaled barrier blue = %d, want 2000", got)
		}
		if got := p3CountColor(dev, p3White); got != 0 {
			t.Errorf("scaled flood white = %d, want 0", got)
		}
		p3WantPixel(t, dev, 25, 5, p3Blue, "scaled barrier at device top band")
		p3WantPixel(t, dev, 25, 25, p3Red, "seed logical (50,50) maps to device (25,25)")
		p3WantPixel(t, dev, 25, 24, p3Red, "first pixel below barrier filled")

		// 种子逻辑坐标 (y=10,x=50) 映射到设备 (25,5)，落在蓝色屏障上（种子色==边界色）：no-op。
		dev = p3RasterLimited(t, 100, 100, blue, top, green, p4FillRegionRec(1, 0), p4FloodFillRec(p3RefBlue, 10, 50))
		if got := p3CountColor(dev, p3Red); got != 0 {
			t.Errorf("scaled flood seeded on barrier red = %d, want 0", got)
		}
		if got := p3CountColor(dev, p3White); got != 8000 {
			t.Errorf("scaled canvas white after barrier-seeded fill = %d, want 8000", got)
		}
	})

	t.Run("ExtFloodFillInvalidModeDoesNotPaint", func(t *testing.T) {
		for _, mode := range []uint16{2, 0xFFFF} {
			records := [][]byte{red, p4ExtFloodFillRec(mode, whiteRef, 50, 50)}
			data := p3Canvas(records...)
			dev := NewRasterDevice(720, 720)
			doc := p2Parse(t, data, WithDevice(dev))
			msg := fmt.Sprintf("META_EXTFLOODFILL invalid fill mode %d", mode)
			if got := doc.Diagnostics(); len(got) != 1 || got[0].Message != msg {
				t.Errorf("mode %d diagnostics = %+v, want single %q", mode, got, msg)
			}
			if !p3AllPixelsAre(dev, p3White) {
				t.Errorf("mode %d must not paint anything", mode)
			}
			_, err := NewWMF(data, WithStrict())
			if err == nil || !strings.Contains(err.Error(), msg) {
				t.Errorf("strict mode %d error = %v, want containing %q", mode, err, msg)
			}
		}
	})
}

func p4SuiteSVGRegion(t *testing.T) {
	const (
		svgOpen  = `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="200" height="200" viewBox="0 0 200 200">`
		groupTag = `<g transform="translate(0 200) scale(1 -1)">`
		flip     = `matrix(1 0 0 -1 0 200)`
	)
	red := p2CreateBrushRec(BS_SOLID, p3RefRed, 0)
	blue := p2CreateBrushRec(BS_SOLID, p3RefBlue, 0)
	reg := p4RegionCreateRec(20, 20, 80, 80)
	nullPen := p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack)

	t.Run("FillRegionPath", func(t *testing.T) {
		svg := p3SVG(t, red, reg, p4FillRegionRec(1, 0))
		want := svgOpen + groupTag + `<path d="M20 20 h60 v60 h-60 Z" fill="#ff0000" fill-rule="nonzero" transform="` + flip + `"/></g></svg>`
		if svg != want {
			t.Errorf("FILLREGION SVG =\n%s\nwant\n%s", svg, want)
		}
		p3WantNotContains(t, svg, "<defs>", "solid region fill needs no defs")
		p3WantNotContains(t, svg, "stroke=", "region fill emits no stroke")
	})

	t.Run("FrameRegionPath", func(t *testing.T) {
		const (
			frameCross = "M20 20 h60 v4 h-60 Z M20 24 h4 v52 h-4 Z M76 24 h4 v52 h-4 Z M20 76 h60 v4 h-60 Z"
			frameBars  = "M20 20 h4 v60 h-4 Z M76 20 h4 v60 h-4 Z"
		)
		svg := p3SVG(t, red, reg, p4FrameRegionRec(1, 0, 4, 4))
		want := svgOpen + groupTag + `<path d="` + frameCross + `" fill="#ff0000" fill-rule="nonzero" transform="` + flip + `"/></g></svg>`
		if svg != want {
			t.Errorf("FRAMEREGION SVG =\n%s\nwant\n%s", svg, want)
		}
		// 负的宽高取绝对值，效果与正值一致。
		if neg := p3SVG(t, red, reg, p4FrameRegionRec(1, 0, -4, -4)); neg != svg {
			t.Errorf("FRAMEREGION with negative extents =\n%s\nwant identical to positive extents", neg)
		}
		// Height=0 只画左右两条竖边。
		svg = p3SVG(t, red, reg, p4FrameRegionRec(1, 0, 0, 4))
		want = svgOpen + groupTag + `<path d="` + frameBars + `" fill="#ff0000" fill-rule="nonzero" transform="` + flip + `"/></g></svg>`
		if svg != want {
			t.Errorf("FRAMEREGION height=0 SVG =\n%s\nwant\n%s", svg, want)
		}
		// Width=0 只画上下两条横边。
		p3WantContains(t, p3SVG(t, red, reg, p4FrameRegionRec(1, 0, 4, 0)), `d="M20 20 h60 v4 h-60 Z M20 76 h60 v4 h-60 Z"`, "FRAMEREGION width=0 keeps horizontal bars")
		// 边框厚度覆盖整个区域：整块都是边框。
		if whole := p3SVG(t, red, reg, p4FrameRegionRec(1, 0, 40, 40)); whole != p3SVG(t, red, reg, p4FillRegionRec(1, 0)) {
			t.Errorf("FRAMEREGION with frame thicker than the region =\n%s\nwant the full filled region", whole)
		}
		// 0×0 边框什么都不画，也不产生 <defs>。
		if zero := p3SVG(t, red, reg, p4FrameRegionRec(1, 0, 0, 0)); zero != svgOpen+groupTag+`</g></svg>` {
			t.Errorf("FRAMEREGION 0x0 SVG = %s, want empty drawing group", zero)
		}
	})

	t.Run("FillRegionHatchPatterns", func(t *testing.T) {
		hatch := p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS)
		svg := p3SVG(t, hatch, reg, p4FillRegionRec(1, 0))
		p3WantContains(t, svg, `<defs><pattern id="wmfHatch0" width="8" height="8" patternUnits="userSpaceOnUse"><rect width="8" height="8" fill="#000000"/><path d="M0 0.5 H8 M0.5 0 V8 " fill="none" stroke="#ff0000" stroke-width="1"/></pattern></defs>`, "opaque cross hatch pattern defaults to a black backdrop")
		p3WantContains(t, svg, groupTag+`<path d="M20 20 h60 v60 h-60 Z" fill="url(#wmfHatch0)" fill-rule="nonzero" transform="`+flip+`"/></g></svg>`, "hatch-filled region path")
		p3WantNotContains(t, p3AfterDefs(svg), ` stroke="`, "region path itself is not stroked")

		// TRANSPARENT 背景模式：图案块内没有底色矩形。
		transparent := p3SVG(t, p2SetBkModeRec(TRANSPARENT), p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS), reg, p4FillRegionRec(1, 0))
		p3WantContains(t, transparent, `<pattern id="wmfHatch0" width="8" height="8" patternUnits="userSpaceOnUse"><path d="M0 0.5 H8 M0.5 0 V8 " fill="none" stroke="#ff0000" stroke-width="1"/></pattern>`, "transparent hatch pattern omits the backdrop rect")
		p3WantContains(t, transparent, `fill="url(#wmfHatch0)"`, "transparent hatch still fills with the pattern")
		p3WantNotContains(t, transparent, `<rect width="8" height="8"`, "no tile backdrop when transparent")

		// 背景色来自 DC 的 bkColor。
		blueBg := p3SVG(t, p2SetBkColorRec(p3RefBlue), p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS), reg, p4FillRegionRec(1, 0))
		p3WantContains(t, blueBg, `<rect width="8" height="8" fill="#0000ff"/><path d="M0 0.5 H8 M0.5 0 V8 " fill="none" stroke="#ff0000" stroke-width="1"/>`, "hatch backdrop uses the DC background colour")

		// HS_VERTICAL 使用竖线图块。
		vertical := p3SVG(t, p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_VERTICAL), reg, p4FillRegionRec(1, 0))
		p3WantContains(t, vertical, `stroke="#ff0000" stroke-width="1"/>`, "vertical hatch foreground colour")
		p3WantContains(t, vertical, `<path d="M0.5 0 V8 " fill="none"`, "vertical hatch tile geometry")
	})

	t.Run("FillRegionExplicitBrushVersusPaintRegionDCCurrent", func(t *testing.T) {
		// 槽 0 红刷、槽 1 蓝刷（DC 当前画刷）、槽 2 区域。
		fill := p3SVG(t, red, blue, reg, p4FillRegionRec(2, 0))
		p3WantContains(t, fill, `<path d="M20 20 h60 v60 h-60 Z" fill="#ff0000" fill-rule="nonzero" transform="`+flip+`"/>`, "FILLREGION paints with its explicit brush argument")
		p3WantNotContains(t, fill, "#0000ff", "explicit brush ignores the DC current brush")

		paint := p3SVG(t, red, blue, reg, p4PaintRegionRec(2))
		p3WantContains(t, paint, `<path d="M20 20 h60 v60 h-60 Z" fill="#0000ff" fill-rule="nonzero" transform="`+flip+`"/>`, "PAINTREGION paints with the DC current brush")
		p3WantNotContains(t, paint, "#ff0000", "PAINTREGION does not use the previously created brush")

		// 显式画刷参数可以不是 DC 当前画刷。
		p3WantContains(t, p3SVG(t, red, blue, reg, p4FrameRegionRec(2, 0, 4, 4)), `fill="#ff0000" fill-rule="nonzero"`, "FRAMEREGION uses its explicit brush")
		p3WantContains(t, p3SVG(t, blue, red, reg, p4FrameRegionRec(2, 1, 4, 4)), `fill="#ff0000" fill-rule="nonzero"`, "FRAMEREGION second brush slot")
	})

	t.Run("FillRegionNullAndEmptyAreNoOps", func(t *testing.T) {
		nullBrush := p2CreateBrushRec(BS_NULL, p3RefBlack, 0)
		svg := p3SVG(t, nullBrush, reg, p4FillRegionRec(1, 0))
		if svg != svgOpen+groupTag+`</g></svg>` {
			t.Errorf("FILLREGION with BS_NULL brush SVG = %s, want empty drawing group", svg)
		}
		p3WantNotContains(t, svg, "<path", "BS_NULL brush emits no path")
		p3WantNotContains(t, svg, "<defs>", "BS_NULL brush emits no defs")

		empty := p4RegionCreateScans()
		for label, recs := range map[string][][]byte{
			"fill":  {red, empty, p4FillRegionRec(1, 0)},
			"frame": {red, empty, p4FrameRegionRec(1, 0, 4, 4)},
			"paint": {red, empty, p4PaintRegionRec(1)},
		} {
			got := p3SVG(t, recs...)
			if got != svgOpen+groupTag+`</g></svg>` {
				t.Errorf("%s on empty region SVG = %s, want empty drawing group", label, got)
			}
			p3WantNotContains(t, got, "<path", label+" on empty region emits no path")
		}

		// 全零宽高的退化带同样为空区域。
		degenerate := p4RegionCreateScans(p4ScanPairs(10, 10, 20, 80), p4ScanPairs(10, 20, 30, 30))
		if got := p3SVG(t, red, degenerate, p4PaintRegionRec(1)); got != svgOpen+groupTag+`</g></svg>` {
			t.Errorf("PAINTREGION on degenerate region SVG = %s, want empty drawing group", got)
		}
	})

	t.Run("FillRegionMultiBandHole", func(t *testing.T) {
		hole := p4RingRegion(0, 0, 100, 100, 30, 30, 70, 70)
		svg := p3SVG(t, red, hole, p4FillRegionRec(1, 0))
		want := svgOpen + groupTag + `<path d="M0 0 h100 v30 h-100 Z M0 30 h30 v40 h-30 Z M70 30 h30 v40 h-30 Z M0 70 h100 v30 h-100 Z" fill="#ff0000" fill-rule="nonzero" transform="` + flip + `"/></g></svg>`
		if svg != want {
			t.Errorf("hole FILLREGION SVG =\n%s\nwant\n%s", svg, want)
		}
		// 带洞区域的边框沿每条带的内部边缘侵蚀。
		p3WantContains(t, p3SVG(t, red, hole, p4FrameRegionRec(1, 0, 2, 2)), `fill="#ff0000" fill-rule="nonzero"`, "framed hole region")
		p3WantContains(t, p3SVG(t, red, hole, p4FrameRegionRec(1, 0, 2, 2)), `d="M0 0 h100 v2 h-100 Z`, "framed hole region keeps the outer top edge")
	})

	t.Run("FillRegionRespectsMapping", func(t *testing.T) {
		// MM_ANISOTROPIC：窗口 100×100 → 视口 200×200，逻辑区域放大 2 倍。
		svg := p3SVG(t,
			p2SetMapModeRec(MM_ANISOTROPIC),
			p2SetWindowExtRec(100, 100),
			p2SetViewportExtRec(200, 200),
			red, reg, p4FillRegionRec(1, 0),
		)
		const mappedOpen = `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="100" height="100" viewBox="0 0 100 100">`
		const mappedGroup = `<g transform="translate(0 100) scale(1 -1)">`
		p3WantContains(t, svg, mappedOpen+mappedGroup+`<path d="M40 40 h120 v120 h-120 Z" fill="#ff0000" fill-rule="nonzero" transform="matrix(1 0 0 -1 0 100)"/></g></svg>`, "region coordinates follow the window/viewport mapping")

		// 非均匀映射：SETVIEWPORTEXT 记录的字段顺序是 Y 在前、X 在后，p2SetViewportExtRec(100, 400)
		// 得到视口 400×100，相对 p3Canvas 的窗口 200×200：x 放大 2 倍、y 缩小到一半。
		// 逻辑区域 (20..80)² → 设备 x [40,160)、y [10,40)。
		aniso := p3SVG(t,
			p2SetMapModeRec(MM_ANISOTROPIC),
			p2SetViewportExtRec(100, 400),
			red, reg, p4FillRegionRec(1, 0),
		)
		p3WantContains(t, aniso, svgOpen+groupTag+`<path d="M40 10 h120 v30 h-120 Z" fill="#ff0000" fill-rule="nonzero" transform="`+flip+`"/></g></svg>`, "non-uniform mapping scales each axis independently")
	})

	t.Run("FillRegionMappingRaster", func(t *testing.T) {
		// 同样的非均匀窗口/视口映射在光栅后端把区域画到像素坐标 x[40,160)、y[10,40)。
		dev := p3Raster(t,
			p2SetMapModeRec(MM_ANISOTROPIC),
			p2SetViewportExtRec(100, 400),
			red, reg, p4FillRegionRec(1, 0),
		)
		if got := p3CountColor(dev, p3Red); got != 120*30 {
			t.Errorf("mapped FILLREGION on raster: red pixels = %d, want %d", got, 120*30)
		}
		for _, pt := range [][2]int{{40, 10}, {159, 10}, {40, 39}, {159, 39}, {100, 25}} {
			p3WantPixel(t, dev, pt[0], pt[1], p3Red, "mapped region interior")
		}
		for _, pt := range [][2]int{{39, 10}, {160, 10}, {40, 9}, {40, 40}, {100, 50}, {20, 20}} {
			p3WantPixel(t, dev, pt[0], pt[1], p3White, "outside mapped region")
		}
	})

	t.Run("PatternAndClipShareDefs", func(t *testing.T) {
		hatch := p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS)
		clipReg := p4RegionCreateRec(30, 30, 70, 70)
		svg := p3SVG(t, hatch, clipReg, reg, p4SelectClipRegionRec(1), p4FillRegionRec(2, 0))
		const defs = `<defs><pattern id="wmfHatch0" width="8" height="8" patternUnits="userSpaceOnUse"><rect width="8" height="8" fill="#000000"/><path d="M0 0.5 H8 M0.5 0 V8 " fill="none" stroke="#ff0000" stroke-width="1"/></pattern><clipPath id="wmfClip0" clipPathUnits="userSpaceOnUse"><rect x="30" y="30" width="40" height="40"/></clipPath></defs>`
		if strings.Count(svg, "<defs>") != 1 {
			t.Errorf("pattern and clip must share a single <defs> block: %s", svg)
		}
		want := svgOpen + defs + groupTag + `<path d="M20 20 h60 v60 h-60 Z" fill="url(#wmfHatch0)" fill-rule="nonzero" transform="` + flip + `" clip-path="url(#wmfClip0)"/></g></svg>`
		if svg != want {
			t.Errorf("pattern+clip SVG =\n%s\nwant\n%s", svg, want)
		}

		// 只有剪裁、没有填充图案时也生成 <defs>，且不出现 pattern。
		onlyClip := p3SVG(t, red, clipReg, p4SelectClipRegionRec(1), p3SetPixelRec(p3RefRed, 10, 10))
		p3WantContains(t, onlyClip, `<defs><clipPath id="wmfClip0" clipPathUnits="userSpaceOnUse"><rect x="30" y="30" width="40" height="40"/></clipPath></defs>`, "clip-only defs")
		p3WantNotContains(t, onlyClip, "<pattern", "clip-only output has no pattern")
	})

	t.Run("ClipRegionAttachesToDrawnElements", func(t *testing.T) {
		const clipDef = `<defs><clipPath id="wmfClip0" clipPathUnits="userSpaceOnUse"><rect x="20" y="20" width="60" height="60"/></clipPath></defs>`
		clip := func(t *testing.T, recs ...[]byte) string {
			t.Helper()
			svg := p3SVG(t, append([][]byte{red, reg, p4SelectClipRegionRec(1)}, recs...)...)
			p3WantContains(t, svg, clipDef, "clipPath definition")
			return svg
		}

		svg := clip(t, nullPen, rec(META_RECTANGLE, 150, 150, 0, 0))
		want := svgOpen + clipDef + groupTag + `<path d="M0 0 h150 v150 h-150 Z" fill="#ff0000" fill-rule="evenodd" transform="` + flip + `" clip-path="url(#wmfClip0)"/></g></svg>`
		if svg != want {
			t.Errorf("clipped RECTANGLE SVG =\n%s\nwant\n%s", svg, want)
		}

		svg = clip(t, p3SetPixelRec(p3RefRed, 10, 10))
		want = svgOpen + clipDef + groupTag + `<path d="M10 10 h1 v1 h-1 Z" fill="#ff0000" fill-rule="nonzero" transform="` + flip + `" clip-path="url(#wmfClip0)"/></g></svg>`
		if svg != want {
			t.Errorf("clipped SETPIXEL SVG =\n%s\nwant\n%s", svg, want)
		}

		svg = clip(t, recU32(META_PATBLT, ropPATCOPY, 200, 200, 0, 0))
		want = svgOpen + clipDef + groupTag + `<path d="M0 0 h200 v200 h-200 Z" fill="#ff0000" fill-rule="nonzero" transform="` + flip + `" clip-path="url(#wmfClip0)"/></g></svg>`
		if svg != want {
			t.Errorf("clipped PATBLT SVG =\n%s\nwant\n%s", svg, want)
		}

		svg = clip(t, recU32(META_PATBLT, ropBLACKNESS, 200, 200, 0, 0))
		want = svgOpen + clipDef + groupTag + `<path d="M0 0 h200 v200 h-200 Z" fill="#000000" fill-rule="nonzero" transform="` + flip + `" clip-path="url(#wmfClip0)"/></g></svg>`
		if svg != want {
			t.Errorf("clipped BLACKNESS PATBLT SVG =\n%s\nwant\n%s", svg, want)
		}

		svg = clip(t, p2SetTextColorRec(p3RefRed), p1ExtTextOutValid(38, 10, []byte("MM"), 0, nil, nil))
		want = svgOpen + clipDef + groupTag + `<text x="10" y="38" font-size="12" font-family="Microsoft YaHei" font-weight="normal" font-style="normal" fill="#ff0000" transform="` + flip + ` matrix(12 0 0 -12 0 0)" clip-path="url(#wmfClip0)">MM</text></g></svg>`
		if svg != want {
			t.Errorf("clipped EXTTEXTOUT SVG =\n%s\nwant\n%s", svg, want)
		}

		svg = clip(t, p1StretchDIBRecord(ropSRCCOPY, DIB_RGB_COLORS, [8]int16{8, 8, 0, 0, 150, 150, 0, 0}, p1DIB(8, 8, 24, p4SolidDIB(8, 8, 0, 0, 255))))
		p3WantContains(t, svg, `<image x="0" y="0" width="150" height="150" href="data:image/png;base64,`, "clipped STRETCHDIB image element")
		p3WantContains(t, svg, `"/>`, "image element is self-closing")
		p3WantContains(t, p3AfterDefs(svg), `transform="`+flip+`" clip-path="url(#wmfClip0)"/>`, "image carries the clip-path after its transform")
		if got := strings.Count(svg, "<image "); got != 1 {
			t.Errorf("clipped STRETCHDIB: %d image elements, want 1", got)
		}
	})

	t.Run("ClipRegionMultipleRects", func(t *testing.T) {
		multi := p4RegionCreateScans(
			p4ScanPairs(0, 10, 0, 20, 40, 60),
			p4ScanPairs(10, 20, 10, 30, 50, 70),
		)
		svg := p3SVG(t, red, multi, p4SelectClipRegionRec(1), p3SetPixelRec(p3RefRed, 50, 50))
		p3WantContains(t, svg, `<defs><clipPath id="wmfClip0" clipPathUnits="userSpaceOnUse"><rect x="0" y="0" width="20" height="10"/><rect x="40" y="0" width="20" height="10"/><rect x="10" y="10" width="20" height="10"/><rect x="50" y="10" width="20" height="10"/></clipPath></defs>`, "each region span becomes a clipPath rect")
		p3WantContains(t, p3AfterDefs(svg), `<path d="M50 50 h1 v1 h-1 Z" fill="#ff0000" fill-rule="nonzero" transform="`+flip+`" clip-path="url(#wmfClip0)"/>`, "pixel drawn under the multi-rect clip")
	})

	t.Run("ClipRegionIDLifecycle", func(t *testing.T) {
		other := p4RegionCreateRec(100, 100, 150, 150)
		svg := p3SVG(t,
			red, reg, other,
			p4SelectClipRegionRec(1), p3SetPixelRec(p3RefRed, 10, 10),
			p3SetPixelRec(p3RefRed, 11, 11),
			p4SelectClipRegionRec(2), p3SetPixelRec(p3RefRed, 110, 110),
			p4SelectClipRegionRec(0), p3SetPixelRec(p3RefRed, 5, 5),
			p4SelectClipRegionRec(1), p3SetPixelRec(p3RefRed, 12, 12),
		)
		p3WantContains(t, svg, `<clipPath id="wmfClip0" clipPathUnits="userSpaceOnUse"><rect x="20" y="20" width="60" height="60"/></clipPath>`, "first clip definition")
		p3WantContains(t, svg, `<clipPath id="wmfClip1" clipPathUnits="userSpaceOnUse"><rect x="100" y="100" width="50" height="50"/></clipPath>`, "second clip definition")
		p3WantContains(t, svg, `<clipPath id="wmfClip2" clipPathUnits="userSpaceOnUse"><rect x="20" y="20" width="60" height="60"/></clipPath></defs>`, "re-selecting a region emits a fresh clip definition")
		p3WantNotContains(t, svg, "wmfClip3", "no unnecessary clip definitions")
		after := p3AfterDefs(svg)
		wantOrder := []string{
			"<path d=\"M10 10 h1 v1 h-1 Z\" fill=\"#ff0000\" fill-rule=\"nonzero\" transform=\"" + flip + "\" clip-path=\"url(#wmfClip0)\"/>",
			"<path d=\"M11 11 h1 v1 h-1 Z\" fill=\"#ff0000\" fill-rule=\"nonzero\" transform=\"" + flip + "\" clip-path=\"url(#wmfClip0)\"/>",
			"<path d=\"M110 110 h1 v1 h-1 Z\" fill=\"#ff0000\" fill-rule=\"nonzero\" transform=\"" + flip + "\" clip-path=\"url(#wmfClip1)\"/>",
			"<path d=\"M5 5 h1 v1 h-1 Z\" fill=\"#ff0000\" fill-rule=\"nonzero\" transform=\"" + flip + "\"/>",
			"<path d=\"M12 12 h1 v1 h-1 Z\" fill=\"#ff0000\" fill-rule=\"nonzero\" transform=\"" + flip + "\" clip-path=\"url(#wmfClip2)\"/></g></svg>",
		}
		pos := 0
		for _, w := range wantOrder {
			i := strings.Index(after[pos:], w)
			if i < 0 {
				t.Errorf("clip-path lifecycle: missing %q after offset %d in %s", w, pos, after)
				break
			}
			pos += i + len(w)
		}
		if got := strings.Count(after, "<path "); got != len(wantOrder) {
			t.Errorf("clip-path lifecycle: %d paths, want %d", got, len(wantOrder))
		}
	})

	t.Run("EmptyClipBlocksEverything", func(t *testing.T) {
		empty := p4RegionCreateScans()
		svg := p3SVG(t, red, empty, p4SelectClipRegionRec(1), p3SetPixelRec(p3RefRed, 10, 10))
		want := svgOpen + `<defs><clipPath id="wmfClip0" clipPathUnits="userSpaceOnUse"><rect x="0" y="0" width="0" height="0"/></clipPath></defs>` + groupTag + `<path d="M10 10 h1 v1 h-1 Z" fill="#ff0000" fill-rule="nonzero" transform="` + flip + `" clip-path="url(#wmfClip0)"/></g></svg>`
		if svg != want {
			t.Errorf("empty clip SVG =\n%s\nwant\n%s", svg, want)
		}
		// 空剪裁下的区域填充仍输出带 clip-path 的路径，由 SVG 渲染器丢弃。
		filled := p3SVG(t, red, empty, reg, p4SelectClipRegionRec(1), p4FillRegionRec(2, 0))
		p3WantContains(t, filled, `<path d="M20 20 h60 v60 h-60 Z" fill="#ff0000" fill-rule="nonzero" transform="`+flip+`" clip-path="url(#wmfClip0)"/>`, "region fill under empty clip keeps the clip reference")
	})

	t.Run("ClipSurvivesUnrelatedRecords", func(t *testing.T) {
		// 剪裁安装后，画刷/映射的变化不解除剪裁，后续每种绘制元素都携带 clip-path。
		svg := p3SVG(t,
			red, reg, p4SelectClipRegionRec(1),
			p2SetMapModeRec(MM_ANISOTROPIC), p2SetWindowExtRec(100, 100), p2SetViewportExtRec(200, 200),
			nullPen,
			rec(META_RECTANGLE, 50, 50, 0, 0),
			rec(META_ELLIPSE, 50, 50, 0, 0),
			p3SquareRec(10, 10, 40, 40),
		)
		after := p3AfterDefs(svg)
		if got := strings.Count(after, `clip-path="url(#wmfClip0)"`); got != 3 {
			t.Errorf("clip-path applied to %d elements, want 3:\n%s", got, after)
		}
		p3WantNotContains(t, after, `transform="`+flip+`"/>`, "no unclipped element while an empty-clip-free region is selected")
	})

	t.Run("RasterOnlyRecordsRejectedBySVG", func(t *testing.T) {
		whiteRef := ColorRef{Red: 255, Green: 255, Blue: 255}
		cases := []struct {
			name string
			rec  []byte
			want string
		}{
			{"InvertRegion", p4InvertRegionRec(1), "wmf: META_INVERTREGION requires a raster device; RenderBackend/SVG cannot invert pixels"},
			{"FloodFill", p4FloodFillRec(whiteRef, 50, 50), "wmf: META_FLOODFILL requires a raster device; RenderBackend/SVG cannot flood-fill pixels"},
			{"ExtFloodFill", p4ExtFloodFillRec(p4FloodFillBorder, p3RefBlue, 50, 50), "wmf: META_EXTFLOODFILL requires a raster device; RenderBackend/SVG cannot flood-fill pixels"},
		}
		for _, tc := range cases {
			out, err := RenderToSVG(p3Canvas(red, reg, tc.rec), 200, 200)
			if err == nil || err.Error() != tc.want {
				t.Errorf("%s: RenderToSVG error = %v, want %q", tc.name, err, tc.want)
			}
			if len(out) != 0 {
				t.Errorf("%s: RenderToSVG returned %d bytes alongside the error, want none", tc.name, len(out))
			}
		}
		// 同一批记录在光栅设备上合法：报错只针对无法表达像素级操作的后端。
		// INVERTREGION 反相的是当前位置上的像素：白色画布上区域被反相成黑色。
		dev := p3Raster(t, red, reg, p4InvertRegionRec(1))
		if got := p3CountColor(dev, p3White); got != 36400 {
			t.Errorf("INVERTREGION on a white canvas: white pixels = %d, want %d", got, 36400)
		}
		if got := p3CountColor(dev, p3Black); got != 3600 {
			t.Errorf("INVERTREGION on a white canvas: inverted pixels = %d, want %d", got, 3600)
		}
		p3WantPixel(t, dev, 50, 50, p3Black, "inverted region centre")
		p3WantPixel(t, dev, 10, 10, p3White, "outside inverted region")
		// 在已有红色像素上反相才产生可见差异：红 (255,0,0) 反相为青 (0,255,255)。
		cyan := color.RGBA{R: 0, G: 255, B: 255, A: 255}
		seeded := p3Raster(t, red, reg, p4FillRegionRec(1, 0), p4InvertRegionRec(1))
		if got := p3CountColor(seeded, p3White); got != 36400 {
			t.Errorf("INVERTREGION over red pixels: white pixels = %d, want %d", got, 36400)
		}
		if got := p3CountColor(seeded, cyan); got != 3600 {
			t.Errorf("INVERTREGION over red pixels: inverted pixels = %d, want %d", got, 3600)
		}
		if got := p3CountColor(seeded, p3Red); got != 0 {
			t.Errorf("INVERTREGION over red pixels: red pixels = %d, want 0", got)
		}
		p3WantPixel(t, seeded, 50, 50, cyan, "inverted region centre")
		p3WantPixel(t, seeded, 10, 10, p3White, "outside inverted region")
		// 未选中剪裁时，填充类记录在 SVG 上正常输出。
		if svg := p3SVG(t, red, reg, p4FillRegionRec(1, 0)); !strings.Contains(svg, `<path d="M20 20 h60 v60 h-60 Z"`) {
			t.Errorf("FILLREGION without clip should render on SVG: %s", svg)
		}
	})

	t.Run("RenderToSVGMatchesSVGBackend", func(t *testing.T) {
		recs := [][]byte{p2SetBkColorRec(p3RefBlue), p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS), reg, p4SelectClipRegionRec(1), p4FillRegionRec(1, 0)}
		out, err := RenderToSVG(p3Canvas(recs...), 200, 200)
		if err != nil {
			t.Fatalf("RenderToSVG: unexpected error: %v", err)
		}
		p3WantContains(t, string(out), `<defs><pattern id="wmfHatch0"`, "RenderToSVG includes the hatch pattern")
		p3WantContains(t, string(out), `<clipPath id="wmfClip0" clipPathUnits="userSpaceOnUse"><rect x="20" y="20" width="60" height="60"/></clipPath>`, "RenderToSVG includes the clipPath")
		p3WantContains(t, string(out), `fill="url(#wmfHatch0)" fill-rule="nonzero"`, "RenderToSVG fills with the pattern")
		p3WantContains(t, string(out), `clip-path="url(#wmfClip0)"`, "RenderToSVG references the clipPath")
	})
}

func p4SuiteDeviceErrors(t *testing.T) {
	const (
		clipErr  = "wmf: clip region requires a renderer implementing ClipDevice; refusing to render without clipping"
		hatchErr = "wmf: BS_HATCHED brush requires a renderer implementing HatchFillDevice; refusing to degrade hatched fill to a solid colour"
	)
	red := p2CreateBrushRec(BS_SOLID, p3RefRed, 0)
	hatchCross := p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS)
	nullPen := p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack)
	reg := p4RegionCreateRec(20, 20, 80, 80)
	other := p4RegionCreateRec(100, 100, 150, 150)
	empty := p4RegionCreateScans()

	eqCalls := func(t *testing.T, label string, got, want []string) {
		t.Helper()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: calls =\n%s\nwant\n%s", label, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
	eqEvents := func(t *testing.T, label string, got, want []string) {
		t.Helper()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: events = %v, want %v", label, got, want)
		}
	}

	t.Run("ClipOnPlainRenderDeviceFails", func(t *testing.T) {
		doc := p3Canvas(red, reg, p4SelectClipRegionRec(1), nullPen, rec(META_RECTANGLE, 150, 150, 0, 0), p4FillRegionRec(1, 0))
		onlyFlip := []string{"Concat(1 0 0 -1 0 200)"}

		stub := &p3RecordDevice{}
		if err := PlayOnDevice(doc, stub, 200, 200); err == nil || err.Error() != clipErr {
			t.Errorf("PlayOnDevice error = %v, want %q", err, clipErr)
		}
		eqCalls(t, "plain device with active clip", stub.calls, onlyFlip)

		// 嵌入式回放：NewWMF 本身不报错，错误保留在 RenderBackend.Err 中。
		stub2 := &p3RecordDevice{}
		rb := NewRenderBackend(stub2)
		if _, err := NewWMF(doc, WithDevice(rb)); err != nil {
			t.Fatalf("NewWMF(embedded backend): unexpected error: %v", err)
		}
		if rb.Err() == nil || rb.Err().Error() != clipErr {
			t.Errorf("embedded backend Err = %v, want %q", rb.Err(), clipErr)
		}
		eqCalls(t, "embedded backend with active clip", stub2.calls, onlyFlip)

		// 解除剪裁后绘制恢复：失败状态不阻塞后续记录，Err 仍保留首个语义错误。
		stub3 := &p3RecordDevice{}
		recovered := p3Canvas(red, reg, p4SelectClipRegionRec(1), p4FillRegionRec(1, 0), p4SelectClipRegionRec(0), p3SetPixelRec(p3RefRed, 10, 10))
		if err := PlayOnDevice(recovered, stub3, 200, 200); err == nil || err.Error() != clipErr {
			t.Errorf("PlayOnDevice after clearing clip: error = %v, want first error %q", err, clipErr)
		}
		eqCalls(t, "clip cleared later", stub3.calls, []string{
			"Concat(1 0 0 -1 0 200)",
			"SetFillRGB(1 0 0)",
			"Rect(10 10 1 1)",
			"Fill(false)",
		})
		// 未实际启用剪裁的文档在普通设备上完全正常。
		stub4 := &p3RecordDevice{}
		if err := PlayOnDevice(p3Canvas(red, reg, p4SelectClipRegionRec(1), p4SelectClipRegionRec(0), p3SetPixelRec(p3RefRed, 10, 10)), stub4, 200, 200); err != nil {
			t.Errorf("PlayOnDevice with clip cleared before drawing: unexpected error: %v", err)
		}
		eqCalls(t, "clip cleared before drawing", stub4.calls, []string{
			"Concat(1 0 0 -1 0 200)",
			"SetFillRGB(1 0 0)",
			"Rect(10 10 1 1)",
			"Fill(false)",
		})
	})

	t.Run("ClipSyncOnClipDevice", func(t *testing.T) {
		pixelCalls := []string{
			"Concat(1 0 0 -1 0 200)",
			"SetFillRGB(1 0 0)",
			"Rect(10 10 1 1)",
			"Fill(false)",
		}

		// 无剪裁的文档：设备在开始回放时收到一次 ClearClip，之后不再重复下发。
		d := newP4ClipRecordDevice()
		if err := PlayOnDevice(p3Canvas(p3SetPixelRec(p3RefRed, 10, 10)), d, 200, 200); err != nil {
			t.Fatalf("PlayOnDevice without clip: unexpected error: %v", err)
		}
		eqEvents(t, "no clip", d.events, []string{"ClearClip()"})
		if d.clears != 1 || len(d.rectSets) != 0 {
			t.Errorf("no clip: clears=%d rectSets=%v, want 1 and none", d.clears, d.rectSets)
		}
		eqCalls(t, "no clip", d.calls, pixelCalls)

		// 选中区域后只同步一次剪裁矩形，后续填充/边框/擦除/像素共享同一剪裁引用。
		d = newP4ClipRecordDevice()
		doc := p3Canvas(red, reg, p4SelectClipRegionRec(1), p4FillRegionRec(1, 0), p4FrameRegionRec(1, 0, 4, 4), p4PaintRegionRec(1), p3SetPixelRec(p3RefRed, 10, 10))
		if err := PlayOnDevice(doc, d, 200, 200); err != nil {
			t.Fatalf("PlayOnDevice with clip: unexpected error: %v", err)
		}
		eqEvents(t, "active clip", d.events, []string{"ClearClip()", "SetClipRects([[20 20 80 80]])"})
		if d.clears != 1 || len(d.rectSets) != 1 {
			t.Fatalf("active clip: clears=%d len(rectSets)=%d, want 1 and 1", d.clears, len(d.rectSets))
		}
		if !reflect.DeepEqual(d.rectSets[0], [][4]float64{{20, 20, 80, 80}}) {
			t.Errorf("clip rects = %v, want [[20 20 80 80]]", d.rectSets[0])
		}
		eqCalls(t, "active clip", d.calls, []string{
			"Concat(1 0 0 -1 0 200)",
			"SetFillRGB(1 0 0)",
			"Rect(20 20 60 60)",
			"Fill(false)",
			"SetFillRGB(1 0 0)",
			"Rect(20 20 60 4)",
			"Rect(20 24 4 52)",
			"Rect(76 24 4 52)",
			"Rect(20 76 60 4)",
			"Fill(false)",
			"SetFillRGB(1 0 0)",
			"Rect(20 20 60 60)",
			"Fill(false)",
			"SetFillRGB(1 0 0)",
			"Rect(10 10 1 1)",
			"Fill(false)",
		})

		// 切换区域、清除剪裁、再次选回：每次引用变化都重新同步。
		d = newP4ClipRecordDevice()
		doc = p3Canvas(red, reg, other,
			p4SelectClipRegionRec(1), p3SetPixelRec(p3RefRed, 10, 10),
			p4SelectClipRegionRec(2), p3SetPixelRec(p3RefRed, 110, 110),
			p4SelectClipRegionRec(0), p3SetPixelRec(p3RefRed, 5, 5),
			p4SelectClipRegionRec(1), p3SetPixelRec(p3RefRed, 12, 12),
		)
		if err := PlayOnDevice(doc, d, 200, 200); err != nil {
			t.Fatalf("PlayOnDevice clip switching: unexpected error: %v", err)
		}
		eqEvents(t, "clip switching", d.events, []string{
			"ClearClip()",
			"SetClipRects([[20 20 80 80]])",
			"SetClipRects([[100 100 150 150]])",
			"ClearClip()",
			"SetClipRects([[20 20 80 80]])",
		})
		if d.clears != 2 || len(d.rectSets) != 3 {
			t.Errorf("clip switching: clears=%d len(rectSets)=%d, want 2 and 3", d.clears, len(d.rectSets))
		}

		// SAVEDC/RESTOREDC 恢复剪裁指针后重新下发被恢复的矩形集合。
		d = newP4ClipRecordDevice()
		doc = p3Canvas(red, reg, other,
			p4SelectClipRegionRec(1), p2SaveDCRec(),
			p4SelectClipRegionRec(2), p3SetPixelRec(p3RefRed, 110, 110),
			p2RestoreDCRec(1), p3SetPixelRec(p3RefRed, 10, 10),
		)
		if err := PlayOnDevice(doc, d, 200, 200); err != nil {
			t.Fatalf("PlayOnDevice clip SAVEDC/RESTOREDC: unexpected error: %v", err)
		}
		eqEvents(t, "clip SAVEDC/RESTOREDC", d.events, []string{
			"ClearClip()",
			"SetClipRects([[100 100 150 150]])",
			"SetClipRects([[20 20 80 80]])",
		})

		// 空区域选中后安装的是非 nil 的空剪裁：下发空矩形集合，绘制仍照常提交给设备。
		d = newP4ClipRecordDevice()
		if err := PlayOnDevice(p3Canvas(red, empty, p4SelectClipRegionRec(1), p3SetPixelRec(p3RefRed, 10, 10)), d, 200, 200); err != nil {
			t.Fatalf("PlayOnDevice empty clip: unexpected error: %v", err)
		}
		eqEvents(t, "empty clip", d.events, []string{"ClearClip()", "SetClipRects([])"})
		if len(d.rectSets) != 1 || len(d.rectSets[0]) != 0 {
			t.Errorf("empty clip: rectSets = %v, want one empty set", d.rectSets)
		}
		eqCalls(t, "empty clip", d.calls, pixelCalls)
	})

	t.Run("ClipWithRectangleAndPatBlts", func(t *testing.T) {
		run := func(t *testing.T, doc []byte, wantCalls []string) {
			t.Helper()
			d := newP4ClipRecordDevice()
			if err := PlayOnDevice(doc, d, 200, 200); err != nil {
				t.Fatalf("PlayOnDevice: unexpected error: %v", err)
			}
			eqEvents(t, "clip sync", d.events, []string{"ClearClip()", "SetClipRects([[20 20 80 80]])"})
			eqCalls(t, "clipped drawing", d.calls, wantCalls)
		}

		run(t,
			p3Canvas(red, reg, p4SelectClipRegionRec(1), nullPen, rec(META_RECTANGLE, 150, 150, 0, 0)),
			[]string{
				"Concat(1 0 0 -1 0 200)",
				"Rect(0 0 150 150)",
				"SetFillRGB(1 0 0)",
				"Fill(true)",
			})
		run(t,
			p3Canvas(red, reg, p4SelectClipRegionRec(1), recU32(META_PATBLT, ropPATCOPY, 200, 200, 0, 0)),
			[]string{
				"Concat(1 0 0 -1 0 200)",
				"SetFillRGB(1 0 0)",
				"Rect(0 0 200 200)",
				"Fill(false)",
			})
		run(t,
			p3Canvas(red, reg, p4SelectClipRegionRec(1), recU32(META_PATBLT, ropBLACKNESS, 200, 200, 0, 0)),
			[]string{
				"Concat(1 0 0 -1 0 200)",
				"SetFillRGB(0 0 0)",
				"Rect(0 0 200 200)",
				"Fill(false)",
			})
		run(t,
			p3Canvas(red, reg, p4SelectClipRegionRec(1), recU32(META_PATBLT, ropWHITENESS, 200, 200, 0, 0)),
			[]string{
				"Concat(1 0 0 -1 0 200)",
				"SetFillRGB(1 1 1)",
				"Rect(0 0 200 200)",
				"Fill(false)",
			})
	})

	t.Run("HatchOnPlainDeviceFails", func(t *testing.T) {
		doc := p3Canvas(hatchCross, reg, p4FillRegionRec(1, 0))
		onlyFlip := []string{"Concat(1 0 0 -1 0 200)"}

		stub := &p3RecordDevice{}
		if err := PlayOnDevice(doc, stub, 200, 200); err == nil || err.Error() != hatchErr {
			t.Errorf("PlayOnDevice error = %v, want %q", err, hatchErr)
		}
		eqCalls(t, "hatch on plain device", stub.calls, onlyFlip)

		stub2 := &p3RecordDevice{}
		rb := NewRenderBackend(stub2)
		if _, err := NewWMF(doc, WithDevice(rb)); err != nil {
			t.Fatalf("NewWMF(embedded backend): unexpected error: %v", err)
		}
		if rb.Err() == nil || rb.Err().Error() != hatchErr {
			t.Errorf("embedded backend Err = %v, want %q", rb.Err(), hatchErr)
		}
		eqCalls(t, "hatch on embedded backend", stub2.calls, onlyFlip)

		out, err := RenderToSVG(doc, 200, 200)
		if err != nil {
			t.Fatalf("RenderToSVG: unexpected error: %v", err)
		}
		p3WantContains(t, string(out), `fill="url(#wmfHatch0)"`, "SVG still renders hatched region fill")

		// PAINTREGION 使用 DC 当前画刷（此处为 hatch）；FRAMEREGION 使用显式 hatch 画刷：两者同样显式报错。
		for _, tc := range []struct {
			name string
			rec  []byte
		}{
			{"PaintRegionDCCurrentHatch", p4PaintRegionRec(1)},
			{"FrameRegionExplicitHatch", p4FrameRegionRec(1, 0, 4, 4)},
		} {
			stub := &p3RecordDevice{}
			if err := PlayOnDevice(p3Canvas(hatchCross, reg, tc.rec), stub, 200, 200); err == nil || err.Error() != hatchErr {
				t.Errorf("%s: PlayOnDevice error = %v, want %q", tc.name, err, hatchErr)
			}
			eqCalls(t, tc.name, stub.calls, onlyFlip)
		}

		// 对照：显式传入实心画刷时不受 DC 当前 hatch 画刷影响（槽：0=hatch，1=red，2=区域）。
		stub3 := &p3RecordDevice{}
		if err := PlayOnDevice(p3Canvas(hatchCross, red, reg, p4FillRegionRec(2, 1)), stub3, 200, 200); err != nil {
			t.Errorf("FILLREGION with explicit solid brush: unexpected error: %v", err)
		}
		eqCalls(t, "explicit solid brush", stub3.calls, []string{
			"Concat(1 0 0 -1 0 200)",
			"SetFillRGB(1 0 0)",
			"Rect(20 20 60 60)",
			"Fill(false)",
		})
	})

	t.Run("HatchOnHatchDeviceDelegates", func(t *testing.T) {
		h := newP4HatchClipDevice()
		if err := PlayOnDevice(p3Canvas(hatchCross, reg, p4FillRegionRec(1, 0)), h, 200, 200); err != nil {
			t.Fatalf("PlayOnDevice: unexpected error: %v", err)
		}
		if !reflect.DeepEqual(h.hatchCalls, []string{"SetHatchFill(4 {255 0 0 255} {0 0 0 255} true)"}) {
			t.Errorf("hatch calls = %v, want opaque red-on-black cross", h.hatchCalls)
		}
		p3WantNotContains(t, h.joined(), "SetFillRGB(", "hatch fill must not set a solid fill colour")
		eqCalls(t, "hatch region fill", h.calls, []string{
			"Concat(1 0 0 -1 0 200)",
			"Rect(20 20 60 60)",
			"Fill(false)",
		})
		eqEvents(t, "hatch without clip", h.events, []string{"ClearClip()"})
		if len(h.rectSets) != 0 {
			t.Errorf("hatch without clip: rectSets = %v, want none", h.rectSets)
		}

		variants := []struct {
			name  string
			pre   [][]byte
			rec   []byte
			want  string
			calls []string
		}{
			{
				"TransparentBackgroundMode",
				[][]byte{p2SetBkModeRec(TRANSPARENT), hatchCross, reg},
				p4FillRegionRec(1, 0),
				"SetHatchFill(4 {255 0 0 255} {0 0 0 255} false)",
				[]string{"Concat(1 0 0 -1 0 200)", "Rect(20 20 60 60)", "Fill(false)"},
			},
			{
				"BlueBackdropFromBkColor",
				[][]byte{p2SetBkColorRec(p3RefBlue), hatchCross, reg},
				p4FillRegionRec(1, 0),
				"SetHatchFill(4 {255 0 0 255} {0 0 255 255} true)",
				[]string{"Concat(1 0 0 -1 0 200)", "Rect(20 20 60 60)", "Fill(false)"},
			},
			{
				"VerticalHatchStyle",
				[][]byte{p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_VERTICAL), reg},
				p4FillRegionRec(1, 0),
				"SetHatchFill(1 {255 0 0 255} {0 0 0 255} true)",
				[]string{"Concat(1 0 0 -1 0 200)", "Rect(20 20 60 60)", "Fill(false)"},
			},
			{
				"FrameRegionExplicitHatch",
				[][]byte{hatchCross, reg},
				p4FrameRegionRec(1, 0, 4, 4),
				"SetHatchFill(4 {255 0 0 255} {0 0 0 255} true)",
				[]string{
					"Concat(1 0 0 -1 0 200)",
					"Rect(20 20 60 4)",
					"Rect(20 24 4 52)",
					"Rect(76 24 4 52)",
					"Rect(20 76 60 4)",
					"Fill(false)",
				},
			},
			{
				"PaintRegionDCCurrentHatch",
				[][]byte{hatchCross, reg},
				p4PaintRegionRec(1),
				"SetHatchFill(4 {255 0 0 255} {0 0 0 255} true)",
				[]string{"Concat(1 0 0 -1 0 200)", "Rect(20 20 60 60)", "Fill(false)"},
			},
		}
		for _, tc := range variants {
			t.Run(tc.name, func(t *testing.T) {
				h := newP4HatchClipDevice()
				recs := append(append([][]byte(nil), tc.pre...), tc.rec)
				if err := PlayOnDevice(p3Canvas(recs...), h, 200, 200); err != nil {
					t.Fatalf("PlayOnDevice: unexpected error: %v", err)
				}
				if !reflect.DeepEqual(h.hatchCalls, []string{tc.want}) {
					t.Errorf("hatch calls = %v, want [%s]", h.hatchCalls, tc.want)
				}
				p3WantNotContains(t, h.joined(), "SetFillRGB(", "hatch fill must not set a solid fill colour")
				eqCalls(t, tc.name, h.calls, tc.calls)
			})
		}

		// 带剪裁的 hatch 区域填充：先同步剪裁，再走 hatch 委托。
		h = newP4HatchClipDevice()
		doc := p3Canvas(red, hatchCross, reg, p4SelectClipRegionRec(2), p4FillRegionRec(2, 1), p4FrameRegionRec(2, 1, 4, 4))
		if err := PlayOnDevice(doc, h, 200, 200); err != nil {
			t.Fatalf("PlayOnDevice(clipped hatch): unexpected error: %v", err)
		}
		eqEvents(t, "clipped hatch", h.events, []string{"ClearClip()", "SetClipRects([[20 20 80 80]])"})
		wantHatch := []string{
			"SetHatchFill(4 {255 0 0 255} {0 0 0 255} true)",
			"SetHatchFill(4 {255 0 0 255} {0 0 0 255} true)",
		}
		if !reflect.DeepEqual(h.hatchCalls, wantHatch) {
			t.Errorf("clipped hatch calls = %v, want %v", h.hatchCalls, wantHatch)
		}
		p3WantNotContains(t, h.joined(), "SetFillRGB(", "hatch fill must not set a solid fill colour")

		// BS_NULL：显式传入、DC 当前画刷、以及空/退化区域都不产生任何填充调用。
		nullBrush := p2CreateBrushRec(BS_NULL, p3RefRed, 0)
		noPaint := [][][]byte{
			{p2CreateBrushRec(BS_NULL, p3RefRed, 0), reg, p4FillRegionRec(1, 0)},
			{p2CreateBrushRec(BS_NULL, p3RefRed, 0), reg, p4FrameRegionRec(1, 0, 4, 4)},
			{red, nullBrush, reg, p4FillRegionRec(2, 1), p4FrameRegionRec(2, 1, 4, 4)},
			{p2CreateBrushRec(BS_NULL, p3RefRed, 0), reg, p4PaintRegionRec(1)},
			{hatchCross, empty, p4FillRegionRec(1, 0), p4FrameRegionRec(1, 0, 4, 4)},
			{hatchCross, reg, p4FrameRegionRec(1, 0, 0, 0)},
			{hatchCross, empty, p4FillRegionRec(1, 0)},
		}
		for i, recs := range noPaint {
			h := newP4HatchClipDevice()
			if err := PlayOnDevice(p3Canvas(recs...), h, 200, 200); err != nil {
				t.Errorf("case %d: PlayOnDevice: unexpected error: %v", i, err)
			}
			if len(h.hatchCalls) != 0 {
				t.Errorf("case %d: hatch calls = %v, want none", i, h.hatchCalls)
			}
			eqCalls(t, fmt.Sprintf("no-paint case %d", i), h.calls, []string{"Concat(1 0 0 -1 0 200)"})
		}
	})

	t.Run("LightweightDevicesHandleRegionRecords", func(t *testing.T) {
		records := [][]byte{
			red, reg,
			p4FillRegionRec(1, 0), p4FrameRegionRec(1, 0, 4, 4), p4PaintRegionRec(1),
			p4InvertRegionRec(1),
			p4FloodFillRec(p3RefBlack, 50, 50),
			p4ExtFloodFillRec(p4FloodFillBorder, p3RefBlue, 50, 50),
			p4OffsetClipRgnRec(1, 1),
			p4SelectClipRegionRec(0),
		}
		data := p3Canvas(records...)

		if _, err := NewWMF(data); err != nil {
			t.Errorf("NewWMF(default empty device): unexpected error: %v", err)
		}
		if _, err := NewWMF(data, WithDevice(NewBitmapCollector(200, 200))); err != nil {
			t.Errorf("NewWMF(BitmapCollector): unexpected error: %v", err)
		}

		var buf bytes.Buffer
		s := NewSvg(&buf)
		if _, err := NewWMF(data, WithDevice(s)); err != nil {
			t.Errorf("NewWMF(Svg wrapper): unexpected error: %v", err)
		}
		if buf.Len() == 0 {
			t.Error("Svg wrapper wrote no output for region records")
		} else {
			p3WantContains(t, buf.String(), `<svg `, "Svg wrapper output")
		}

		img, err := RenderToImage(data, 200, 200)
		if err != nil || img == nil {
			t.Errorf("RenderToImage(region records) = (%v, %v), want image and no error", img, err)
		}

		// 仅含矢量可表达记录时，RenderToSVG 正常输出路径。
		svgRecords := [][]byte{red, reg, p4FillRegionRec(1, 0), p4FrameRegionRec(1, 0, 4, 4), p4PaintRegionRec(1)}
		out, err := RenderToSVG(p3Canvas(svgRecords...), 200, 200)
		if err != nil {
			t.Fatalf("RenderToSVG(region records): unexpected error: %v", err)
		}
		p3WantContains(t, string(out), `<svg `, "SVG root element")
		p3WantContains(t, string(out), `<path `, "SVG region paths")
		p3WantContains(t, string(out), `M20 20 h60 v60 h-60 Z`, "SVG filled region outline")
		p3WantNotContains(t, string(out), "wmfClip", "no clip selected, so no clip definitions")
	})
}
