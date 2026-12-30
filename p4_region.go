package wmf

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image/color"
	"math"
	"sort"
)

// P4：区域对象、区域几何运算与剪裁语义。
// 区域用有序、互不相交的水平带（band）表示；每个带内是一组互不相交的半开区间 [x0,x1)。
// 所有区域值在构造后不再修改，因此可安全地由 SAVEDC/RESTOREDC 共享。

type p4Span struct {
	x0, x1 float64
}

type p4Band struct {
	y0, y1 float64
	spans  []p4Span
}

type p4Region struct {
	bands []p4Band
}

const (
	p4FloodFillBorder  = 0x0000
	p4FloodFillSurface = 0x0001
)

func p4SortedUnique(v []float64) []float64 {
	if len(v) == 0 {
		return nil
	}
	sort.Float64s(v)
	out := v[:1]
	for _, x := range v[1:] {
		if x != out[len(out)-1] {
			out = append(out, x)
		}
	}
	return out
}

func p4SpansEqual(a, b []p4Span) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// p4MergeSpans sorts and merges overlapping or touching half-open intervals.
func p4MergeSpans(spans []p4Span) []p4Span {
	if len(spans) == 0 {
		return nil
	}
	cp := append([]p4Span(nil), spans...)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].x0 != cp[j].x0 {
			return cp[i].x0 < cp[j].x0
		}
		return cp[i].x1 < cp[j].x1
	})
	out := make([]p4Span, 0, len(cp))
	for _, sp := range cp {
		if sp.x1 <= sp.x0 {
			continue
		}
		if n := len(out); n == 0 || sp.x0 > out[n-1].x1 {
			out = append(out, sp)
		} else if sp.x1 > out[n-1].x1 {
			out[n-1].x1 = sp.x1
		}
	}
	return out
}

func p4SpanUnion(a, b []p4Span) []p4Span {
	all := make([]p4Span, 0, len(a)+len(b))
	all = append(all, a...)
	all = append(all, b...)
	return p4MergeSpans(all)
}

func p4SpanIntersect(a, b []p4Span) []p4Span {
	var out []p4Span
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		lo := math.Max(a[i].x0, b[j].x0)
		hi := math.Min(a[i].x1, b[j].x1)
		if lo < hi {
			out = append(out, p4Span{lo, hi})
		}
		if a[i].x1 < b[j].x1 {
			i++
		} else {
			j++
		}
	}
	return out
}

func p4SpanDifference(a, b []p4Span) []p4Span {
	out := make([]p4Span, 0, len(a))
	for _, sp := range a {
		cur := sp.x0
		for _, cut := range b {
			if cut.x1 <= cur {
				continue
			}
			if cut.x0 >= sp.x1 {
				break
			}
			if cut.x0 > cur {
				out = append(out, p4Span{cur, cut.x0})
			}
			if cut.x1 > cur {
				cur = cut.x1
			}
			if cur >= sp.x1 {
				break
			}
		}
		if cur < sp.x1 {
			out = append(out, p4Span{cur, sp.x1})
		}
	}
	return out
}

// p4NormalizeBands 把任意可能重叠的带集合规范化为有序、互不相交、相邻同形带合并的表示。
func p4NormalizeBands(in []p4Band) p4Region {
	var ys []float64
	for _, b := range in {
		if b.y1 > b.y0 {
			ys = append(ys, b.y0, b.y1)
		}
	}
	if len(ys) == 0 {
		return p4Region{}
	}
	ys = p4SortedUnique(ys)
	var out []p4Band
	for i := 0; i+1 < len(ys); i++ {
		y0, y1 := ys[i], ys[i+1]
		if y1 <= y0 {
			continue
		}
		mid := y0 + (y1-y0)/2
		var raw []p4Span
		for _, b := range in {
			if b.y1 <= b.y0 || mid < b.y0 || mid >= b.y1 {
				continue
			}
			raw = append(raw, b.spans...)
		}
		spans := p4MergeSpans(raw)
		if len(spans) == 0 {
			continue
		}
		if n := len(out); n > 0 && out[n-1].y1 == y0 && p4SpansEqual(out[n-1].spans, spans) {
			out[n-1].y1 = y1
			continue
		}
		out = append(out, p4Band{y0: y0, y1: y1, spans: spans})
	}
	if len(out) == 0 {
		return p4Region{}
	}
	return p4Region{bands: out}
}

func p4RectRegion(x0, y0, x1, y1 float64) p4Region {
	if x1 <= x0 || y1 <= y0 {
		return p4Region{}
	}
	return p4Region{bands: []p4Band{{y0: y0, y1: y1, spans: []p4Span{{x0: x0, x1: x1}}}}}
}

func (r p4Region) isEmpty() bool { return len(r.bands) == 0 }

func (r p4Region) spansAt(y float64) []p4Span {
	for _, b := range r.bands {
		if y >= b.y0 && y < b.y1 {
			return b.spans
		}
	}
	return nil
}

