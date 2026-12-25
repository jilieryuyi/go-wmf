package wmf

import (
	"testing"
)

// TestRasterFitsWholePicture 是「只能看到局部」的钉子。
//
// 老实现的 deviceBegin 按 maxW/maxH 把画布缩小，但 toAbsoluteX/Y 不做同比
// 缩放（w.scale 算了却没人用）⇒ 超出画布右/下侧的几何被直接裁掉。
// 18588.xls 的装饰横幅原始尺寸 3300×267，编辑器按 2×pt 请求约 1680×122，
// 结果只画出左上角一块。
//
// 判据：画布左边缘的方块与右边缘的方块都必须出现。
func TestRasterFitsWholePicture(t *testing.T) {
	const w, h = 400, 200
	records := [][]byte{
		rec(META_SETWINDOWORG, 0, 0),
		// META_SETWINDOWEXT 的参数顺序是 (Yext, Xext)。
		rec(META_SETWINDOWEXT, h, w),
		createBrushRecord(BS_SOLID, ColorRef{Green: 200}),
		createPenRecord(PS_NULL, ColorRef{}),
		rec(META_SELECTOBJECT, 0),
		rec(META_SELECTOBJECT, 1),
		// 左端方块：x 0..40（META_RECTANGLE 的参数顺序是 Bottom, Right, Top, Left）
		rec(META_RECTANGLE, 120, 40, 80, 0),
		// 右端方块：x 360..400，缩小时若几何不缩放就会整块落到画布外
		rec(META_RECTANGLE, 120, 400, 80, 360),
	}
	data := buildPlaceableWMF(records)

	// 请求 maxW=100 ⇒ 统一缩放 0.25，画布 100×50。
	img, err := RenderToImage(data, 100, 100)
	if err != nil {
		t.Fatalf("RenderToImage: %v", err)
	}
	b := img.Bounds()
	if b.Dx() != 100 || b.Dy() != 50 {
		t.Fatalf("canvas = %dx%d, want 100x50", b.Dx(), b.Dy())
	}
	at := func(x, y int) (uint32, uint32, uint32) {
		r, g, bl, _ := img.At(x, y).RGBA()
		return r >> 8, g >> 8, bl >> 8
	}
	for _, p := range [][2]int{{5, 25}, {95, 25}} {
		if r, g, bl := at(p[0], p[1]); !isGreen(r, g, bl) {
			t.Errorf("%v = (%d,%d,%d), want green: geometry must be scaled to fit, not cropped", p, r, g, bl)
		}
	}
	if r, g, bl := at(50, 25); !isWhite(r, g, bl) {
		t.Errorf("(50,25) = (%d,%d,%d), want white: middle must stay empty", r, g, bl)
	}

	// 不放大的老语义保持：请求 800×800 时画布仍是 400×200。
	img2, err := RenderToImage(data, 800, 800)
	if err != nil {
		t.Fatalf("RenderToImage: %v", err)
	}
	if b2 := img2.Bounds(); b2.Dx() != 400 || b2.Dy() != 200 {
		t.Errorf("canvas = %dx%d, want 400x200: fitScale must never upscale", b2.Dx(), b2.Dy())
	}
}
