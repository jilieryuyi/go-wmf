package wmf

import (
	"fmt"
	"math"
)

// P2 核心语义：DC 默认状态、映射模式与坐标变换、SaveDC/RestoreDC 栈、对象表选中跟踪。
// 本文件只放与记录 parser 解耦的 helper，不注册新记录。

// p2InitDC 在解析记录流之前为 P2 新增的 DC 字段写入 GDI 默认值。
func (w *WMF) p2InitDC() {
	w.dc.mapMode = MM_TEXT
	w.dc.rop2 = R2_COPYPEN
	w.dc.stretchMode = COLORONCOLOR
	w.dc.charExtra = 0
	w.dc.selectedBrush = -1
	w.dc.selectedPen = -1
	w.dc.selectedFont = -1
	w.dc.selectedPalette = -1
	w.dc.selectedRegion = -1
	w.dc.clip = nil
}

// p2SetMapMode 记录映射模式；未知值与 0 按 MM_TEXT 语义回放。
func (w *WMF) p2SetMapMode(mode uint16) {
	w.dc.mapMode = mode
}

// p2SetROP2 记录前景二元光栅操作码；枚举值宽容保存，不影响解析。
func (w *WMF) p2SetROP2(mode uint16) {
	w.dc.rop2 = mode
}

// p2SetStretchMode 记录位图拉伸模式（StretchBltMode）。
func (w *WMF) p2SetStretchMode(mode uint16) {
	w.dc.stretchMode = mode
}

// p2SetCharExtra 记录字符间距增量（逻辑单位）。
func (w *WMF) p2SetCharExtra(extra uint16) {
	w.dc.charExtra = extra
}

// p2ValidMapMode 报告 mode 是否为 MM_TEXT..MM_ANISOTROPIC 的已定义映射模式。
func p2ValidMapMode(mode uint16) bool {
	return mode >= MM_TEXT && mode <= MM_ANISOTROPIC
}

// p2ValidROP2 报告 mode 是否为 GDI 定义的二元光栅操作码（R2_BLACK=1..R2_WHITE=16）。
func p2ValidROP2(mode uint16) bool {
	return mode >= 1 && mode <= 16
}

// p2ValidStretchMode 报告 mode 是否为 BLACKONWHITE..HALFTONE 的拉伸模式。
func p2ValidStretchMode(mode uint16) bool {
	return mode >= BLACKONWHITE && mode <= HALFTONE
}

func p2Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func p2NonZero(v float64) float64 {
	if v == 0 || !p2Finite(v) {
		return 1
	}
	return v
}

func p2Sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

// p2RatioX 返回视口/窗口宽度比（设备单位/逻辑单位）。
// 任一边为 0 时保留已有缓存，缓存不可用时回退为 1，绝不返回 0/NaN/Inf。
func (w *WMF) p2RatioX() float64 {
	if w.dc.ww != 0 && w.dc.vw != 0 {
		if r := float64(w.dc.vw) / float64(w.dc.ww); p2Finite(r) && r != 0 {
			return r
		}
	}
	if p2Finite(w.dc.mx) && w.dc.mx != 0 {
		return w.dc.mx
	}
	return 1
}

// p2RatioY 返回视口/窗口高度比，回退规则同 p2RatioX。
func (w *WMF) p2RatioY() float64 {
	if w.dc.wh != 0 && w.dc.vh != 0 {
		if r := float64(w.dc.vh) / float64(w.dc.wh); p2Finite(r) && r != 0 {
			return r
		}
	}
	if p2Finite(w.dc.my) && w.dc.my != 0 {
		return w.dc.my
	}
	return 1
}

// p2SyncMapping 在窗口范围变化后刷新缓存的映射比例。
func (w *WMF) p2SyncMapping() {
	w.dc.mx = w.p2RatioX()
	w.dc.my = w.p2RatioY()
}

// p2RestoreDC 按 GDI 规则恢复保存的 DC：
// NSavedDC > 0 为绝对层级（1 = 最早保存的一层），< 0 为相对层级（-1 = 最近一层），0 非法。
// 恢复第 level 层会丢弃该层之上的所有快照；非法索引只产生诊断/错误，状态保持不变。
func (w *WMF) p2RestoreDC(saved uint16) error {
	if w.dcStackIndex <= 0 || w.dcStackIndex > len(w.dcStack) {
		return w.recordInvalid(fmt.Sprintf("META_RESTOREDC with empty DC stack (index=%d)", w.dcStackIndex))
	}
	n := int(int16(saved))
	level := n
	if n < 0 {
		level = w.dcStackIndex + n + 1
	}
	if level < 1 || level > w.dcStackIndex {
		return w.recordInvalid(fmt.Sprintf("META_RESTOREDC invalid saved DC index %d (depth %d)", n, w.dcStackIndex))
	}
	w.dc = w.dcStack[level-1]
	w.dcStack = w.dcStack[:level-1]
	w.dcStackIndex = level - 1
	return nil
}

func (w *WMF) p2MarkSelectedFont(idx int) {
	w.dc.selectedFont = idx
}

func (w *WMF) p2MarkSelectedPen(idx int) {
	w.dc.selectedPen = idx
}

func (w *WMF) p2MarkSelectedBrush(idx int) {
	w.dc.selectedBrush = idx
}

func (w *WMF) p2MarkSelectedPalette(idx int) {
	w.dc.selectedPalette = idx
}