func (r p4Region) combine(o p4Region, op func(a, b []p4Span) []p4Span) p4Region {
	var ys []float64
	for _, b := range r.bands {
		ys = append(ys, b.y0, b.y1)
	}
	for _, b := range o.bands {
		ys = append(ys, b.y0, b.y1)
	}
	ys = p4SortedUnique(ys)
	var out []p4Band
	for i := 0; i+1 < len(ys); i++ {
		y0, y1 := ys[i], ys[i+1]
		if y1 <= y0 {
			continue
		}
		mid := y0 + (y1-y0)/2
		spans := op(r.spansAt(mid), o.spansAt(mid))
		if len(spans) == 0 {
			continue
		}
		if n := len(out); n > 0 && out[n-1].y1 == y0 && p4SpansEqual(out[n-1].spans, spans) {
			out[n-1].y1 = y1
			continue
		}
		out = append(out, p4Band{y0: y0, y1: y1, spans: spans})
	}
	if len(out) == 0 {
		return p4Region{}
	}
	return p4Region{bands: out}
}

func (r p4Region) union(o p4Region) p4Region {
	if r.isEmpty() {
		return o
	}
	if o.isEmpty() {
		return r
	}
	return r.combine(o, p4SpanUnion)
}

func (r p4Region) intersect(o p4Region) p4Region {
	if r.isEmpty() || o.isEmpty() {
		return p4Region{}
	}
	return r.combine(o, p4SpanIntersect)
}

func (r p4Region) difference(o p4Region) p4Region {
	if r.isEmpty() {
		return p4Region{}
	}
	if o.isEmpty() {
		return r
	}
	return r.combine(o, p4SpanDifference)
}

func (r p4Region) offset(dx, dy float64) p4Region {
	if r.isEmpty() {
		return p4Region{}
	}
	if dx == 0 && dy == 0 {
		return r
	}
	bands := make([]p4Band, 0, len(r.bands))
	for _, b := range r.bands {
		spans := make([]p4Span, len(b.spans))
		for i, sp := range b.spans {
			spans[i] = p4Span{sp.x0 + dx, sp.x1 + dx}
		}
		bands = append(bands, p4Band{y0: b.y0 + dy, y1: b.y1 + dy, spans: spans})
	}
	return p4Region{bands: bands}
}

func (r p4Region) bounds() (x0, y0, x1, y1 float64, ok bool) {
	for i, b := range r.bands {
		if i == 0 {
			x0, y0, x1, y1, ok = math.Inf(1), b.y0, math.Inf(-1), b.y1, true
			if len(b.spans) == 0 {
				continue
			}
			x0, x1 = b.spans[0].x0, b.spans[len(b.spans)-1].x1
			continue
		}
		if b.y0 < y0 {
			y0 = b.y0
		}
		if b.y1 > y1 {
			y1 = b.y1
		}
		if len(b.spans) > 0 {
			if b.spans[0].x0 < x0 {
				x0 = b.spans[0].x0
			}
			if last := b.spans[len(b.spans)-1].x1; last > x1 {
				x1 = last
			}
		}
	}
	return
}

