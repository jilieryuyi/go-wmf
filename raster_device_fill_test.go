package wmf

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// createPolyPolygonRecord 生成一条 META_POLYPOLYGON。
//
// 载荷布局：NumberOfPolygons(uint16) + aPointsPerPolygon(uint16 × n) + 各子多边形点。
func createPolyPolygonRecord(polys ...[]PointS) []byte {
	var b bytes.Buffer
	words := uint32(3 + 1 + len(polys))
	for _, p := range polys {
		words += uint32(2 * len(p))
	}
	_ = binary.Write(&b, binary.LittleEndian, words)
	_ = binary.Write(&b, binary.LittleEndian, uint16(META_POLYPOLYGON))
	_ = binary.Write(&b, binary.LittleEndian, uint16(len(polys)))
	for _, p := range polys {
		_ = binary.Write(&b, binary.LittleEndian, uint16(len(p)))
	}
	for _, p := range polys {
		for _, pt := range p {
			_ = binary.Write(&b, binary.LittleEndian, pt.X)
			_ = binary.Write(&b, binary.LittleEndian, pt.Y)
		}
	}
	return b.Bytes()
}

// isWhite / isGreen 是判据助手，避免每个断言都重复比较三个通道。
func isWhite(r, g, b uint32) bool { return r >= 250 && g >= 250 && b >= 250 }

func isGreen(r, g, b uint32) bool { return g > 120 && r < 100 && b < 100 }

// TestRasterConcavePolygonNotOverFilled 是 18588.xls 装饰横幅的钉子（凹多边形）。
//
// 老实现用「从第 0 个顶点出发的三角形扇」填充多边形，只对凸多边形成立。横幅里的
// 每个「描边」都是一条凹的轮廓带，扇形填充会把这些细线糊成实心色块（骰子、雪花
// 都变成了纯色斑）。正确做法是路径级扫描线填充。
func TestRasterConcavePolygonNotOverFilled(t *testing.T) {
	const size = 200
	records := [][]byte{
		rec(META_SETWINDOWORG, 0, 0),
		rec(META_SETWINDOWEXT, size, size),
		createBrushRecord(BS_SOLID, ColorRef{Green: 200}),
		createPenRecord(PS_NULL, ColorRef{}),
		rec(META_SELECTOBJECT, 0),
		rec(META_SELECTOBJECT, 1),
		// 「梳子」形：中间 y=60..80 只有左侧 x=20..60 有料，右侧是缺口。
		// 从 (20,20) 出发的三角形扇一定会把缺口糊满（(100,70) 落在扇形三角形内），
		// 所以这个形状能区分「扇形填充」和「正确的路径填充」。
		createPolygonRecord(
			PointS{X: 20, Y: 20},
			PointS{X: 180, Y: 20},
			PointS{X: 180, Y: 60},
			PointS{X: 60, Y: 60},
			PointS{X: 60, Y: 80},
			PointS{X: 180, Y: 80},
			PointS{X: 180, Y: 120},
			PointS{X: 20, Y: 120},
		),
	}

	img, err := RenderToImage(buildPlaceableWMF(records), size, size)
	if err != nil {
		t.Fatalf("RenderToImage: %v", err)
	}

	at := func(x, y int) (uint32, uint32, uint32) {
		r, g, b, _ := img.At(x, y).RGBA()
		return r >> 8, g >> 8, b >> 8
	}

	// 上臂 / 中臂 / 下臂：必须被填充。
	for _, p := range [][2]int{{40, 40}, {100, 40}, {40, 70}, {100, 100}, {40, 110}} {
		if r, g, b := at(p[0], p[1]); !isGreen(r, g, b) {
			t.Errorf("%v = (%d,%d,%d), want green: interior of outline must be filled", p, r, g, b)
		}
	}
	// 缺口：在包围盒内、但在轮廓外，必须保持白色。
	for _, p := range [][2]int{{100, 70}, {150, 70}, {170, 75}} {
		if r, g, b := at(p[0], p[1]); !isWhite(r, g, b) {
			t.Errorf("%v = (%d,%d,%d), want white: concave notch must not be over-filled", p, r, g, b)
		}
	}
}

