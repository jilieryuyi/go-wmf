package wmf

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// createBrushRecord 生成一条 META_CREATEBRUSHINDIRECT（LOGBRUSH）。
// style 传 BS_NULL 表示「空心画刷」，这种画刷不填充任何像素。
func createBrushRecord(style uint16, c ColorRef) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, uint32(7)) // 7 words = 14 bytes
	_ = binary.Write(&b, binary.LittleEndian, uint16(META_CREATEBRUSHINDIRECT))
	_ = binary.Write(&b, binary.LittleEndian, style)
	_ = binary.Write(&b, binary.LittleEndian, c)
	_ = binary.Write(&b, binary.LittleEndian, uint16(0)) // lbHatch
	return b.Bytes()
}

// createPolygonRecord 生成一条 META_POLYGON。
//
// 注意 RecordSize 里要算上 NumberOfPoints 这个字：META_POLYGON 的载荷是
// 「点数 + 点数组」，不是纯点数组（用通用的 rec() 拼会少写一个字段，
// 解析端会把第一个坐标当成点数，然后一路读到 EOF）。
func createPolygonRecord(points ...PointS) []byte {
	var b bytes.Buffer
	words := uint32(3 + 1 + 2*len(points))
	_ = binary.Write(&b, binary.LittleEndian, words)
	_ = binary.Write(&b, binary.LittleEndian, uint16(META_POLYGON))
	_ = binary.Write(&b, binary.LittleEndian, uint16(len(points)))
	for _, p := range points {
		_ = binary.Write(&b, binary.LittleEndian, p.X)
		_ = binary.Write(&b, binary.LittleEndian, p.Y)
	}
	return b.Bytes()
}

// createPenRecord 生成一条 META_CREATEPENINDIRECT（LOGPEN）。
func createPenRecord(style uint16, c ColorRef) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, uint32(8)) // 8 words = 16 bytes
	_ = binary.Write(&b, binary.LittleEndian, uint16(META_CREATEPENINDIRECT))
	_ = binary.Write(&b, binary.LittleEndian, style)
	_ = binary.Write(&b, binary.LittleEndian, int16(1)) // width
	_ = binary.Write(&b, binary.LittleEndian, int16(0)) // height (unused)
	_ = binary.Write(&b, binary.LittleEndian, c)
	return b.Bytes()
}

// TestRasterNullBrushDoesNotFill 是 18588.xls 的钉子。
//
// 那个文件里的装饰横幅用的画刷是 BS_NULL（空心），而 GDI 的默认画刷本来就是
// BS_NULL。这类 WMF 常会先画一个整幅大小的 META_RECTANGLE，本意是「什么都不填，
// 只要一个边框」——因为 BS_NULL 意味着不填。老实现无视 BrushStyle，直接拿
// brushColor() 填充，而 brushColor() 在所有通道为 0 时回落成纯黑，于是整张图
// 变成黑底。SVG 后端（device_render.go 的 applyBrush）一直是对的，只有光栅
// 后端漏了这个判断，所以缺陷只在图片输出里出现。
func TestRasterNullBrushDoesNotFill(t *testing.T) {
	const size = 200
	records := [][]byte{
		rec(META_SETWINDOWORG, 0, 0),
		rec(META_SETWINDOWEXT, size, size),
	}

	// 对象表序号 0：空心画刷（黑色）+ 黑色细边。整幅矩形应当只留一道边框。
	records = append(records, createBrushRecord(BS_NULL, ColorRef{}))
	records = append(records, createPenRecord(PS_SOLID, ColorRef{}))

	// 对象表序号 2：不透明绿色画刷 + 空画笔（只有填充，没有描边）。
	records = append(records, createBrushRecord(BS_SOLID, ColorRef{Red: 0, Green: 200, Blue: 0}))
	records = append(records, createPenRecord(PS_NULL, ColorRef{}))

	records = append(records,
		rec(META_SELECTOBJECT, 0), // 选空心画刷
		rec(META_SELECTOBJECT, 1),
		rec(META_RECTANGLE, size-1, size-1, 0, 0), // 铺满画布，应当不填充
		// 接着用绿色画刷画一个多边形：这一块必须真的被填上。
		rec(META_SELECTOBJECT, 2),
		rec(META_SELECTOBJECT, 3),
		createPolygonRecord(
			PointS{X: 20, Y: 20},
			PointS{X: 180, Y: 20},
			PointS{X: 180, Y: 180},
			PointS{X: 20, Y: 180},
		),
	)

	img, err := RenderToImage(buildPlaceableWMF(records), 400, 400)
	if err != nil {
		t.Fatalf("RenderToImage: %v", err)
	}
	b := img.Bounds()
	if b.Dx() < 2 || b.Dy() < 2 {
		t.Fatalf("渲染尺寸异常: %v", b)
	}

	corner := func(x, y int) (uint32, uint32, uint32) {
		r, g, bl, _ := img.At(x, y).RGBA()
		return r >> 8, g >> 8, bl >> 8
	}

	// 四个角在 BS_NULL 矩形覆盖范围内，却不在绿色多边形内：必须是白底。
	for _, p := range [][2]int{
		{b.Min.X, b.Min.Y},
		{b.Max.X - 1, b.Min.Y},
		{b.Min.X, b.Max.Y - 1},
		{b.Max.X - 1, b.Max.Y - 1},
	} {
		r, g, bl := corner(p[0], p[1])
		if r < 250 || g < 250 || bl < 250 {
			t.Errorf("角点 %v = (%d,%d,%d)，want 接近白色 —— BS_NULL 画刷不该填充", p, r, g, bl)
		}
	}

	// 画布正中应落在绿色多边形内，证明 BS_SOLID 画刷照常填充。
	cx, cy := (b.Min.X+b.Max.X)/2, (b.Min.Y+b.Max.Y)/2
	r, g, bl := corner(cx, cy)
	if !(g > 120 && r < 100 && bl < 100) {
		t.Errorf("中心 %v = (%d,%d,%d)，want 偏绿 —— BS_SOLID 画刷必须仍然填充", [2]int{cx, cy}, r, g, bl)
	}
}