// containsPoint 判断点是否位于区域内；区域边界按 [左,右)×[上,下) 半开规则处理。
func (r p4Region) containsPoint(x, y float64) bool {
	lo, hi := 0, len(r.bands)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if r.bands[mid].y1 <= y {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo >= len(r.bands) {
		return false
	}
	b := r.bands[lo]
	if y < b.y0 {
		return false
	}
	for _, sp := range b.spans {
		if x < sp.x0 {
			return false
		}
		if x < sp.x1 {
			return true
		}
	}
	return false
}

// rects 返回覆盖区域的互不相交矩形集合，元素为 {left, top, right, bottom}。
func (r p4Region) rects() [][4]float64 {
	n := 0
	for _, b := range r.bands {
		n += len(b.spans)
	}
	out := make([][4]float64, 0, n)
	for _, b := range r.bands {
		for _, sp := range b.spans {
			out = append(out, [4]float64{sp.x0, b.y0, sp.x1, b.y1})
		}
	}
	return out
}

func p4SpansContainX(spans []p4Span, x float64) bool {
	for _, sp := range spans {
		if x >= sp.x0 && x < sp.x1 {
			return true
		}
	}
	return false
}

// p4ErodeRegion 按 (dx,dy) 做轴向矩形结构元素的内缩（形态学腐蚀）：
// 结果中的每个点满足其上下左右 dx/dy 邻域仍位于原区域内。
func p4ErodeRegion(r p4Region, dx, dy float64) p4Region {
	if r.isEmpty() {
		return p4Region{}
	}
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	var hbands []p4Band
	for _, b := range r.bands {
		var spans []p4Span
		for _, sp := range b.spans {
			if sp.x0+dx < sp.x1-dx {
				spans = append(spans, p4Span{sp.x0 + dx, sp.x1 - dx})
			}
		}
		if len(spans) > 0 {
			hbands = append(hbands, p4Band{y0: b.y0, y1: b.y1, spans: spans})
		}
	}
	if len(hbands) == 0 {
		return p4Region{}
	}
	if dy == 0 {
		return p4NormalizeBands(hbands)
	}
	var xs []float64
	for _, b := range hbands {
		for _, sp := range b.spans {
			xs = append(xs, sp.x0, sp.x1)
		}
	}
	xs = p4SortedUnique(xs)
	var rects []p4Band
	for i := 0; i+1 < len(xs); i++ {
		xa, xb := xs[i], xs[i+1]
		if xb <= xa {
			continue
		}
		mid := xa + (xb-xa)/2
		var ivs []p4Span
		for _, b := range hbands {
			if p4SpansContainX(b.spans, mid) {
				ivs = append(ivs, p4Span{b.y0, b.y1})
			}
		}
		ivs = p4MergeSpans(ivs)
		for _, iv := range ivs {
			ya, yb := iv.x0+dy, iv.x1-dy
			if yb > ya {
				rects = append(rects, p4Band{y0: ya, y1: yb, spans: []p4Span{{x0: xa, x1: xb}}})
			}
		}
	}
	return p4NormalizeBands(rects)
}

// p4FrameRegion 返回区域的内侧边框：FrameRgn 的边框位于区域内部，
// dx 为左右竖向笔画厚度，dy 为上下横向笔画厚度。
func p4FrameRegion(r p4Region, dx, dy float64) p4Region {
	if r.isEmpty() {
		return p4Region{}
	}
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	if dx == 0 && dy == 0 {
		return p4Region{}
	}
	return r.difference(p4ErodeRegion(r, dx, dy))
}

// p4RegionToDevice 把逻辑坐标区域转换为设备坐标区域（含映射模式与画布缩放）。
func p4RegionToDevice(w *WMF, r p4Region) p4Region {
	if w == nil || r.isEmpty() {
		return p4Region{}
	}
	bands := make([]p4Band, 0, len(r.bands))
	for _, b := range r.bands {
		ya := w.toAbsoluteY(b.y0)
		yb := w.toAbsoluteY(b.y1)
		if yb < ya {
			ya, yb = yb, ya
		}
		if yb <= ya {
			continue
		}
		spans := make([]p4Span, 0, len(b.spans))
		for _, sp := range b.spans {
			xa := w.toAbsoluteX(sp.x0)
			xb := w.toAbsoluteX(sp.x1)
			if xb < xa {
				xa, xb = xb, xa
			}
			if xb > xa {
				spans = append(spans, p4Span{xa, xb})
			}
		}
		if len(spans) > 0 {
			bands = append(bands, p4Band{y0: ya, y1: yb, spans: spans})
		}
	}
	return p4NormalizeBands(bands)
}

// p4CanvasBoundser 由已知画布尺寸的设备实现，用于把“未设置剪裁”的全画布语义具体化
// （例如从空剪裁中排除一个矩形）。
type p4CanvasBoundser interface {
	wmfCanvasBounds() (x0, y0, x1, y1 float64, ok bool)
}

func (d *RasterDevice) wmfCanvasBounds() (float64, float64, float64, float64, bool) {
	if d.img == nil {
		return 0, 0, 0, 0, false
	}
	b := d.img.Bounds()
	return float64(b.Min.X), float64(b.Min.Y), float64(b.Max.X), float64(b.Max.Y), true
}

func (b *RenderBackend) wmfCanvasBounds() (float64, float64, float64, float64, bool) {
	if b.pageW <= 0 || b.pageH <= 0 {
		return 0, 0, 0, 0, false
	}
	return 0, 0, b.pageW, b.pageH, true
}

func (w *WMF) p4CanvasBounds() p4Region {
	if cb, ok := w.device.(p4CanvasBoundser); ok {
		if x0, y0, x1, y1, ok := cb.wmfCanvasBounds(); ok {
			return p4RectRegion(x0, y0, x1, y1)
		}
	}
	x1 := w.toAbsoluteX(0)
	x2 := w.toAbsoluteX(float64(w.dc.ww))
	y1 := w.toAbsoluteY(0)
	y2 := w.toAbsoluteY(float64(w.dc.wh))
	return p4RectRegion(math.Min(x1, x2), math.Min(y1, y2), math.Max(x1, x2), math.Max(y1, y2))
}

func (w *WMF) p4LogicalRectToDevice(left, top, right, bottom float64) p4Region {
	x1 := w.toAbsoluteX(left)
	x2 := w.toAbsoluteX(right)
	y1 := w.toAbsoluteY(top)
	y2 := w.toAbsoluteY(bottom)
	return p4RectRegion(math.Min(x1, x2), math.Min(y1, y2), math.Max(x1, x2), math.Max(y1, y2))
}

// p4IntersectClipRect 按 MS-WMF 2.3.5.3 把当前剪裁剪裁到与逻辑矩形的交集。
func (w *WMF) p4IntersectClipRect(left, top, right, bottom int16) {
	r := w.p4LogicalRectToDevice(float64(left), float64(top), float64(right), float64(bottom))
	if w.dc.clip == nil {
		c := r
		w.dc.clip = &c
		return
	}
	c := w.dc.clip.intersect(r)
	w.dc.clip = &c
}

// p4ExcludeClipRect 按 MS-WMF 2.3.5.2 从当前剪裁中排除逻辑矩形（真正的区域差集）。
func (w *WMF) p4ExcludeClipRect(left, top, right, bottom int16) {
	r := w.p4LogicalRectToDevice(float64(left), float64(top), float64(right), float64(bottom))
	base := w.p4CanvasBounds()
	if w.dc.clip != nil {
		base = *w.dc.clip
	}
	c := base.difference(r)
	w.dc.clip = &c
}

// p4OffsetClipRgn 按 MS-WMF 2.3.5.5 平移当前剪裁区域；偏移量按当前映射换算为设备单位。
func (w *WMF) p4OffsetClipRgn(yOffset, xOffset int16) {
	dx := w.toAbsoluteX(float64(xOffset)) - w.toAbsoluteX(0)
	dy := w.toAbsoluteY(float64(yOffset)) - w.toAbsoluteY(0)
	base := w.p4CanvasBounds()
	if w.dc.clip != nil {
		base = *w.dc.clip
	}
	c := base.offset(dx, dy)
	w.dc.clip = &c
}

func (w *WMF) p4ResolveRegionObj(recordName string, idx uint16) (p4Region, bool, error) {
	i := int(idx)
	if i >= len(w.objects) {
		if err := w.recordInvalid(fmt.Sprintf("%s index %d out of range (%d objects)", recordName, idx, len(w.objects))); err != nil {
			return p4Region{}, false, err
		}
		return p4Region{}, false, nil
	}
	obj, ok := w.objects[i].(META_CREATEREGION_Record)
	if !ok {
		if err := w.recordInvalid(fmt.Sprintf("%s index %d is not a region object", recordName, idx)); err != nil {
			return p4Region{}, false, err
		}
		return p4Region{}, false, nil
	}
	return obj.Region, true, nil
}

func (w *WMF) p4ResolveBrushObj(recordName string, idx uint16) (LogBrush, bool, error) {
	i := int(idx)
	if i >= len(w.objects) {
		if err := w.recordInvalid(fmt.Sprintf("%s index %d out of range (%d objects)", recordName, idx, len(w.objects))); err != nil {
			return LogBrush{}, false, err
		}
		return LogBrush{}, false, nil
	}
	obj, ok := w.objects[i].(META_CREATEBRUSHINDIRECT_Record)
	if !ok {
		if err := w.recordInvalid(fmt.Sprintf("%s index %d is not a brush object", recordName, idx)); err != nil {
			return LogBrush{}, false, err
		}
		return LogBrush{}, false, nil
	}
	return obj.LogBrush, true, nil
}

func (w *WMF) p4RegisterParsers() {
	w.parser[META_OFFSETCLIPRGN] = w.parseMETA_OFFSETCLIPRGN_Record
	w.parser[META_FILLREGION] = w.parseMETA_FILLREGION_Record
	w.parser[META_FRAMEREGION] = w.parseMETA_FRAMEREGION_Record
	w.parser[META_EXTFLOODFILL] = w.parseMETA_EXTFLOODFILL_Record
	w.parser[META_INVERTREGION] = w.parseMETA_INVERTREGION_Record
	w.parser[META_PAINTREGION] = w.parseMETA_PAINTREGION_Record
	w.parser[META_SELECTCLIPREGION] = w.parseMETA_SELECTCLIPREGION_Record
	w.parser[META_CREATEREGION] = w.parseMETA_CREATEREGION_Record
}

// META_OFFSETCLIPRGN Record — MS-WMF 2.3.5.5
type META_OFFSETCLIPRGN_Record struct {
	baseRecord
	YOffset int16
	XOffset int16
}

func (w *WMF) parseMETA_OFFSETCLIPRGN_Record() (Record, error) {
	var record META_OFFSETCLIPRGN_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	if !w.scan {
		w.p4OffsetClipRgn(record.YOffset, record.XOffset)
	}
	return record, nil
}

// META_FILLREGION Record — MS-WMF 2.3.3.6
type META_FILLREGION_Record struct {
	baseRecord
	Region uint16
	Brush  uint16
}

func (w *WMF) parseMETA_FILLREGION_Record() (Record, error) {
	var record META_FILLREGION_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	if !w.scan {
		region, ok, err := w.p4ResolveRegionObj("META_FILLREGION", record.Region)
		if err != nil {
			return nil, err
		}
		brush, bok, berr := w.p4ResolveBrushObj("META_FILLREGION", record.Brush)
		if berr != nil {
			return nil, berr
		}
		if ok && bok {
			w.device.fillRegion(w, region, brush)
		}
	}
	return record, nil
}

// META_FRAMEREGION Record — MS-WMF 2.3.3.8
type META_FRAMEREGION_Record struct {
	baseRecord
	Region uint16
	Brush  uint16
	Height int16
	Width  int16
}

func (w *WMF) parseMETA_FRAMEREGION_Record() (Record, error) {
	var record META_FRAMEREGION_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	if !w.scan {
		region, ok, err := w.p4ResolveRegionObj("META_FRAMEREGION", record.Region)
		if err != nil {
			return nil, err
		}
		brush, bok, berr := w.p4ResolveBrushObj("META_FRAMEREGION", record.Brush)
		if berr != nil {
			return nil, berr
		}
		if ok && bok {
			w.device.frameRegion(w, region, brush, record.Height, record.Width)
		}
	}
	return record, nil
}

// META_EXTFLOODFILL Record — MS-WMF 2.3.3.4
type META_EXTFLOODFILL_Record struct {
	baseRecord
	Mode     uint16
	ColorRef ColorRef
	Y        int16
	X        int16
}

func (w *WMF) parseMETA_EXTFLOODFILL_Record() (Record, error) {
	var record META_EXTFLOODFILL_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	if !w.scan {
		if record.Mode != p4FloodFillBorder && record.Mode != p4FloodFillSurface {
			if err := w.recordInvalid(fmt.Sprintf("META_EXTFLOODFILL invalid fill mode %d", record.Mode)); err != nil {
				return nil, err
			}
			return record, nil
		}
		w.device.extFloodFill(w, record)
	}
	return record, nil
}

// META_INVERTREGION Record — MS-WMF 2.3.3.9
type META_INVERTREGION_Record struct {
	baseRecord
	Region uint16
}

func (w *WMF) parseMETA_INVERTREGION_Record() (Record, error) {
	var record META_INVERTREGION_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	if !w.scan {
		region, ok, err := w.p4ResolveRegionObj("META_INVERTREGION", record.Region)
		if err != nil {
			return nil, err
		}
		if ok {
			w.device.invertRegion(w, region)
		}
	}
	return record, nil
}

// META_PAINTREGION Record — MS-WMF 2.3.3.11
type META_PAINTREGION_Record struct {
	baseRecord
	Region uint16
}

func (w *WMF) parseMETA_PAINTREGION_Record() (Record, error) {
	var record META_PAINTREGION_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	if !w.scan {
		region, ok, err := w.p4ResolveRegionObj("META_PAINTREGION", record.Region)
		if err != nil {
			return nil, err
		}
		if ok {
			w.device.paintRegion(w, region)
		}
	}
	return record, nil
}

// META_SELECTCLIPREGION Record — MS-WMF 2.3.4.9
type META_SELECTCLIPREGION_Record struct {
	baseRecord
	Region uint16
}

func (w *WMF) parseMETA_SELECTCLIPREGION_Record() (Record, error) {
	var record META_SELECTCLIPREGION_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record); err != nil {
		return nil, err
	}
	if !w.scan {
		if record.Region == 0 {
			w.dc.clip = nil
			w.p2MarkSelectedRegion(-1)
			return record, nil
		}
		region, ok, err := w.p4ResolveRegionObj("META_SELECTCLIPREGION", record.Region)
		if err != nil {
			return nil, err
		}
		if ok {
			dev := p4RegionToDevice(w, region)
			w.dc.clip = &dev
			w.p2MarkSelectedRegion(int(record.Region))
		}
	}
	return record, nil
}