// TestRasterPolyPolygonAlternateCancels 校验 META_POLYPOLYGON 在 ALTERNATE（奇偶）
// 填充模式下，重叠子多边形必须相互抵消。
//
// 老实现把每个子多边形单独用 Over 填一遍，重叠区永远是实心。
func TestRasterPolyPolygonAlternateCancels(t *testing.T) {
	const size = 200
	records := [][]byte{
		rec(META_SETWINDOWORG, 0, 0),
		rec(META_SETWINDOWEXT, size, size),
		rec(META_SETPOLYFILLMODE, ALTERNATE),
		createBrushRecord(BS_SOLID, ColorRef{Green: 200}),
		createPenRecord(PS_NULL, ColorRef{}),
		rec(META_SELECTOBJECT, 0),
		rec(META_SELECTOBJECT, 1),
		createPolyPolygonRecord(
			[]PointS{{X: 20, Y: 20}, {X: 100, Y: 20}, {X: 100, Y: 100}, {X: 20, Y: 100}},
			[]PointS{{X: 60, Y: 60}, {X: 140, Y: 60}, {X: 140, Y: 140}, {X: 60, Y: 140}},
		),
	}

	img, err := RenderToImage(buildPlaceableWMF(records), size, size)
	if err != nil {
		t.Fatalf("RenderToImage: %v", err)
	}
	at := func(x, y int) (uint32, uint32, uint32) {
		r, g, b, _ := img.At(x, y).RGBA()
		return r >> 8, g >> 8, b >> 8
	}

	if r, g, b := at(80, 80); !isWhite(r, g, b) {
		t.Errorf("overlap (80,80) = (%d,%d,%d), want white: ALTERNATE must cancel overlapping sub-polygons", r, g, b)
	}
	for _, p := range [][2]int{{30, 30}, {130, 130}} {
		if r, g, b := at(p[0], p[1]); !isGreen(r, g, b) {
			t.Errorf("%v = (%d,%d,%d), want green: non-overlapping area must be filled", p, r, g, b)
		}
	}
}

// TestRasterFrameOnlyRectangleDrawsNothing 是 18588.xls 最后一行黑线的钉子。
//
// 该文件的第一条绘制记录是一条铺满整幅、画刷为 BS_NULL 的 META_RECTANGLE（EPS
// 转 WMF 时用来声明画面边框）。画笔是 1px 黑色 PS_SOLID，GDI 只会在画布最下 /
// 最右一行留下一根发丝线，而 Excel / WPS 干脆一根线都不画。老实现无条件
// strokeRect，于是每张横幅底部都多了一条整行纯黑。
func TestRasterFrameOnlyRectangleDrawsNothing(t *testing.T) {
	const size = 200
	records := [][]byte{
		rec(META_SETWINDOWORG, 0, 0),
		rec(META_SETWINDOWEXT, size, size),
		createBrushRecord(BS_NULL, ColorRef{}),
		createPenRecord(PS_SOLID, ColorRef{}),
		rec(META_SELECTOBJECT, 0),
		rec(META_SELECTOBJECT, 1),
		// 右 / 下边界刻意落在画布内，复现「最后一行 / 最后一列被描黑」。
		rec(META_RECTANGLE, 0, 0, size, size-1),
	}

	img, err := RenderToImage(buildPlaceableWMF(records), size, size)
	if err != nil {
		t.Fatalf("RenderToImage: %v", err)
	}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			if r>>8 < 40 && g>>8 < 40 && bl>>8 < 40 {
				t.Fatalf("(%d,%d) = (%d,%d,%d), want no border: a canvas-covering hollow RECTANGLE only declares the frame",
					x, y, r>>8, g>>8, bl>>8)
			}
		}
	}
}