func (w *WMF) p2MarkSelectedRegion(idx int) {
	w.dc.selectedRegion = idx
}

// p2NoteObjectCreated 在对象成功占用槽位后同步 DC 的选中跟踪。
// 与既有回放行为一致：新创建的字体/画笔/画刷立即成为 DC 当前对象；调色板需显式 SELECTPALETTE。
func (w *WMF) p2NoteObjectCreated(idx int, obj interface{}) {
	switch obj.(type) {
	case META_CREATEFONTINDIRECT_Record:
		w.p2MarkSelectedFont(idx)
	case META_CREATEPENINDIRECT_Record:
		w.p2MarkSelectedPen(idx)
	case META_CREATEBRUSHINDIRECT_Record:
		w.p2MarkSelectedBrush(idx)
	}
}

// p2ObjectSelected 报告 idx 是否被当前 DC 作为对应类型的对象引用。
// 槽位为空、已删除或类型不匹配时返回 false。
func (w *WMF) p2ObjectSelected(idx int) bool {
	if idx < 0 || idx >= len(w.objects) || w.objects[idx] == nil {
		return false
	}
	switch w.objects[idx].(type) {
	case META_CREATEBRUSHINDIRECT_Record:
		return w.dc.selectedBrush == idx
	case META_CREATEPENINDIRECT_Record:
		return w.dc.selectedPen == idx
	case META_CREATEFONTINDIRECT_Record:
		return w.dc.selectedFont == idx
	case META_CREATEPALETTE_Record:
		return w.dc.selectedPalette == idx
	case META_CREATEREGION_Record:
		return w.dc.selectedRegion == idx
	}
	return false
}

// p2MetricFactor 返回固定比例公制映射模式中每个逻辑单位对应的设备像素数。
// 设备分辨率取 Header.Inch（pixels per inch），缺失或非法时按 96 DPI 处理。
func (w *WMF) p2MetricFactor(mode uint16) float64 {
	dpi := float64(w.Header.Inch)
	if !p2Finite(dpi) || dpi <= 0 {
		dpi = 96
	}
	switch mode {
	case MM_LOMETRIC:
		return dpi / 254
	case MM_HIMETRIC:
		return dpi / 2540
	case MM_LOENGLISH:
		return dpi / 100
	case MM_HIENGLISH:
		return dpi / 1000
	case MM_TWIPS:
		return dpi / 1440
	}
	return 1
}

// logicalToDevice 把逻辑坐标统一映射为设备像素坐标（含 DC 窗口/视口与 w.scale）。
//
//   - MM_TEXT（含 0/未知值/MM_DPI）：1 逻辑单位 = 1 设备像素，y 向下；
//     仅受窗口原点 (wx+wox, wy+woy)、视口原点 (vx, vy) 与窗口缩放 (wsx, wsy) 影响。
//   - MM_LOMETRIC/MM_HIMETRIC/MM_LOENGLISH/MM_HIENGLISH/MM_TWIPS：按设备 DPI 换算，
//     x 向右、y 向上（逻辑 y 增大时设备 y 减小）。
//   - MM_ISOTROPIC：比例取 |vx/(ww*wsx)| 与 |vy/(wh*wsy)| 的较小值，两轴等比例，
//     方向符号由视口/窗口范围（或回退缓存）的符号决定。
//   - MM_ANISOTROPIC：两轴各自使用 vx/(ww*wsx) 与 vy/(wh*wsy)，符号与范围一致（负范围即镜像）。
//
// 视口或窗口范围为 0 时使用已缓存的 mx/my，缓存不可用时按 1:1 回退；
// 输出始终为有限值，不执行旧实现的隐式 abs（负坐标/镜像/向上模式保留符号）。
func (w *WMF) logicalToDevice(x, y float64) (float64, float64) {
	mode := w.dc.mapMode
	if mode == 0 {
		mode = MM_TEXT
	}
	wsx := p2NonZero(w.dc.wsx)
	wsy := p2NonZero(w.dc.wsy)
	ox := float64(w.dc.wx + w.dc.wox)
	oy := float64(w.dc.wy + w.dc.woy)
	vx := float64(w.dc.vx)
	vy := float64(w.dc.vy)

	var dx, dy float64
	switch mode {
	case MM_ISOTROPIC, MM_ANISOTROPIC:
		fx := w.p2RatioX() / wsx
		fy := w.p2RatioY() / wsy
		if mode == MM_ISOTROPIC {
			m := math.Min(math.Abs(fx), math.Abs(fy))
			fx = p2Sign(fx) * m
			fy = p2Sign(fy) * m
		}
		dx = vx + (x-ox)*fx
		dy = vy + (y-oy)*fy
	case MM_LOMETRIC, MM_HIMETRIC, MM_LOENGLISH, MM_HIENGLISH, MM_TWIPS:
		k := w.p2MetricFactor(mode)
		dx = vx + (x-ox)*k/wsx
		dy = vy - (y-oy)*k/wsy
	default:
		dx = vx + (x-ox)/wsx
		dy = vy + (y-oy)/wsy
	}
	if !p2Finite(dx) {
		dx = 0
	}
	if !p2Finite(dy) {
		dy = 0
	}
	// RasterDevice 等像素后端的画布已经按 w.scale 缩过，几何必须同比缩。
	if w.scale > 0 && w.scale != 1 {
		dx *= w.scale
		dy *= w.scale
	}
	return dx, dy
}