// META_CREATEREGION Record — MS-WMF 2.3.4.6 / Region Object 2.2.1.5 / Scan Object 2.2.2.21
type META_CREATEREGION_Record struct {
	baseRecord
	Region p4Region
}

func (w *WMF) parseMETA_CREATEREGION_Record() (Record, error) {
	var record META_CREATEREGION_Record
	if err := binary.Read(w.r, binary.LittleEndian, &record.baseRecord); err != nil {
		return nil, err
	}
	var hdr struct {
		NextInChain  uint16
		ObjectType   int16
		ObjectCount  uint32
		RegionSize   int16
		ScanCount    int16
		MaxScan      int16
		BoundingRect Rect
	}
	if err := binary.Read(w.r, binary.LittleEndian, &hdr); err != nil {
		return nil, err
	}
	if hdr.ObjectType != 0x0006 {
		if err := w.recordInvalid(fmt.Sprintf("META_CREATEREGION invalid region object type %d", hdr.ObjectType)); err != nil {
			return nil, err
		}
		return record, nil
	}
	if hdr.ScanCount < 0 {
		if err := w.recordInvalid(fmt.Sprintf("META_CREATEREGION negative scan count %d", hdr.ScanCount)); err != nil {
			return nil, err
		}
		return record, nil
	}
	scanCount := int(hdr.ScanCount)
	var bands []p4Band
	totalCoords := 0
	for i := 0; i < scanCount; i++ {
		if w.recordRemaining() < 8 {
			if err := w.recordInvalid(fmt.Sprintf("META_CREATEREGION scan %d header exceeds record payload", i)); err != nil {
				return nil, err
			}
			return record, nil
		}
		var sh struct {
			Count  uint16
			Top    int16
			Bottom int16
		}
		if err := binary.Read(w.r, binary.LittleEndian, &sh); err != nil {
			return nil, err
		}
		if sh.Count%2 != 0 {
			if err := w.recordInvalid(fmt.Sprintf("META_CREATEREGION scan %d has odd scanline count %d", i, sh.Count)); err != nil {
				return nil, err
			}
			return record, nil
		}
		totalCoords += int(sh.Count)
		if totalCoords > w.safety.limits.MaxPoints {
			if err := w.recordInvalid(fmt.Sprintf("META_CREATEREGION scanline coordinates exceed limit %d", w.safety.limits.MaxPoints)); err != nil {
				return nil, err
			}
			return record, nil
		}
		need := int64(sh.Count)*2 + 2
		if w.recordRemaining() < need {
			if err := w.recordInvalid(fmt.Sprintf("META_CREATEREGION scan %d exceeds record payload", i)); err != nil {
				return nil, err
			}
			return record, nil
		}
		xs := make([]int16, int(sh.Count))
		if err := binary.Read(w.r, binary.LittleEndian, xs); err != nil {
			return nil, err
		}
		var count2 uint16
		if err := binary.Read(w.r, binary.LittleEndian, &count2); err != nil {
			return nil, err
		}
		if count2 != sh.Count {
			if err := w.recordInvalid(fmt.Sprintf("META_CREATEREGION scan %d Count2 %d does not match Count %d", i, count2, sh.Count)); err != nil {
				return nil, err
			}
			return record, nil
		}
		if sh.Bottom <= sh.Top {
			continue
		}
		var spans []p4Span
		for j := 0; j < len(xs); j += 2 {
			left, right := xs[j], xs[j+1]
			if right > left {
				spans = append(spans, p4Span{x0: float64(left), x1: float64(right)})
			}
		}
		if len(spans) > 0 {
			bands = append(bands, p4Band{y0: float64(sh.Top), y1: float64(sh.Bottom), spans: spans})
		}
	}
	record.Region = p4NormalizeBands(bands)
	if !w.scan {
		w.addObj(record)
	}
	return record, nil
}

// ---------------------------------------------------------------------------
// 设备剪裁同步与区域绘制（RenderBackend / SVGDevice）
// ---------------------------------------------------------------------------

// ClipDevice 是 RenderDevice 的可选扩展，用于表达矢量剪裁区域。
// rects 中每个矩形为 {left, top, right, bottom}，采用与其它绘制命令相同的设备用户坐标；
// 空切片表示空剪裁区域（完全不可见）。ClearClip 取消剪裁。
type ClipDevice interface {
	SetClipRects(rects [][4]float64)
	ClearClip()
}

var _ ClipDevice = (*SVGDevice)(nil)

func (d *SVGDevice) SetClipRects(rects [][4]float64) {
	id := fmt.Sprintf("wmfClip%d", d.clipSeq)
	d.clipSeq++
	fmt.Fprintf(&d.clips, "<clipPath id=\"%s\" clipPathUnits=\"userSpaceOnUse\">", id)
	if len(rects) == 0 {
		d.clips.WriteString("<rect x=\"0\" y=\"0\" width=\"0\" height=\"0\"/>")
	} else {
		for _, r := range rects {
			fmt.Fprintf(&d.clips, "<rect x=\"%g\" y=\"%g\" width=\"%g\" height=\"%g\"/>", r[0], r[1], r[2]-r[0], r[3]-r[1])
		}
	}
	d.clips.WriteString("</clipPath>")
	d.clipRef = "url(#" + id + ")"
}

func (d *SVGDevice) ClearClip() { d.clipRef = "" }

func (d *SVGDevice) clipAttr() string {
	if d.clipRef == "" {
		return ""
	}
	return " clip-path=\"" + d.clipRef + "\""
}

// syncClip 在剪裁状态变化时通知支持 ClipDevice 的设备。
// 未实现 ClipDevice 的矢量设备遇到真实剪裁时显式报错，绝不静默输出未剪裁图形。
func (b *RenderBackend) syncClip(w *WMF) bool {
	if b.dev == nil {
		return false
	}
	clip := w.dc.clip
	if b.clipSet && b.clipApplied == clip {
		return true
	}
	cd, ok := b.dev.(ClipDevice)
	if clip == nil {
		if ok {
			cd.ClearClip()
		}
		b.clipSet = true
		b.clipApplied = nil
		return true
	}
	if !ok {
		// 不缓存失败状态：在剪裁被解除或设备更换之前，每次绘制都必须重新拒绝。
		b.clipSet = false
		b.clipApplied = nil
		b.fail(errors.New("wmf: clip region requires a renderer implementing ClipDevice; refusing to render without clipping"))
		return false
	}
	cd.SetClipRects(clip.rects())
	b.clipSet = true
	b.clipApplied = clip
	return true
}

func (b *RenderBackend) p4ApplyBrush(w *WMF, brush LogBrush) bool {
	switch p3ClassifyBrush(brush.BrushStyle) {
	case p3BrushNone:
		return false
	case p3BrushSolid:
		c := brush.ColorRef
		b.dev.SetFillRGB(float64(c.Red)/255, float64(c.Green)/255, float64(c.Blue)/255)
		return true
	case p3BrushHatch:
		hd, ok := b.dev.(HatchFillDevice)
		if !ok {
			b.fail(errors.New("wmf: BS_HATCHED brush requires a renderer implementing HatchFillDevice; refusing to degrade hatched fill to a solid colour"))
			return false
		}
		c := brush.ColorRef
		hd.SetHatchFill(brush.BrushHatch,
			color.RGBA{R: c.Red, G: c.Green, B: c.Blue, A: 255},
			p3BrushBackground(&w.dc),
			p3BrushOpaque(&w.dc))
		return true
	default:
		b.dev.SetFillRGB(0, 0, 0)
		return true
	}
}

func (b *RenderBackend) emitRegionRects(r p4Region) {
	for _, rc := range r.rects() {
		b.dev.Rect(rc[0], rc[1], rc[2]-rc[0], rc[3]-rc[1])
	}
}

func (b *RenderBackend) fillRegion(w *WMF, region p4Region, brush LogBrush) {
	if b.dev == nil || !b.syncClip(w) {
		return
	}
	dev := p4RegionToDevice(w, region)
	if dev.isEmpty() {
		return
	}
	if !b.p4ApplyBrush(w, brush) {
		return
	}
	b.emitRegionRects(dev)
	b.dev.Fill(false)
}

func (b *RenderBackend) frameRegion(w *WMF, region p4Region, brush LogBrush, height, width int16) {
	if b.dev == nil || !b.syncClip(w) {
		return
	}
	dx := math.Abs(w.toAbsoluteX(float64(width)) - w.toAbsoluteX(0))
	dy := math.Abs(w.toAbsoluteY(float64(height)) - w.toAbsoluteY(0))
	frame := p4FrameRegion(p4RegionToDevice(w, region), dx, dy)
	if frame.isEmpty() {
		return
	}
	if !b.p4ApplyBrush(w, brush) {
		return
	}
	b.emitRegionRects(frame)
	b.dev.Fill(false)
}

func (b *RenderBackend) paintRegion(w *WMF, region p4Region) {
	b.fillRegion(w, region, w.dc.brush)
}

func (b *RenderBackend) invertRegion(w *WMF, region p4Region) {
	b.fail(errors.New("wmf: META_INVERTREGION requires a raster device; RenderBackend/SVG cannot invert pixels"))
}

func (b *RenderBackend) floodFill(w *WMF, record META_FLOODFILL_Record) {
	b.fail(errors.New("wmf: META_FLOODFILL requires a raster device; RenderBackend/SVG cannot flood-fill pixels"))
}

func (b *RenderBackend) extFloodFill(w *WMF, record META_EXTFLOODFILL_Record) {
	b.fail(errors.New("wmf: META_EXTFLOODFILL requires a raster device; RenderBackend/SVG cannot flood-fill pixels"))
}

// ---------------------------------------------------------------------------
// 光栅设备：区域填充、边框、反转与漫水填充
// ---------------------------------------------------------------------------

func p4RasterPaintBrush(dc *wmfDc, brush LogBrush) (p3Paint, bool) {
	switch p3ClassifyBrush(brush.BrushStyle) {
	case p3BrushNone:
		return p3Paint{}, false
	case p3BrushSolid:
		return p3SolidPaint(colorRefToRGBA(brush.ColorRef)), true
	case p3BrushHatch:
		c := brush.ColorRef
		return p3Paint{
			isHatch: true,
			fg:      color.RGBA{R: c.Red, G: c.Green, B: c.Blue, A: 255},
			bg:      p3BrushBackground(dc),
			opaque:  p3BrushOpaque(dc),
			hatch:   p3HatchStyle(brush.BrushHatch),
		}, true
	default:
		return p3SolidPaint(color.RGBA{A: 255}), true
	}
}

func (d *RasterDevice) paintDeviceRegion(r p4Region, paint p3Paint) {
	if d.img == nil || r.isEmpty() {
		return
	}
	b := d.img.Bounds()
	for _, band := range r.bands {
		py0 := int(math.Ceil(band.y0 - 0.5))
		py1 := int(math.Ceil(band.y1-0.5)) - 1
		if py0 < b.Min.Y {
			py0 = b.Min.Y
		}
		if py1 > b.Max.Y-1 {
			py1 = b.Max.Y - 1
		}
		for _, sp := range band.spans {
			px0 := int(math.Ceil(sp.x0 - 0.5))
			px1 := int(math.Ceil(sp.x1-0.5)) - 1
			if px0 < b.Min.X {
				px0 = b.Min.X
			}
			if px1 > b.Max.X-1 {
				px1 = b.Max.X - 1
			}
			for y := py0; y <= py1; y++ {
				for x := px0; x <= px1; x++ {
					if !d.clipAllows(x, y) {
						continue
					}
					if c, ok := paint.pixel(x, y); ok {
						d.img.SetRGBA(x, y, c)
					}
				}
			}
		}
	}
}

func (d *RasterDevice) fillRegion(w *WMF, region p4Region, brush LogBrush) {
	d.useClip(w)
	if d.img == nil {
		return
	}
	paint, ok := p4RasterPaintBrush(&w.dc, brush)
	if !ok {
		return
	}
	d.paintDeviceRegion(p4RegionToDevice(w, region), paint)
}

func (d *RasterDevice) paintRegion(w *WMF, region p4Region) {
	d.fillRegion(w, region, w.dc.brush)
}

func (d *RasterDevice) frameRegion(w *WMF, region p4Region, brush LogBrush, height, width int16) {
	d.useClip(w)
	if d.img == nil {
		return
	}
	dx := math.Abs(w.toAbsoluteX(float64(width)) - w.toAbsoluteX(0))
	dy := math.Abs(w.toAbsoluteY(float64(height)) - w.toAbsoluteY(0))
	frame := p4FrameRegion(p4RegionToDevice(w, region), dx, dy)
	if frame.isEmpty() {
		return
	}
	paint, ok := p4RasterPaintBrush(&w.dc, brush)
	if !ok {
		return
	}
	d.paintDeviceRegion(frame, paint)
}

func (d *RasterDevice) invertRegion(w *WMF, region p4Region) {
	d.useClip(w)
	if d.img == nil {
		return
	}
	r := p4RegionToDevice(w, region)
	b := d.img.Bounds()
	for _, band := range r.bands {
		py0 := int(math.Ceil(band.y0 - 0.5))
		py1 := int(math.Ceil(band.y1-0.5)) - 1
		if py0 < b.Min.Y {
			py0 = b.Min.Y
		}
		if py1 > b.Max.Y-1 {
			py1 = b.Max.Y - 1
		}
		for _, sp := range band.spans {
			px0 := int(math.Ceil(sp.x0 - 0.5))
			px1 := int(math.Ceil(sp.x1-0.5)) - 1
			if px0 < b.Min.X {
				px0 = b.Min.X
			}
			if px1 > b.Max.X-1 {
				px1 = b.Max.X - 1
			}
			for y := py0; y <= py1; y++ {
				for x := px0; x <= px1; x++ {
					if !d.clipAllows(x, y) {
						continue
					}
					c := d.img.RGBAAt(x, y)
					d.img.SetRGBA(x, y, color.RGBA{R: 255 - c.R, G: 255 - c.G, B: 255 - c.B, A: c.A})
				}
			}
		}
	}
}

func (d *RasterDevice) floodFill(w *WMF, record META_FLOODFILL_Record) {
	d.useClip(w)
	if d.img == nil {
		return
	}
	paint, ok := p3RasterPaint(&w.dc)
	if !ok {
		return
	}
	d.p4FloodFillAt(w.toAbsoluteX(float64(record.XStart)), w.toAbsoluteY(float64(record.YStart)), colorRefToRGBA(record.ColorRef), false, paint)
}

func (d *RasterDevice) extFloodFill(w *WMF, record META_EXTFLOODFILL_Record) {
	d.useClip(w)
	if d.img == nil {
		return
	}
	paint, ok := p3RasterPaint(&w.dc)
	if !ok {
		return
	}
	surface := record.Mode == p4FloodFillSurface
	d.p4FloodFillAt(w.toAbsoluteX(float64(record.X)), w.toAbsoluteY(float64(record.Y)), colorRefToRGBA(record.ColorRef), surface, paint)
}

// p4FloodFillAt 执行 4 邻域连通漫水填充：surface=false 为 FLOODFILLBORDER（ref 是边界色），
// surface=true 为 FLOODFILLSURFACE（ref 是待替换的表面色）。当前剪裁区域与画布边界均视为不可穿越。
func (d *RasterDevice) p4FloodFillAt(sx, sy float64, ref color.RGBA, surface bool, paint p3Paint) {
	if d.img == nil {
		return
	}
	b := d.img.Bounds()
	x0 := int(math.Floor(sx))
	y0 := int(math.Floor(sy))
	if x0 < b.Min.X || x0 >= b.Max.X || y0 < b.Min.Y || y0 >= b.Max.Y || !d.clipAllows(x0, y0) {
		return
	}
	w, h := b.Dx(), b.Dy()
	match := func(x, y int) bool {
		if !d.clipAllows(x, y) {
			return false
		}
		c := d.img.RGBAAt(x, y)
		if surface {
			return c == ref
		}
		return c != ref
	}
	if !match(x0, y0) {
		return
	}
	seen := make([]bool, w*h)
	idx := func(x, y int) int { return (y-b.Min.Y)*w + (x - b.Min.X) }
	stack := [][2]int{{x0, y0}}
	seen[idx(x0, y0)] = true
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		x, y := p[0], p[1]
		if c, ok := paint.pixel(x, y); ok {
			d.img.SetRGBA(x, y, c)
		}
		for _, nb := range [4][2]int{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} {
			nx, ny := nb[0], nb[1]
			if nx < b.Min.X || nx >= b.Max.X || ny < b.Min.Y || ny >= b.Max.Y {
				continue
			}
			if seen[idx(nx, ny)] || !match(nx, ny) {
				continue
			}
			seen[idx(nx, ny)] = true
			stack = append(stack, [2]int{nx, ny})
		}
	}
}

// ---------------------------------------------------------------------------
// 轻量设备与 Svg 包装
// ---------------------------------------------------------------------------

func (e *emptyDevice) fillRegion(w *WMF, region p4Region, brush LogBrush) {}
func (e *emptyDevice) frameRegion(w *WMF, region p4Region, brush LogBrush, height, width int16) {
}
func (e *emptyDevice) invertRegion(w *WMF, region p4Region)                 {}
func (e *emptyDevice) paintRegion(w *WMF, region p4Region)                  {}
func (e *emptyDevice) floodFill(w *WMF, record META_FLOODFILL_Record)       {}
func (e *emptyDevice) extFloodFill(w *WMF, record META_EXTFLOODFILL_Record) {}

func (c *BitmapCollector) fillRegion(w *WMF, region p4Region, brush LogBrush) {}
func (c *BitmapCollector) frameRegion(w *WMF, region p4Region, brush LogBrush, height, width int16) {
}
func (c *BitmapCollector) invertRegion(w *WMF, region p4Region)                 {}
func (c *BitmapCollector) paintRegion(w *WMF, region p4Region)                  {}
func (c *BitmapCollector) floodFill(w *WMF, record META_FLOODFILL_Record)       {}
func (c *BitmapCollector) extFloodFill(w *WMF, record META_EXTFLOODFILL_Record) {}

func (s *Svg) fillRegion(w *WMF, region p4Region, brush LogBrush) {
	s.backend.fillRegion(w, region, brush)
}
func (s *Svg) frameRegion(w *WMF, region p4Region, brush LogBrush, height, width int16) {
	s.backend.frameRegion(w, region, brush, height, width)
}
func (s *Svg) invertRegion(w *WMF, region p4Region) { s.backend.invertRegion(w, region) }
func (s *Svg) paintRegion(w *WMF, region p4Region)  { s.backend.paintRegion(w, region) }
func (s *Svg) floodFill(w *WMF, record META_FLOODFILL_Record) {
	s.backend.floodFill(w, record)
}
func (s *Svg) extFloodFill(w *WMF, record META_EXTFLOODFILL_Record) {
	s.backend.extFloodFill(w, record)
}
