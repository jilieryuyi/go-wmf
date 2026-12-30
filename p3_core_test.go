package wmf

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"reflect"
	"strings"
	"testing"
)

// runP3Suite 覆盖 P3：路径/几何辅助、画笔与画刷解析、栅格填充与描边、SVG 输出、映射状态及样本回归。
// 入口由 wmf_test.go 的 TestNewWMFTestdata 调用，避免新增顶层 Test* 影响覆盖清单。
func runP3Suite(t *testing.T) {
	t.Run("P3Helpers", p3SuiteHelpers)
	t.Run("P3BrushPenHelpers", p3SuiteBrushPenHelpers)
	t.Run("P3PolygonFill", p3SuitePolygonFill)
	t.Run("P3PolygonSVG", p3SuitePolygonSVG)
	t.Run("P3PenWidth", p3SuitePenWidth)
	t.Run("P3PenStyles", p3SuitePenStyles)
	t.Run("P3PenCapsJoins", p3SuitePenCapsJoins)
	t.Run("P3Hatch", p3SuiteHatch)
	t.Run("P3BrushDefaults", p3SuiteBrushDefaults)
	t.Run("P3Geometry", p3SuiteGeometry)
	t.Run("P3PixelPatBlt", p3SuitePixelPatBlt)
	t.Run("P3MappingState", p3SuiteMappingState)
	t.Run("P3DeviceErrors", p3SuiteDeviceErrors)
	t.Run("P3SamplesRender", p3SuiteSamplesRender)
}

// ---------------------------------------------------------------------------
// 颜色、构建器与断言辅助
// ---------------------------------------------------------------------------

var (
	p3White = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	p3Black = color.RGBA{R: 0, G: 0, B: 0, A: 255}
	p3Red   = color.RGBA{R: 255, G: 0, B: 0, A: 255}
	p3Green = color.RGBA{R: 0, G: 200, B: 0, A: 255}
	p3Blue  = color.RGBA{R: 0, G: 0, B: 255, A: 255}

	p3RefRed   = ColorRef{Red: 255}
	p3RefGreen = ColorRef{Green: 200}
	p3RefBlue  = ColorRef{Blue: 255}
	p3RefBlack = ColorRef{}
)

// p3Canvas 生成带 200x200 窗口的文档，避免 Raster/SVG 回退到 1x1 画布。
func p3Canvas(records ...[]byte) []byte {
	all := make([][]byte, 0, len(records)+1)
	all = append(all, p2SetWindowExtRec(200, 200))
	all = append(all, records...)
	s := p1Spec(all...)
	s.maxRecord = 4096
	return s.build()
}

func p3RasterLimited(t *testing.T, maxW, maxH float64, records ...[]byte) *RasterDevice {
	t.Helper()
	dev := NewRasterDevice(maxW, maxH)
	p2Parse(t, p3Canvas(records...), WithDevice(dev))
	return dev
}

func p3Raster(t *testing.T, records ...[]byte) *RasterDevice {
	t.Helper()
	return p3RasterLimited(t, 720, 720, records...)
}

func p3SVGWith(t *testing.T, maxW, maxH float64, records ...[]byte) string {
	t.Helper()
	out, err := RenderToSVG(p3Canvas(records...), maxW, maxH)
	if err != nil {
		t.Fatalf("RenderToSVG: unexpected error: %v", err)
	}
	return string(out)
}

func p3SVG(t *testing.T, records ...[]byte) string {
	t.Helper()
	return p3SVGWith(t, 200, 200, records...)
}

func p3At(dev *RasterDevice, x, y int) color.RGBA {
	if dev == nil || dev.img == nil {
		return color.RGBA{}
	}
	b := dev.img.Bounds()
	if x < b.Min.X || x >= b.Max.X || y < b.Min.Y || y >= b.Max.Y {
		return color.RGBA{}
	}
	return dev.img.RGBAAt(x, y)
}

func p3WantPixel(t *testing.T, dev *RasterDevice, x, y int, want color.RGBA, label string) {
	t.Helper()
	if got := p3At(dev, x, y); got != want {
		t.Errorf("%s: pixel(%d,%d) = %+v, want %+v", label, x, y, got, want)
	}
}

func p3CountColor(dev *RasterDevice, want color.RGBA) int {
	if dev == nil || dev.img == nil {
		return 0
	}
	n := 0
	b := dev.img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if dev.img.RGBAAt(x, y) == want {
				n++
			}
		}
	}
	return n
}

func p3AllPixelsAre(dev *RasterDevice, want color.RGBA) bool {
	if dev == nil || dev.img == nil {
		return false
	}
	return p3CountColor(dev, want) == dev.img.Bounds().Dx()*dev.img.Bounds().Dy()
}

// p3AfterDefs returns the drawing markup after the <defs> block, so negative
// stroke assertions do not match the hatch pattern tile path itself.
func p3AfterDefs(svg string) string {
	if i := strings.Index(svg, "</defs>"); i >= 0 {
		return svg[i+len("</defs>"):]
	}
	return svg
}

func p3WantContains(t *testing.T, s, sub, label string) {
	t.Helper()
	if !strings.Contains(s, sub) {
		t.Errorf("%s: missing %q in %q", label, sub, s)
	}
}

func p3WantNotContains(t *testing.T, s, sub, label string) {
	t.Helper()
	if strings.Contains(s, sub) {
		t.Errorf("%s: unexpected %q in %q", label, sub, s)
	}
}

func p3SetPixelRec(c ColorRef, y, x int16) []byte {
	return p1Rec(META_SETPIXEL, p2ColorBytes(c), p1I16(y, x))
}

func p3PolylineRec(points ...PointS) []byte {
	return p1PolyRecord(META_POLYLINE, uint16(len(points)), points...)
}

func p3PolygonRec(points ...PointS) []byte {
	return p1PolyRecord(META_POLYGON, uint16(len(points)), points...)
}

// p3Square 返回左上、右上、右下、左下四个点的闭合方块。
func p3Square(left, top, right, bottom int16) []PointS {
	return []PointS{{X: left, Y: top}, {X: right, Y: top}, {X: right, Y: bottom}, {X: left, Y: bottom}}
}

// p3SquareRec 生成填充方块 (left,top)-(right,bottom) 的 POLYGON 记录。
func p3SquareRec(left, top, right, bottom int16) []byte {
	return p3PolygonRec(p3Square(left, top, right, bottom)...)
}

func p3Area(poly []p3Point) float64 {
	area := 0.0
	n := len(poly)
	for i := 0; i < n; i++ {
		a := poly[i]
		b := poly[(i+1)%n]
		area += a[0]*b[1] - b[0]*a[1]
	}
	return area
}

func p3PointsDeepEqual(got, want [][]p3Point, label string, t *testing.T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %v, want %v", label, got, want)
	}
}

func p3FloatSlicesEqual(a, b []float64, label string, t *testing.T) {
	t.Helper()
	if !reflect.DeepEqual(a, b) {
		t.Errorf("%s = %v, want %v", label, a, b)
	}
}

// ---------------------------------------------------------------------------
// P3Helpers：p3_path.go 的纯函数
// ---------------------------------------------------------------------------

func p3SuiteHelpers(t *testing.T) {
	t.Run("SamePoint", func(t *testing.T) {
		if !p3SamePoint(p3Point{1, 2}, p3Point{1 + 1e-10, 2 - 1e-10}) {
			t.Error("points within 1e-9 should be the same")
		}
		if p3SamePoint(p3Point{1, 2}, p3Point{1 + 1e-8, 2}) {
			t.Error("points 1e-8 apart on x should differ")
		}
		if p3SamePoint(p3Point{1, 2}, p3Point{1, 2 + 1e-8}) {
			t.Error("points 1e-8 apart on y should differ")
		}
	})

	t.Run("CleanPoints", func(t *testing.T) {
		in := []p3Point{{0, 0}, {0, 0}, {1, 0}, {1, 0}, {1, 1}}
		got := p3CleanPoints(in, false)
		want := []p3Point{{0, 0}, {1, 0}, {1, 1}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("open clean = %v, want %v", got, want)
		}
		got[0] = p3Point{9, 9}
		if in[0] != (p3Point{0, 0}) {
			t.Error("p3CleanPoints must return a new slice independent of its input")
		}

		ring := []p3Point{{0, 0}, {1, 0}, {1, 1}, {0, 0}}
		if got := p3CleanPoints(ring, true); !reflect.DeepEqual(got, []p3Point{{0, 0}, {1, 0}, {1, 1}}) {
			t.Errorf("closed clean = %v, want trailing duplicate removed", got)
		}
		if got := p3CleanPoints(ring, false); len(got) != 4 {
			t.Errorf("open clean of ring = %v, want 4 points", got)
		}
		if got := p3CleanPoints(nil, true); len(got) != 0 || got == nil {
			t.Errorf("nil input = %v, want non-nil empty slice", got)
		}
		if got := p3CleanPoints([]p3Point{{3, 4}}, true); len(got) != 1 {
			t.Errorf("single point = %v, want 1 point", got)
		}
	})

	t.Run("EnsureOrientation", func(t *testing.T) {
		pos := []p3Point{{0, 0}, {1, 0}, {1, 1}}
		got := p3EnsureOrientation(pos)
		if len(got) != 3 || &got[0] != &pos[0] {
			t.Fatalf("positive polygon should return the input slice unchanged, got %v", got)
		}
		neg := []p3Point{{0, 0}, {1, 1}, {1, 0}}
		got = p3EnsureOrientation(neg)
		want := []p3Point{{1, 0}, {1, 1}, {0, 0}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("negative polygon reversed = %v, want %v", got, want)
		}
		if neg[0] != (p3Point{0, 0}) || neg[1] != (p3Point{1, 1}) || neg[2] != (p3Point{1, 0}) {
			t.Errorf("input slice was modified: %v", neg)
		}
		if a := p3Area(got); a <= 0 {
			t.Errorf("reversed polygon area = %v, want > 0", a)
		}
		if out := p3EnsureOrientation(nil); len(out) != 0 {
			t.Errorf("nil polygon = %v, want empty", out)
		}
		if out := p3EnsureOrientation([]p3Point{{3, 4}}); len(out) != 1 || out[0] != (p3Point{3, 4}) {
			t.Errorf("single point = %v, want unchanged", out)
		}
	})

	t.Run("RectRing", func(t *testing.T) {
		got := p3RectRing(10, 20, 30, 40)
		want := []p3Point{{10, 20}, {40, 20}, {40, 60}, {10, 60}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("p3RectRing = %v, want %v", got, want)
		}
	})

	t.Run("EllipseSteps", func(t *testing.T) {
		for _, tc := range []struct {
			rx, ry float64
			want   int
		}{
			{1, 1, 24}, {10, 10, 32}, {30, 30, 95}, {300, 300, 720},
			{0, 0, 24}, {0, 10, 32}, {10, 0, 32}, {-10, -10, 32},
		} {
			if got := p3EllipseSteps(tc.rx, tc.ry); got != tc.want {
				t.Errorf("p3EllipseSteps(%v,%v) = %d, want %d", tc.rx, tc.ry, got, tc.want)
			}
		}
	})

	t.Run("EllipsePoints", func(t *testing.T) {
		const cx, cy, rx, ry = 50.0, 60.0, 30.0, 10.0
		pts := p3EllipsePoints(cx, cy, rx, ry)
		if want := p3EllipseSteps(rx, ry); len(pts) != want {
			t.Fatalf("len = %d, want %d", len(pts), want)
		}
		for i, p := range pts {
			u, v := (p[0]-cx)/rx, (p[1]-cy)/ry
			if p2AlmostEqual(u*u+v*v, 1) == false {
				t.Errorf("point[%d] = %v not on ellipse (norm %v)", i, p, u*u+v*v)
			}
		}
		if p3SamePoint(pts[0], pts[len(pts)-1]) {
			t.Error("closed ellipse should not repeat its first point")
		}
		if a := p3Area(pts); a <= 0 {
			t.Errorf("ellipse area = %v, want > 0", a)
		}
	})

	t.Run("ArcQuarterSteps", func(t *testing.T) {
		for _, tc := range []struct {
			rx, ry float64
			want   int
		}{
			{10, 10, 8}, {0.1, 0.1, 4}, {20, 20, 16}, {30, 30, 24},
			{100, 100, 79}, {1000, 1000, 180}, {-10, -10, 8}, {0, 10, 8}, {0, 0, 4},
		} {
			if got := p3ArcQuarterSteps(tc.rx, tc.ry); got != tc.want {
				t.Errorf("p3ArcQuarterSteps(%v,%v) = %d, want %d", tc.rx, tc.ry, got, tc.want)
			}
		}
	})

	t.Run("RoundRectPoints", func(t *testing.T) {
		const x, y, ww, hh, rx, ry = 10.0, 20.0, 100.0, 60.0, 10.0, 10.0
		pts := p3RoundRectPoints(x, y, ww, hh, rx, ry)
		steps := p3ArcQuarterSteps(rx, ry)
		if want := 4 + 4*steps; len(pts) != want {
			t.Fatalf("len = %d, want %d", len(pts), want)
		}
		if pts[0] != (p3Point{x + rx, y}) {
			t.Errorf("first point = %v, want (%v,%v)", pts[0], x+rx, y)
		}
		if p3SamePoint(pts[0], pts[len(pts)-1]) {
			t.Error("p3RoundRectPoints must not append a closing duplicate")
		}
		for i, p := range pts {
			if p[0] < x-1e-9 || p[0] > x+ww+1e-9 || p[1] < y-1e-9 || p[1] > y+hh+1e-9 {
				t.Errorf("point[%d] = %v outside bounds", i, p)
			}
		}
		// 每个弧段的首个采样点与直边端点或上一弧段终点重合，清理后顶点数不应减少。
		if got := p3CleanPoints(pts, true); len(got) != len(pts) {
			t.Errorf("cleaned len = %d, want %d (arc starts coincide with straight-edge endpoints)", len(got), len(pts))
		}
		if got := p3CleanPoints(pts, false); len(got) != len(pts) {
			t.Errorf("open clean len = %d, want %d (no consecutive duplicates)", len(got), len(pts))
		}

		// 退化条件回退到矩形环。
		for _, d := range [][6]float64{
			{0, 0, 100, 100, 0, 10}, {0, 0, 100, 100, 10, 0},
			{0, 0, 0, 100, 10, 10}, {0, 0, 100, 0, 10, 10}, {0, 0, -5, 100, 10, 10},
		} {
			if got := p3RoundRectPoints(d[0], d[1], d[2], d[3], d[4], d[5]); !reflect.DeepEqual(got, p3RectRing(d[0], d[1], d[2], d[3])) {
				t.Errorf("degenerate %v = %v, want rect ring", d, got)
			}
		}

		// rx/ry 超过半宽半高时钳制到一半。
		big := p3RoundRectPoints(0, 0, 100, 100, 200, 200)
		if want := 4 + 4*p3ArcQuarterSteps(50, 50); len(big) != want {
			t.Errorf("clamped len = %d, want %d", len(big), want)
		}
		if big[0] != (p3Point{50, 0}) {
			t.Errorf("clamped first point = %v, want (50,0)", big[0])
		}
		for i, p := range big {
			if p[0] < -1e-9 || p[0] > 100+1e-9 || p[1] < -1e-9 || p[1] > 100+1e-9 {
				t.Errorf("clamped point[%d] = %v outside bounds", i, p)
			}
		}
	})

	t.Run("ArcSpan", func(t *testing.T) {
		for _, tc := range []struct {
			name              string
			sx, sy, ex, ey    float64
			wantA0, wantDelta float64
			wantSteps         int
		}{
			{"top-to-right", 50, 10, 100, 50, -math.Pi / 2, math.Pi / 2, 12},
			{"right-to-top", 100, 50, 50, 10, 0, 3 * math.Pi / 2, 36},
			{"right-to-left", 100, 50, 20, 50, 0, math.Pi, 24},
			{"right-to-bottom", 100, 50, 50, 100, 0, math.Pi / 2, 12},
			{"full-circle", 50, 10, 50, 10, -math.Pi / 2, 2 * math.Pi, 48},
			{"bottom-to-top", 50, 80, 50, 20, math.Pi / 2, math.Pi, 24},
		} {
			a0, delta, steps := p3ArcSpan(50, 50, 30, 30, tc.sx, tc.sy, tc.ex, tc.ey)
			p2Almost(t, a0, tc.wantA0, tc.name+" a0")
			p2Almost(t, delta, tc.wantDelta, tc.name+" delta")
			if steps != tc.wantSteps {
				t.Errorf("%s steps = %d, want %d", tc.name, steps, tc.wantSteps)
			}
		}
	})

	t.Run("ArcPoints", func(t *testing.T) {
		const cx, cy, rx, ry = 50.0, 50.0, 30.0, 10.0
		a0, delta := 0.0, math.Pi/2
		pts := p3ArcPoints(cx, cy, rx, ry, a0, delta, 4)
		if len(pts) != 5 {
			t.Fatalf("len = %d, want steps+1 = 5", len(pts))
		}
		if !p3SamePoint(pts[0], p3Point{cx + rx, cy}) {
			t.Errorf("first point = %v, want (%v,%v)", pts[0], cx+rx, cy)
		}
		if !p3SamePoint(pts[4], p3Point{cx, cy + ry}) {
			t.Errorf("last point = %v, want (%v,%v)", pts[4], cx, cy+ry)
		}
		for i, p := range pts {
			u, v := (p[0]-cx)/rx, (p[1]-cy)/ry
			if !p2AlmostEqual(u*u+v*v, 1) {
				t.Errorf("point[%d] = %v not on ellipse", i, p)
			}
		}
		one := p3ArcPoints(cx, cy, rx, ry, 0, math.Pi/2, 1)
		if len(one) != 2 || !p3SamePoint(one[0], p3Point{cx + rx, cy}) || !p3SamePoint(one[1], p3Point{cx, cy + ry}) {
			t.Errorf("steps=1 points = %v, want the two endpoints", one)
		}
	})

	t.Run("CirclePoints", func(t *testing.T) {
		for _, tc := range []struct {
			r    float64
			want int
		}{{5, 24}, {0.2, 12}, {100, 96}} {
			pts := p3CirclePoints(50, 50, tc.r)
			if len(pts) != tc.want {
				t.Errorf("circle r=%v: len = %d, want %d", tc.r, len(pts), tc.want)
				continue
			}
			for i, p := range pts {
				if d := math.Hypot(p[0]-50, p[1]-50); !p2AlmostEqual(d, tc.r) {
					t.Errorf("circle r=%v: point[%d] distance = %v", tc.r, i, d)
				}
			}
			if a := p3Area(pts); a <= 0 {
				t.Errorf("circle r=%v: area = %v, want > 0", tc.r, a)
			}
		}
	})

	t.Run("Segments", func(t *testing.T) {
		open := []p3Point{{0, 0}, {10, 0}, {10, 10}}
		segs := p3Segments(open, false)
		wantOpen := [][2]p3Point{{{0, 0}, {10, 0}}, {{10, 0}, {10, 10}}}
		if !reflect.DeepEqual(segs, wantOpen) {
			t.Errorf("open segments = %v, want %v", segs, wantOpen)
		}
		ring := []p3Point{{0, 0}, {10, 0}, {10, 10}}
		segs = p3Segments(ring, true)
		wantRing := [][2]p3Point{{{0, 0}, {10, 0}}, {{10, 0}, {10, 10}}, {{10, 10}, {0, 0}}}
		if !reflect.DeepEqual(segs, wantRing) {
			t.Errorf("closed segments = %v, want %v", segs, wantRing)
		}
		if got := p3Segments([]p3Point{{0, 0}}, false); got != nil {
			t.Errorf("single point segments = %v, want nil", got)
		}
		if got := p3Segments(nil, true); got != nil {
			t.Errorf("empty segments = %v, want nil", got)
		}
		dup := []p3Point{{0, 0}, {0, 0}, {10, 0}, {10, 0}}
		if got := p3Segments(dup, false); len(got) != 1 || got[0] != ([2]p3Point{{0, 0}, {10, 0}}) {
			t.Errorf("zero-length segments should be skipped, got %v", got)
		}
	})

	t.Run("DashRuns", func(t *testing.T) {
		line := []p3Point{{0, 0}, {20, 0}}
		got := p3DashRuns(line, false, []float64{6, 4})
		want := [][]p3Point{{{0, 0}, {6, 0}}, {{10, 0}, {16, 0}}}
		p3PointsDeepEqual(got, want, "line {6,4}", t)

		// 空/非法模式退化为整条折线。
		full := [][]p3Point{{{0, 0}, {20, 0}}}
		for _, pat := range [][]float64{nil, {}, {6, 0}, {6, -4}, {-1, 2, 3}} {
			if got := p3DashRuns(line, false, pat); !reflect.DeepEqual(got, full) {
				t.Errorf("pattern %v: runs = %v, want whole line %v", pat, got, full)
			}
		}
		// 空模式保留折线的每个顶点。
		corner := []p3Point{{0, 0}, {10, 0}, {10, 10}}
		if got := p3DashRuns(corner, false, nil); !reflect.DeepEqual(got, [][]p3Point{{{0, 0}, {10, 0}, {10, 10}}}) {
			t.Errorf("corner whole run = %v", got)
		}

		// 跨段的 on 连续（joint 去重）不拆分。
		cross := p3DashRuns(corner, false, []float64{20, 10})
		if !reflect.DeepEqual(cross, [][]p3Point{{{0, 0}, {10, 0}, {10, 10}}}) {
			t.Errorf("cross-segment on run = %v, want single joined run", cross)
		}
		// 虚线跨过折点：第二段在竖直边上重新开始。
		cross2 := p3DashRuns(corner, false, []float64{6, 4})
		wantCross2 := [][]p3Point{{{0, 0}, {6, 0}}, {{10, 0}, {10, 6}}}
		p3PointsDeepEqual(cross2, wantCross2, "corner {6,4}", t)

		// 闭合环自动追加 wrap 段。
		ring := []p3Point{{0, 0}, {10, 0}, {10, 10}, {0, 10}}
		ringRuns := p3DashRuns(ring, true, []float64{10, 10})
		wantRing := [][]p3Point{{{0, 0}, {10, 0}}, {{10, 10}, {0, 10}}}
		p3PointsDeepEqual(ringRuns, wantRing, "closed ring {10,10}", t)

		// 单点、空、全重复点不产生虚线段。
		if got := p3DashRuns([]p3Point{{0, 0}}, false, []float64{6, 4}); got != nil {
			t.Errorf("single point runs = %v, want nil", got)
		}
		if got := p3DashRuns(nil, true, nil); got != nil {
			t.Errorf("empty runs = %v, want nil", got)
		}
		if got := p3DashRuns([]p3Point{{0, 0}, {0, 0}}, false, []float64{6, 4}); got != nil {
			t.Errorf("duplicate points runs = %v, want nil", got)
		}

		// 短于首个 on 长度的线段只产生一个 run。
		short := p3DashRuns([]p3Point{{0, 0}, {5, 0}}, false, []float64{6, 4})
		if !reflect.DeepEqual(short, [][]p3Point{{{0, 0}, {5, 0}}}) {
			t.Errorf("short segment runs = %v, want one run", short)
		}

		// 闭合环模式只有一个 on 段时不额外产生退化 run。
		solid := p3DashRuns(ring, true, nil)
		if len(solid) != 1 || len(solid[0]) != 5 {
			t.Errorf("closed solid runs = %v, want one run including wrap point", solid)
		}
	})

	t.Run("SubPolylineSegment", func(t *testing.T) {
		a, b := p3Point{0, 0}, p3Point{10, 0}
		if got := p3SubPolylineSegment(a, b, -5); got != a {
			t.Errorf("s<0 = %v, want a", got)
		}
		if got := p3SubPolylineSegment(a, b, 0); got != a {
			t.Errorf("s=0 = %v, want a", got)
		}
		if got := p3SubPolylineSegment(a, b, 5); got != (p3Point{5, 0}) {
			t.Errorf("midpoint = %v, want (5,0)", got)
		}
		if got := p3SubPolylineSegment(a, b, 10); got != b {
			t.Errorf("s=l = %v, want b", got)
		}
		if got := p3SubPolylineSegment(a, b, 25); got != b {
			t.Errorf("s>l = %v, want b", got)
		}
		zero := p3Point{3, 4}
		if got := p3SubPolylineSegment(zero, zero, 5); got != zero {
			t.Errorf("zero-length = %v, want a", got)
		}
		d := p3SubPolylineSegment(p3Point{0, 0}, p3Point{3, 4}, 2.5)
		p2Almost(t, d[0], 1.5, "diagonal x")
		p2Almost(t, d[1], 2.0, "diagonal y")
	})
}

// ---------------------------------------------------------------------------
// P3BrushPenHelpers：p3_pen.go 的纯函数与连接/端帽几何
// ---------------------------------------------------------------------------

func p3SuiteBrushPenHelpers(t *testing.T) {
	t.Run("ClassifyBrush", func(t *testing.T) {
		for _, tc := range []struct {
			style uint16
			want  p3BrushKind
		}{
			{uint16(BS_SOLID), p3BrushSolid},
			{uint16(BS_NULL), p3BrushNone},
			{uint16(BS_HATCHED), p3BrushHatch},
			{uint16(BS_PATTERN), p3BrushDefaultSolid},
			{uint16(BS_INDEXED), p3BrushDefaultSolid},
			{uint16(BS_DIBPATTERN), p3BrushDefaultSolid},
			{uint16(BS_DIBPATTERNPT), p3BrushDefaultSolid},
			{uint16(BS_PATTERN8X8), p3BrushDefaultSolid},
			{uint16(BS_DIBPATTERN8X8), p3BrushDefaultSolid},
			{99, p3BrushDefaultSolid},
		} {
			if got := p3ClassifyBrush(tc.style); got != tc.want {
				t.Errorf("p3ClassifyBrush(%d) = %v, want %v", tc.style, got, tc.want)
			}
		}
	})

	t.Run("HatchStyle", func(t *testing.T) {
		for h := uint16(0); h <= uint16(HS_DIAGCROSS); h++ {
			if got := p3HatchStyle(h); got != h {
				t.Errorf("p3HatchStyle(%d) = %d, want unchanged", h, got)
			}
		}
		for _, h := range []uint16{6, 99, 0xFFFF} {
			if got := p3HatchStyle(h); got != uint16(HS_HORIZONTAL) {
				t.Errorf("p3HatchStyle(%d) = %d, want HS_HORIZONTAL", h, got)
			}
		}
	})

	t.Run("HatchHit", func(t *testing.T) {
		cases := []struct {
			hatch  uint16
			x, y   int
			wanted bool
		}{
			{uint16(HS_HORIZONTAL), 0, 0, true}, {uint16(HS_HORIZONTAL), 8, 0, true},
			{uint16(HS_HORIZONTAL), 5, 8, true}, {uint16(HS_HORIZONTAL), -8, 0, true},
			{uint16(HS_HORIZONTAL), 3, -8, true}, {uint16(HS_HORIZONTAL), 0, 1, false},
			{uint16(HS_HORIZONTAL), 5, 7, false}, {uint16(HS_HORIZONTAL), 0, -1, false},

			{uint16(HS_VERTICAL), 0, 3, true}, {uint16(HS_VERTICAL), 8, 3, true},
			{uint16(HS_VERTICAL), -8, 5, true}, {uint16(HS_VERTICAL), 1, 3, false},
			{uint16(HS_VERTICAL), 7, 0, false},

			{uint16(HS_FDIAGONAL), 3, 3, true}, {uint16(HS_FDIAGONAL), 0, 8, true},
			{uint16(HS_FDIAGONAL), 7, 7, true}, {uint16(HS_FDIAGONAL), 0, 0, true},
			{uint16(HS_FDIAGONAL), 0, 1, false}, {uint16(HS_FDIAGONAL), 1, 0, false},
			{uint16(HS_FDIAGONAL), 3, 4, false},
			// 对角线像素化栅格相位与 SVG pattern 瓷砖一致：BDIAGONAL 命中 fx+fy ≡ 1 (mod 8)。
			{uint16(HS_BDIAGONAL), 0, 1, true}, {uint16(HS_BDIAGONAL), 1, 0, true},
			{uint16(HS_BDIAGONAL), 1, 8, true}, {uint16(HS_BDIAGONAL), 2, 1, false},
			{uint16(HS_BDIAGONAL), 0, 2, false}, {uint16(HS_DIAGCROSS), 1, 0, true},

			{uint16(HS_BDIAGONAL), 0, 0, false}, {uint16(HS_BDIAGONAL), 1, 7, false},
			{uint16(HS_BDIAGONAL), 7, 1, false}, {uint16(HS_BDIAGONAL), 8, 1, true},
			{uint16(HS_BDIAGONAL), 1, 1, false}, {uint16(HS_BDIAGONAL), 7, 2, true},
			{uint16(HS_BDIAGONAL), 3, 3, false},

			{uint16(HS_CROSS), 0, 5, true}, {uint16(HS_CROSS), 5, 0, true},
			{uint16(HS_CROSS), 8, 3, true}, {uint16(HS_CROSS), 3, 8, true},
			{uint16(HS_CROSS), 1, 1, false}, {uint16(HS_CROSS), 7, 7, false},

			{uint16(HS_DIAGCROSS), 3, 3, true}, {uint16(HS_DIAGCROSS), 0, 0, true},
			{uint16(HS_DIAGCROSS), 1, 7, false}, {uint16(HS_DIAGCROSS), 7, 1, false},
			{uint16(HS_DIAGCROSS), 1, 1, true}, {uint16(HS_DIAGCROSS), 2, 3, false},
			{uint16(HS_DIAGCROSS), 6, 4, false}, {uint16(HS_DIAGCROSS), 8, 1, true},

			// 未知样式回退为水平线。
			{9, 1, 0, true}, {6, 5, 8, true}, {9, 1, 1, false}, {99, 3, 5, false},
		}
		for _, tc := range cases {
			if got := p3HatchHit(tc.hatch, tc.x, tc.y); got != tc.wanted {
				t.Errorf("p3HatchHit(%d, %d, %d) = %v, want %v", tc.hatch, tc.x, tc.y, got, tc.wanted)
			}
		}
	})

	t.Run("PenVisible", func(t *testing.T) {
		for _, tc := range []struct {
			style uint16
			want  bool
		}{
			{uint16(PS_SOLID), true},
			{uint16(PS_DASH), true},
			{uint16(PS_DASH | PS_ENDCAP_ROUND), true},
			{uint16(PS_NULL), false},
			{uint16(PS_NULL | PS_ENDCAP_FLAT), false},
			{uint16(PS_NULL | PS_JOIN_MITER), false},
		} {
			if got := p3PenVisible(tc.style); got != tc.want {
				t.Errorf("p3PenVisible(%#x) = %v, want %v", tc.style, got, tc.want)
			}
		}
	})

	t.Run("PenWidth", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			w     *WMF
			style uint16
			wx    int16
			want  float64
		}{
			{"null", nil, uint16(PS_NULL), 5, 0},
			{"null-wide-scaled", &WMF{scale: 0.5}, uint16(PS_NULL | PS_ENDCAP_FLAT), 8, 0},
			{"nil-wmf", nil, uint16(PS_SOLID), 3, 3},
			{"scaled-half", &WMF{scale: 0.5}, uint16(PS_SOLID), 3, 1.5},
			{"scale-one", &WMF{scale: 1}, uint16(PS_SOLID), 3, 3},
			{"clamp-to-one", &WMF{scale: 0.5}, uint16(PS_SOLID), 1, 1},
			{"upscaled", &WMF{scale: 2}, uint16(PS_SOLID), 3, 6},
			{"hairline-zero-scaled", &WMF{scale: 0.5}, uint16(PS_SOLID), 0, 1},
			{"hairline-negative-scaled", &WMF{scale: 0.25}, uint16(PS_SOLID), -2, 1},
			{"hairline-nil-wmf", nil, uint16(PS_SOLID), 0, 1},
			{"hairline-negative", nil, uint16(PS_SOLID), -1, 1},
			{"scale-zero", &WMF{scale: 0}, uint16(PS_SOLID), 3, 3},
			{"scale-negative", &WMF{scale: -1}, uint16(PS_SOLID), 3, 3},
		} {
			dc := &wmfDc{pen: Pen{PenStyle: tc.style, Width: PointS{X: tc.wx}}}
			p2Almost(t, p3PenWidth(tc.w, dc), tc.want, tc.name)
		}
	})

	t.Run("PenDashPattern", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			style uint16
			width float64
			want  []float64
		}{
			{"dash-1", uint16(PS_DASH), 1, []float64{3, 2}},
			{"dash-2", uint16(PS_DASH), 2, []float64{6, 4}},
			{"dash-half", uint16(PS_DASH), 0.5, []float64{3, 2}},
			{"dot-1", uint16(PS_DOT), 1, []float64{1, 2}},
			{"dot-2", uint16(PS_DOT), 2, []float64{2, 4}},
			{"alternate-2", uint16(PS_ALTERNATE), 2, []float64{2, 4}},
			{"dashdot-1", uint16(PS_DASHDOT), 1, []float64{3, 2, 1, 2}},
			{"dashdot-2", uint16(PS_DASHDOT), 2, []float64{6, 4, 2, 4}},
			{"dashdotdot-1", uint16(PS_DASHDOTDOT), 1, []float64{3, 2, 1, 2, 1, 2}},
			{"dashdotdot-2", uint16(PS_DASHDOTDOT), 2, []float64{6, 4, 2, 4, 2, 4}},
			{"solid", uint16(PS_SOLID), 1, nil},
			{"null", uint16(PS_NULL), 1, nil},
			{"insideframe", uint16(PS_INSIDEFRAME), 1, nil},
			{"userstyle", uint16(PS_USERSTYLE), 1, nil},
			{"unknown", uint16(15), 1, nil},
			{"dash-with-cap-join", uint16(PS_DASH | PS_ENDCAP_FLAT | PS_JOIN_MITER), 1, []float64{3, 2}},
			{"dot-with-endcap", uint16(PS_DOT | PS_ENDCAP_SQUARE), 3, []float64{3, 6}},
		} {
			p3FloatSlicesEqual(p3PenDashPattern(tc.style, tc.width), tc.want, tc.name, t)
		}
	})

	t.Run("CapJoinCodes", func(t *testing.T) {
		for _, tc := range []struct {
			style uint16
			want  int
		}{
			{uint16(PS_ENDCAP_ROUND), 1},
			{uint16(PS_ENDCAP_SQUARE), 2},
			{uint16(PS_ENDCAP_FLAT), 0},
			{uint16(PS_SOLID | PS_JOIN_MITER), 1}, // endcap 位为 0 即 ROUND
			{0x0300, 1},                           // 未定义端帽位回退 ROUND
			{uint16(PS_ENDCAP_SQUARE | PS_JOIN_BEVEL), 2},
		} {
			if got := p3LineCapCode(tc.style); got != tc.want {
				t.Errorf("p3LineCapCode(%#x) = %d, want %d", tc.style, got, tc.want)
			}
		}
		for _, tc := range []struct {
			style uint16
			want  int
		}{
			{uint16(PS_JOIN_ROUND), 1},
			{uint16(PS_JOIN_BEVEL), 2},
			{uint16(PS_JOIN_MITER), 0},
			{uint16(PS_SOLID | PS_ENDCAP_SQUARE), 1},
			{0x3000, 1},
			{uint16(PS_ENDCAP_FLAT | PS_JOIN_MITER), 0},
		} {
			if got := p3LineJoinCode(tc.style); got != tc.want {
				t.Errorf("p3LineJoinCode(%#x) = %d, want %d", tc.style, got, tc.want)
			}
		}
	})

	t.Run("PolygonEvenOdd", func(t *testing.T) {
		for _, tc := range []struct {
			mode uint16
			want bool
		}{
			{uint16(ALTERNATE), true}, {0, true}, {99, true}, {uint16(WINDING), false},
		} {
			dc := &wmfDc{polyfillmode: tc.mode}
			if got := p3PolygonEvenOdd(dc); got != tc.want {
				t.Errorf("p3PolygonEvenOdd(mode=%d) = %v, want %v", tc.mode, got, tc.want)
			}
		}
	})

	t.Run("BrushAccessorsAndRasterPaint", func(t *testing.T) {
		dc := &wmfDc{
			brush:     LogBrush{BrushStyle: uint16(BS_HATCHED), ColorRef: ColorRef{Red: 1, Green: 2, Blue: 3}, BrushHatch: uint16(HS_CROSS)},
			fillColor: ColorRef{Red: 10, Green: 20, Blue: 30},
			fillMode:  OPAQUE,
		}
		r, g, b := p3BrushForeground(dc)
		if r != 1 || g != 2 || b != 3 {
			t.Errorf("p3BrushForeground = (%d,%d,%d), want (1,2,3)", r, g, b)
		}
		if got := p3BrushBackground(dc); got != (color.RGBA{R: 10, G: 20, B: 30, A: 255}) {
			t.Errorf("p3BrushBackground = %+v", got)
		}
		if !p3BrushOpaque(dc) {
			t.Error("OPAQUE fill mode should be opaque")
		}
		dc.fillMode = TRANSPARENT
		if p3BrushOpaque(dc) {
			t.Error("TRANSPARENT fill mode should not be opaque")
		}

		// Solid 画刷。
		solid := &wmfDc{brush: LogBrush{BrushStyle: uint16(BS_SOLID), ColorRef: p3RefRed}}
		p, ok := p3RasterPaint(solid)
		if !ok || p.isHatch || p.solid != p3Red {
			t.Fatalf("solid raster paint = %+v ok=%v, want red solid", p, ok)
		}
		if c, ok := p.pixel(7, 9); !ok || c != p3Red {
			t.Errorf("solid pixel = %+v ok=%v, want red", c, ok)
		}

		// Hatch 画刷：OPAQUE 未命中的像素用背景色；TRANSPARENT 未命中的像素不绘制。
		hatch := &wmfDc{
			brush:     LogBrush{BrushStyle: uint16(BS_HATCHED), ColorRef: p3RefGreen, BrushHatch: uint16(HS_HORIZONTAL)},
			fillColor: p3RefBlue,
			fillMode:  OPAQUE,
		}
		p, ok = p3RasterPaint(hatch)
		if !ok || !p.isHatch || !p.opaque || p.fg != p3Green || p.bg != p3Blue || p.hatch != uint16(HS_HORIZONTAL) {
			t.Fatalf("hatch raster paint = %+v ok=%v", p, ok)
		}
		if c, ok := p.pixel(3, 0); !ok || c != p3Green {
			t.Errorf("hatch hit pixel = %+v ok=%v, want foreground green", c, ok)
		}
		if c, ok := p.pixel(3, 1); !ok || c != p3Blue {
			t.Errorf("hatch opaque miss pixel = %+v ok=%v, want background blue", c, ok)
		}
		hatch.fillMode = TRANSPARENT
		p, ok = p3RasterPaint(hatch)
		if !ok || p.opaque {
			t.Fatalf("transparent hatch paint = %+v ok=%v", p, ok)
		}
		if c, ok := p.pixel(3, 1); ok {
			t.Errorf("hatch transparent miss pixel = %+v ok=%v, want not painted", c, ok)
		}
		if c, ok := p.pixel(3, 0); !ok || c != p3Green {
			t.Errorf("hatch transparent hit pixel = %+v ok=%v, want foreground", c, ok)
		}

		// BS_NULL 不绘制。
		none := &wmfDc{brush: LogBrush{BrushStyle: uint16(BS_NULL)}}
		if _, ok := p3RasterPaint(none); ok {
			t.Error("BS_NULL brush should not produce a paint")
		}

		// 其余样式回退为纯黑，且未知 hatch 被规范化为水平线。
		for _, style := range []uint16{uint16(BS_PATTERN), uint16(BS_DIBPATTERN), uint16(BS_INDEXED), uint16(BS_PATTERN8X8), uint16(BS_DIBPATTERN8X8), 99} {
			dc := &wmfDc{brush: LogBrush{BrushStyle: style, ColorRef: p3RefRed}}
			p, ok := p3RasterPaint(dc)
			if !ok || p.isHatch || p.solid != p3Black {
				t.Errorf("style %d raster paint = %+v ok=%v, want opaque black", style, p, ok)
			}
		}
		unknown := &wmfDc{brush: LogBrush{BrushStyle: uint16(BS_HATCHED), ColorRef: p3RefRed, BrushHatch: 9}, fillMode: OPAQUE}
		p, ok = p3RasterPaint(unknown)
		if !ok || p.hatch != uint16(HS_HORIZONTAL) {
			t.Fatalf("unknown hatch paint = %+v ok=%v, want normalized HS_HORIZONTAL", p, ok)
		}
		if c, ok := p.pixel(0, 0); !ok || c != p3Red {
			t.Errorf("unknown hatch should behave as horizontal: pixel(0,0) = %+v ok=%v", c, ok)
		}
		if c, ok := p.pixel(0, 3); !ok || c != p3Black {
			t.Errorf("unknown hatch should behave as horizontal: pixel(0,3) = %+v ok=%v, want opaque black background", c, ok)
		}

		if c, ok := p3SolidPaint(p3Blue).pixel(1, 1); !ok || c != p3Blue {
			t.Errorf("p3SolidPaint pixel = %+v ok=%v, want blue", c, ok)
		}
	})

	t.Run("JoinOuter", func(t *testing.T) {
		p1, p2, u1, u2, cross, ok := p3JoinOuter(p3Point{0, 0}, p3Point{10, 0}, p3Point{10, 10}, 5)
		if !ok {
			t.Fatal("right-angle join failed")
		}
		if !p3SamePoint(p1, p3Point{10, -5}) || !p3SamePoint(p2, p3Point{15, 0}) {
			t.Errorf("right-angle outer corners = %v, %v; want (10,-5), (15,0)", p1, p2)
		}
		if !p3SamePoint(u1, p3Point{1, 0}) || !p3SamePoint(u2, p3Point{0, 1}) {
			t.Errorf("directions = %v, %v; want (1,0), (0,1)", u1, u2)
		}
		p2Almost(t, cross, 1, "right-angle cross")

		// 反向转弯：外角镜像。
		p1, p2, _, _, cross, ok = p3JoinOuter(p3Point{0, 0}, p3Point{10, 0}, p3Point{10, -10}, 5)
		if !ok {
			t.Fatal("mirrored join failed")
		}
		if !p3SamePoint(p1, p3Point{10, 5}) || !p3SamePoint(p2, p3Point{15, 0}) {
			t.Errorf("mirrored outer corners = %v, %v; want (10,5), (15,0)", p1, p2)
		}
		if cross >= 0 {
			t.Errorf("mirrored cross = %v, want negative", cross)
		}

		if _, _, _, _, _, ok := p3JoinOuter(p3Point{0, 0}, p3Point{10, 0}, p3Point{20, 0}, 5); ok {
			t.Error("collinear join should report ok=false")
		}
		if _, _, _, _, _, ok := p3JoinOuter(p3Point{0, 0}, p3Point{20, 0}, p3Point{0, 0}, 5); ok {
			t.Error("reversing (collinear) join should report ok=false")
		}
		if _, _, _, _, _, ok := p3JoinOuter(p3Point{10, 0}, p3Point{10, 0}, p3Point{10, 10}, 5); ok {
			t.Error("zero-length incoming segment should report ok=false")
		}
		if _, _, _, _, _, ok := p3JoinOuter(p3Point{0, 0}, p3Point{10, 0}, p3Point{10, 0}, 5); ok {
			t.Error("zero-length outgoing segment should report ok=false")
		}
	})

	t.Run("BevelJoin", func(t *testing.T) {
		got, ok := p3BevelJoin(p3Point{0, 0}, p3Point{10, 0}, p3Point{10, 10}, 5)
		want := []p3Point{{10, 0}, {10, -5}, {15, 0}}
		if !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("p3BevelJoin = %v ok=%v, want %v", got, ok, want)
		}
		if got, ok := p3BevelJoin(p3Point{0, 0}, p3Point{10, 0}, p3Point{20, 0}, 5); ok || got != nil {
			t.Errorf("collinear bevel = %v ok=%v, want nil,false", got, ok)
		}
	})

	t.Run("MiterJoin", func(t *testing.T) {
		got, ok := p3MiterJoin(p3Point{0, 0}, p3Point{10, 0}, p3Point{10, 10}, 5)
		want := []p3Point{{10, 0}, {10, -5}, {15, -5}, {15, 0}}
		if !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("p3MiterJoin = %v ok=%v, want %v", got, ok, want)
		}
		if got, ok := p3MiterJoin(p3Point{0, 0}, p3Point{10, 0}, p3Point{20, 0}, 5); ok || got != nil {
			t.Errorf("collinear miter = %v ok=%v, want nil,false", got, ok)
		}
		// 极锐角回折：斜接点超出 hw*10，必须失败以便回退圆盘。
		if got, ok := p3MiterJoin(p3Point{0, 0}, p3Point{10, 0}, p3Point{0, 1}, 5); ok || got != nil {
			t.Errorf("sharp-angle miter = %v ok=%v, want nil,false", got, ok)
		}
		if got, ok := p3BevelJoin(p3Point{0, 0}, p3Point{10, 0}, p3Point{0, 1}, 5); !ok || len(got) != 3 {
			t.Errorf("sharp-angle bevel = %v ok=%v, want triangle", got, ok)
		}
	})
}

// ---------------------------------------------------------------------------
// P3PolygonFill：Raster 扫描线填充与 ALTERNATE/WINDING 规则
// ---------------------------------------------------------------------------

// p3Star 返回五角星（{5/2} 自交多边形）顶点，中心 (cx,cy)，外接半径 r。
func p3Star(cx, cy, r float64) []PointS {
	outer := make([]PointS, 5)
	for k := 0; k < 5; k++ {
		ang := (float64(-90 + 72*k)) * math.Pi / 180
		outer[k] = PointS{X: int16(math.Round(cx + r*math.Cos(ang))), Y: int16(math.Round(cy + r*math.Sin(ang)))}
	}
	order := []int{0, 2, 4, 1, 3}
	pts := make([]PointS, 5)
	for i, k := range order {
		pts[i] = outer[k]
	}
	return pts
}

func p3SuitePolygonFill(t *testing.T) {
	setup := func(fill, stroke uint16, brush, pen ColorRef) [][]byte {
		return [][]byte{
			p2SetPolyFillModeRec(ALTERNATE),
			p2CreateBrushRec(fill, brush, 0),
			p2CreatePenRec(stroke, 1, 1, pen),
		}
	}

	t.Run("ConvexPolygon", func(t *testing.T) {
		// 三角笔 PS_NULL，只填充红色画刷。
		rows := [][]byte{
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			p3SquareRec(20, 20, 80, 80),
		}
		dev := p3Raster(t, rows...)
		p3WantPixel(t, dev, 20, 20, p3Red, "top-left inside")
		p3WantPixel(t, dev, 79, 79, p3Red, "bottom-right inside")
		p3WantPixel(t, dev, 50, 50, p3Red, "center")
		p3WantPixel(t, dev, 19, 50, p3White, "left outside")
		p3WantPixel(t, dev, 80, 50, p3White, "right outside")
		p3WantPixel(t, dev, 50, 19, p3White, "top outside")
		p3WantPixel(t, dev, 50, 80, p3White, "bottom outside")
		if got, want := p3CountColor(dev, p3Red), 60*60; got != want {
			t.Errorf("filled pixel count = %d, want %d", got, want)
		}
	})

	t.Run("ConcavePolygon", func(t *testing.T) {
		// 凹形箭头（右侧中间向内凹，凹口从 x=60 向右延伸到 80 边界）。
		pts := []PointS{{X: 20, Y: 20}, {X: 80, Y: 20}, {X: 80, Y: 40}, {X: 55, Y: 50}, {X: 80, Y: 60}, {X: 80, Y: 80}, {X: 20, Y: 80}}
		rows := append(setup(BS_SOLID, PS_NULL, p3RefRed, p3RefBlack), p3PolygonRec(pts...))
		dev := p3Raster(t, rows...)
		p3WantPixel(t, dev, 30, 50, p3Red, "left body filled")
		p3WantPixel(t, dev, 70, 30, p3Red, "upper arm filled")
		p3WantPixel(t, dev, 70, 70, p3Red, "lower arm filled")
		p3WantPixel(t, dev, 70, 50, p3White, "notch must stay empty")
		p3WantPixel(t, dev, 65, 50, p3White, "notch near vertex must stay empty")
		p3WantPixel(t, dev, 50, 50, p3Red, "just left of notch vertex")
		p3WantPixel(t, dev, 10, 50, p3White, "outside left")
	})

	starPts := p3Star(50, 50, 30)
	t.Run("SelfIntersectingStarAlternate", func(t *testing.T) {
		rows := append(setup(BS_SOLID, PS_NULL, p3RefRed, p3RefBlack), p2SetPolyFillModeRec(ALTERNATE), p3PolygonRec(starPts...))
		dev := p3Raster(t, rows...)
		p3WantPixel(t, dev, 50, 50, p3White, "even-odd center hole")
		p3WantPixel(t, dev, 50, 25, p3Red, "top tip filled")
		p3WantPixel(t, dev, 50, 75, p3White, "between bottom tips empty")
	})

	t.Run("SelfIntersectingStarWinding", func(t *testing.T) {
		rows := append(setup(BS_SOLID, PS_NULL, p3RefRed, p3RefBlack), p2SetPolyFillModeRec(WINDING), p3PolygonRec(starPts...))
		dev := p3Raster(t, rows...)
		p3WantPixel(t, dev, 50, 50, p3Red, "nonzero center filled")
		p3WantPixel(t, dev, 50, 25, p3Red, "top tip filled")
	})

	t.Run("DefaultModeIsAlternate", func(t *testing.T) {
		rows := [][]byte{
			p2CreateBrushRec(BS_SOLID, p3RefGreen, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			p3PolygonRec(starPts...),
		}
		dev := p3Raster(t, rows...)
		p3WantPixel(t, dev, 50, 50, p3White, "default fill mode behaves as even-odd")
		p3WantPixel(t, dev, 50, 25, p3Green, "tip filled green")
	})

	t.Run("PolyPolygonHoleAlternate", func(t *testing.T) {
		rows := append(setup(BS_SOLID, PS_NULL, p3RefBlue, p3RefBlack),
			p2SetPolyFillModeRec(ALTERNATE),
			createPolyPolygonRecord(p3Square(20, 20, 80, 80), p3Square(35, 35, 65, 65)))
		dev := p3Raster(t, rows...)
		p3WantPixel(t, dev, 50, 50, p3White, "hole white under even-odd")
		p3WantPixel(t, dev, 25, 50, p3Blue, "outer band filled")
		p3WantPixel(t, dev, 68, 50, p3Blue, "right band filled")
		p3WantPixel(t, dev, 10, 10, p3White, "outside white")
	})

	t.Run("PolyPolygonWindingSameOrientation", func(t *testing.T) {
		rows := append(setup(BS_SOLID, PS_NULL, p3RefBlue, p3RefBlack),
			p2SetPolyFillModeRec(WINDING),
			createPolyPolygonRecord(p3Square(20, 20, 80, 80), p3Square(35, 35, 65, 65)))
		dev := p3Raster(t, rows...)
		p3WantPixel(t, dev, 50, 50, p3Blue, "same orientation fills hole under nonzero")
		p3WantPixel(t, dev, 25, 50, p3Blue, "outer band filled")
	})

	t.Run("PolyPolygonWindingOppositeOrientation", func(t *testing.T) {
		inner := []PointS{{X: 35, Y: 35}, {X: 35, Y: 65}, {X: 65, Y: 65}, {X: 65, Y: 35}}
		rows := append(setup(BS_SOLID, PS_NULL, p3RefBlue, p3RefBlack),
			p2SetPolyFillModeRec(WINDING),
			createPolyPolygonRecord(p3Square(20, 20, 80, 80), inner))
		dev := p3Raster(t, rows...)
		p3WantPixel(t, dev, 50, 50, p3White, "reversed inner ring cancels winding")
		p3WantPixel(t, dev, 25, 50, p3Blue, "outer ring still filled")
	})

	t.Run("OverlappingSubPolygons", func(t *testing.T) {
		modeRec := func(mode uint16) [][]byte {
			return append(setup(BS_SOLID, PS_NULL, p3RefRed, p3RefBlack),
				p2SetPolyFillModeRec(mode),
				createPolyPolygonRecord(p3Square(20, 20, 60, 80), p3Square(40, 20, 80, 80)))
		}
		win := p3Raster(t, modeRec(WINDING)...)
		p3WantPixel(t, win, 50, 50, p3Red, "winding: overlap filled")
		p3WantPixel(t, win, 30, 50, p3Red, "winding: left only filled")
		p3WantPixel(t, win, 70, 50, p3Red, "winding: right only filled")
		p3WantPixel(t, win, 85, 50, p3White, "winding: outside empty")

		alt := p3Raster(t, modeRec(ALTERNATE)...)
		p3WantPixel(t, alt, 50, 50, p3White, "alternate: overlap cancels")
		p3WantPixel(t, alt, 30, 50, p3Red, "alternate: left only filled")
		p3WantPixel(t, alt, 70, 50, p3Red, "alternate: right only filled")
		p3WantPixel(t, alt, 85, 50, p3White, "alternate: outside empty")
	})

	t.Run("DegenerateSubPolygonsSkipped", func(t *testing.T) {
		rows := append(setup(BS_SOLID, PS_NULL, p3RefGreen, p3RefBlack),
			createPolyPolygonRecord([]PointS{{X: 10, Y: 10}, {X: 40, Y: 40}}, p3Square(20, 20, 80, 80), []PointS{{X: 5, Y: 5}}))
		dev := p3Raster(t, rows...)
		p3WantPixel(t, dev, 50, 50, p3Green, "valid sub-polygon still filled")
		p3WantPixel(t, dev, 11, 11, p3White, "2-point sub-polygon skipped")
		p3WantPixel(t, dev, 5, 5, p3White, "1-point sub-polygon skipped")
	})

	t.Run("OnlyDegenerateSubPolygons", func(t *testing.T) {
		rows := append(setup(BS_SOLID, PS_NULL, p3RefGreen, p3RefBlack),
			createPolyPolygonRecord([]PointS{{X: 10, Y: 10}, {X: 40, Y: 40}}))
		dev := p3Raster(t, rows...)
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("canvas should stay white when every sub-polygon is degenerate")
		}
	})

	t.Run("NullPenFillsOnly", func(t *testing.T) {
		rows := [][]byte{
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_SOLID, 5, 5, p3RefBlue),
			p2CreatePenRec(PS_NULL, 5, 5, p3RefBlue),
			p3SquareRec(20, 20, 80, 80),
		}
		dev := p3Raster(t, rows...)
		if got := p3CountColor(dev, p3Blue); got != 0 {
			t.Errorf("PS_NULL pen should draw no blue pixels, got %d", got)
		}
		if got, want := p3CountColor(dev, p3Red), 60*60; got != want {
			t.Errorf("red fill pixels = %d, want %d", got, want)
		}
	})

	t.Run("NullBrushStrokesOnly", func(t *testing.T) {
		rows := [][]byte{
			p2CreateBrushRec(BS_NULL, p3RefRed, 0),
			p2CreatePenRec(PS_SOLID, 5, 5, p3RefBlue),
			p3SquareRec(20, 20, 80, 80),
		}
		dev := p3Raster(t, rows...)
		if got := p3CountColor(dev, p3Red); got != 0 {
			t.Errorf("BS_NULL brush should draw no red pixels, got %d", got)
		}
		p3WantPixel(t, dev, 20, 20, p3Blue, "blue stroke at vertex")
		p3WantPixel(t, dev, 50, 20, p3Blue, "blue stroke on top edge")
		p3WantPixel(t, dev, 50, 50, p3White, "hollow interior")
		if p3CountColor(dev, p3Blue) == 0 {
			t.Error("expected blue stroke pixels")
		}
	})

	t.Run("NullPenAndNullBrush", func(t *testing.T) {
		rows := [][]byte{
			p2CreateBrushRec(BS_NULL, p3RefRed, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlue),
			p3SquareRec(20, 20, 80, 80),
		}
		dev := p3Raster(t, rows...)
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("PS_NULL pen with BS_NULL brush must leave canvas untouched")
		}
	})

	t.Run("EllipseRoundRectChordPieUseEvenOdd", func(t *testing.T) {
		// 这些几何的 Raster 填充走 p3PolygonEvenOdd；设置 WINDING 只影响模式记录本身。
		rows := append(setup(BS_SOLID, PS_NULL, p3RefRed, p3RefBlack),
			p2SetPolyFillModeRec(WINDING),
			rec(META_ELLIPSE, 80, 80, 20, 20))
		dev := p3Raster(t, rows...)
		p3WantPixel(t, dev, 50, 50, p3Red, "ellipse filled regardless of mode")
	})
}

// ---------------------------------------------------------------------------
// P3PolygonSVG：SVG 矢量路径与样式属性
// ---------------------------------------------------------------------------

func p3SuitePolygonSVG(t *testing.T) {
	t.Run("DefaultAlternateAttributes", func(t *testing.T) {
		svg := p3SVG(t,
			p2CreateBrushRec(BS_SOLID, p3RefGreen, 0),
			p2CreatePenRec(PS_SOLID, 2, 2, p3RefBlue),
			p3SquareRec(20, 20, 80, 80),
		)
		p3WantContains(t, svg, `<path d="M20 20 L80 20 L80 80 L20 80 Z"`, "polygon path")
		p3WantContains(t, svg, `fill="#00c800"`, "green fill")
		p3WantContains(t, svg, `fill-rule="evenodd"`, "default even-odd")
		p3WantContains(t, svg, `stroke="#0000ff"`, "blue stroke")
		p3WantContains(t, svg, `stroke-width="2"`, "stroke width")
		p3WantContains(t, svg, `stroke-linecap="round"`, "default round cap")
		p3WantContains(t, svg, `stroke-linejoin="round"`, "default round join")
		p3WantContains(t, svg, `transform="matrix(1 0 0 -1 0 200)"`, "y-flip matrix")
		p3WantContains(t, svg, `<g transform="translate(0 200) scale(1 -1)">`, "outer flip group")
		p3WantNotContains(t, svg, "<defs>", "no defs without hatch")
		p3WantNotContains(t, svg, "stroke-dasharray", "solid pen has no dash array")
	})

	t.Run("WindingRule", func(t *testing.T) {
		svg := p3SVG(t,
			p2SetPolyFillModeRec(WINDING),
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			p3SquareRec(20, 20, 80, 80),
		)
		p3WantContains(t, svg, `fill-rule="nonzero"`, "winding nonzero")
		p3WantContains(t, svg, `fill="#ff0000"`, "red fill")
		p3WantNotContains(t, svg, `stroke=`, "null pen has no stroke attributes")
		p3WantNotContains(t, svg, "fill-rule=\"evenodd\"", "no evenodd")
	})

	t.Run("ExplicitAlternate", func(t *testing.T) {
		svg := p3SVG(t,
			p2SetPolyFillModeRec(ALTERNATE),
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			p3SquareRec(20, 20, 80, 80),
		)
		p3WantContains(t, svg, `fill-rule="evenodd"`, "explicit alternate")
		p3WantContains(t, svg, `fill="#ff0000"`, "red fill")
	})

	t.Run("NullBrushStrokeOnly", func(t *testing.T) {
		svg := p3SVG(t,
			p2CreateBrushRec(BS_NULL, p3RefRed, 0),
			p2CreatePenRec(PS_SOLID, 3, 3, p3RefBlue),
			p3SquareRec(20, 20, 80, 80),
		)
		p3WantContains(t, svg, `fill="none"`, "null brush emits fill none")
		p3WantNotContains(t, svg, "fill-rule", "no fill-rule when not filling")
		p3WantContains(t, svg, `stroke="#0000ff"`, "stroke colour")
		p3WantContains(t, svg, `stroke-width="3"`, "stroke width")
	})

	t.Run("NullPenAndNullBrushEmitsNoPath", func(t *testing.T) {
		svg := p3SVG(t,
			p2CreateBrushRec(BS_NULL, p3RefRed, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlue),
			p3SquareRec(20, 20, 80, 80),
		)
		p3WantNotContains(t, svg, "<path", "nothing painted")
		p3WantContains(t, svg, "</svg>", "valid svg wrapper")
	})

	t.Run("PolyPolygonMultipleSubpaths", func(t *testing.T) {
		svg := p3SVG(t,
			p2SetPolyFillModeRec(WINDING),
			p2CreateBrushRec(BS_SOLID, p3RefBlue, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			createPolyPolygonRecord(p3Square(20, 20, 80, 80), p3Square(35, 35, 65, 65)),
		)
		p3WantNotContains(t, svg, "<defs>", "no defs in solid polygon output")
		p3WantContains(t, svg, `d="M20 20 L80 20 L80 80 L20 80 Z M35 35 L65 35 L65 65 L35 65 Z"`, "two closed subpaths in one path")
		p3WantContains(t, svg, `fill="#0000ff"`, "blue fill")
		p3WantContains(t, svg, `fill-rule="nonzero"`, "winding rule")
		if got := strings.Count(svg, "<path"); got != 1 {
			t.Errorf("poly-polygon should emit a single <path>, got %d", got)
		}
	})

	t.Run("PolylineOpenPath", func(t *testing.T) {
		svg := p3SVG(t,
			p2CreatePenRec(uint16(PS_SOLID|PS_ENDCAP_FLAT|PS_JOIN_MITER), 4, 4, p3RefRed),
			p3PolylineRec(PointS{X: 10, Y: 10}, PointS{X: 40, Y: 10}, PointS{X: 40, Y: 40}),
		)
		p3WantContains(t, svg, `d="M10 10 L40 10 L40 40"`, "open polyline")
		p3WantContains(t, svg, `fill="none"`, "polyline only strokes")
		p3WantContains(t, svg, `stroke="#ff0000"`, "red stroke")
		p3WantNotContains(t, svg, " Z", "open polyline not closed")
		p3WantNotContains(t, svg, "fill-rule", "no fill rule for stroke-only path")
	})

	t.Run("LineToUsesCurrentPosition", func(t *testing.T) {
		svg := p3SVG(t,
			p2CreatePenRec(PS_SOLID, 1, 1, p3RefRed),
			rec(META_MOVETO, 10, 10),
			rec(META_LINETO, 20, 30),
		)
		p3WantContains(t, svg, `d="M10 10 L30 20"`, "MoveTo/LineTo path")
	})

	t.Run("RectangleAttrs", func(t *testing.T) {
		svg := p3SVG(t,
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(uint16(PS_SOLID|PS_ENDCAP_SQUARE|PS_JOIN_BEVEL), 3, 3, p3RefBlue),
			rec(META_RECTANGLE, 30, 40, 10, 10),
		)
		p3WantContains(t, svg, `d="M10 10 h30 v20 h-30 Z"`, "rectangle path")
		p3WantContains(t, svg, `fill="#ff0000"`, "red fill")
		p3WantContains(t, svg, `fill-rule="evenodd"`, "rect uses evenodd default (ALTERNATE)")
		p3WantContains(t, svg, `stroke="#0000ff"`, "blue stroke")
		p3WantContains(t, svg, `stroke-linecap="square"`, "square cap")
		p3WantContains(t, svg, `stroke-linejoin="bevel"`, "bevel join")
	})
}

// ---------------------------------------------------------------------------
// P3PenWidth：发丝线、几何宽线、缩放
// ---------------------------------------------------------------------------

func p3HorizontalLine(width int16, style uint16, c ColorRef, y, x1, x2 int16) [][]byte {
	return [][]byte{
		p2CreatePenRec(style, width, width, c),
		rec(META_MOVETO, y, x1),
		rec(META_LINETO, y, x2),
	}
}

func p3VerticalLine(width int16, style uint16, c ColorRef, x, y1, y2 int16) [][]byte {
	return [][]byte{
		p2CreatePenRec(style, width, width, c),
		rec(META_MOVETO, y1, x),
		rec(META_LINETO, y2, x),
	}
}

func p3SuitePenWidth(t *testing.T) {
	t.Run("RasterWidths", func(t *testing.T) {
		// 水平发丝线：宽 0 仍画 1 像素线。
		dev := p3Raster(t, p3HorizontalLine(0, PS_SOLID, p3RefRed, 50, 20, 80)...)
		p3WantPixel(t, dev, 20, 49, p3Red, "hairline start")
		p3WantPixel(t, dev, 79, 49, p3Red, "hairline interior")
		p3WantPixel(t, dev, 50, 48, p3White, "row above hairline")
		p3WantPixel(t, dev, 50, 50, p3White, "row below hairline")
		p3WantPixel(t, dev, 81, 49, p3White, "past hairline end")
	})

	t.Run("RasterFlatGeometricWidth", func(t *testing.T) {
		style := uint16(PS_SOLID | PS_ENDCAP_FLAT | PS_JOIN_MITER)
		rows := [][]byte{
			p2CreatePenRec(style, 10, 10, p3RefRed),
			rec(META_MOVETO, 50, 20),
			rec(META_LINETO, 50, 80),
		}
		dev := p3Raster(t, rows...)
		for y := 45; y <= 54; y++ {
			p3WantPixel(t, dev, 20, y, p3Red, "flat line first column")
			p3WantPixel(t, dev, 79, y, p3Red, "flat line last column")
		}
		p3WantPixel(t, dev, 50, 44, p3White, "above flat line")
		p3WantPixel(t, dev, 50, 55, p3White, "below flat line")
		p3WantPixel(t, dev, 19, 50, p3White, "left of flat end")
		p3WantPixel(t, dev, 80, 50, p3White, "right of flat end")
		// 10x60 矩形 = 600 像素。
		if got := p3CountColor(dev, p3Red); got != 600 {
			t.Errorf("flat 10px horizontal line pixel count = %d, want 600", got)
		}
	})

	t.Run("RasterVerticalFlatWidth", func(t *testing.T) {
		style := uint16(PS_SOLID | PS_ENDCAP_FLAT | PS_JOIN_MITER)
		rows := [][]byte{
			p2CreatePenRec(style, 10, 10, p3RefBlue),
			rec(META_MOVETO, 20, 50),
			rec(META_LINETO, 80, 50),
		}
		dev := p3Raster(t, rows...)
		for x := 45; x <= 54; x++ {
			p3WantPixel(t, dev, x, 20, p3Blue, "flat vertical line first row")
			p3WantPixel(t, dev, x, 79, p3Blue, "flat vertical line last row")
		}
		p3WantPixel(t, dev, 44, 50, p3White, "left of vertical line")
		p3WantPixel(t, dev, 55, 50, p3White, "right of vertical line")
		p3WantPixel(t, dev, 50, 19, p3White, "above vertical flat end")
		p3WantPixel(t, dev, 50, 80, p3White, "below vertical flat end")
		if got := p3CountColor(dev, p3Blue); got != 600 {
			t.Errorf("flat vertical line pixel count = %d, want 600", got)
		}
	})

	t.Run("RasterNegativeWidthIsHairline", func(t *testing.T) {
		dev := p3Raster(t, p3HorizontalLine(-2, PS_SOLID, p3RefRed, 50, 20, 80)...)
		p3WantPixel(t, dev, 50, 49, p3Red, "negative width hairline")
		p3WantPixel(t, dev, 50, 48, p3White, "hairline is one pixel tall above")
		p3WantPixel(t, dev, 50, 50, p3White, "hairline is one pixel tall below")
	})

	t.Run("RasterNullPenDrawsNothing", func(t *testing.T) {
		style := uint16(PS_NULL | PS_ENDCAP_SQUARE | PS_JOIN_MITER)
		rows := [][]byte{
			p2CreatePenRec(style, 10, 10, p3RefRed),
			p2CreateBrushRec(BS_SOLID, p3RefBlue, 0),
			rec(META_MOVETO, 50, 20),
			rec(META_LINETO, 50, 80),
			p3SquareRec(20, 20, 80, 80),
		}
		dev := p3Raster(t, rows...)
		if got := p3CountColor(dev, p3Red); got != 0 {
			t.Errorf("PS_NULL pen painted %d red pixels, want 0", got)
		}
		// 方块填充仍发生。
		p3WantPixel(t, dev, 50, 50, p3Blue, "fill still works with PS_NULL pen")
	})

	t.Run("SVGWidths", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			width int16
			want  string
		}{
			{"one", 1, `stroke-width="1"`},
			{"four", 4, `stroke-width="4"`},
			{"zero", 0, `stroke-width="1"`},
			{"negative", -2, `stroke-width="1"`},
		} {
			svg := p3SVG(t, p3HorizontalLine(tc.width, PS_SOLID, p3RefRed, 50, 20, 80)...)
			p3WantContains(t, svg, tc.want, tc.name)
			p3WantContains(t, svg, `d="M20 50 L80 50"`, tc.name+" path")
		}
	})

	t.Run("SVGNullPenEmitsNoPath", func(t *testing.T) {
		// 最高位在 WMF 画笔中未定义（0x8000 超出 PS_TYPE_MASK），这里用非几何宽笔验证 PS_NULL 不输出路径。
		svg := p3SVG(t, p3HorizontalLine(10, PS_NULL, p3RefRed, 50, 20, 80)...)
		p3WantNotContains(t, svg, "<path", "PS_NULL pen")
	})

	t.Run("StrictPreservesRawPenWidth", func(t *testing.T) {
		for _, wx := range []int16{0, -2} {
			doc := p2MustParse(t, p1Spec(
				p2SetWindowExtRec(200, 200),
				p2CreatePenRec(PS_SOLID, wx, wx, p3RefRed),
			), WithStrict(), WithDevice(NewRasterDevice(720, 720)))
			if got := doc.dc.pen.Width.X; got != wx {
				t.Errorf("strict parse pen Width.X = %d, want raw %d", got, wx)
			}
			if got := doc.Diagnostics(); len(got) != 0 {
				t.Errorf("strict parse Width.X=%d reported diagnostics: %+v", wx, got)
			}
		}
	})

	t.Run("RasterFitScale", func(t *testing.T) {
		// 窗口 200x200、设备上限 100x100 → fitScale = 0.5，画布 100x100。
		dev := p3RasterLimited(t, 100, 100,
			p2CreatePenRec(uint16(PS_SOLID|PS_ENDCAP_FLAT|PS_JOIN_MITER), 8, 8, p3RefRed),
			rec(META_MOVETO, 50, 20),
			rec(META_LINETO, 50, 80),
		)
		if b := dev.img.Bounds(); b.Dx() != 100 || b.Dy() != 100 {
			t.Fatalf("scaled canvas = %dx%d, want 100x100", b.Dx(), b.Dy())
		}
		// 中心 y=25（50*0.5），宽 4（8*0.5）→ 行 23..26，列 10..39。
		for y := 23; y <= 26; y++ {
			p3WantPixel(t, dev, 10, y, p3Red, "scaled line first column")
			p3WantPixel(t, dev, 39, y, p3Red, "scaled line last column")
		}
		p3WantPixel(t, dev, 25, 22, p3White, "above scaled line")
		p3WantPixel(t, dev, 25, 27, p3White, "below scaled line")
		if got := p3CountColor(dev, p3Red); got != 4*30 {
			t.Errorf("scaled line pixel count = %d, want %d", got, 4*30)
		}
	})

	t.Run("RasterFitScaleHairlineStaysOnePixel", func(t *testing.T) {
		dev := p3RasterLimited(t, 100, 100,
			p2CreatePenRec(PS_SOLID, 0, 0, p3RefRed),
			rec(META_MOVETO, 50, 20),
			rec(META_LINETO, 50, 80),
		)
		// 发丝线不乘 scale：y=50*0.5=25，宽 1 → 行 24。
		p3WantPixel(t, dev, 10, 24, p3Red, "scaled hairline first column")
		p3WantPixel(t, dev, 39, 24, p3Red, "scaled hairline last column")
		p3WantPixel(t, dev, 25, 23, p3White, "above scaled hairline")
		p3WantPixel(t, dev, 25, 25, p3White, "below scaled hairline")
		if got := p3CountColor(dev, p3Red); got != 30 {
			t.Errorf("scaled hairline pixel count = %d, want 30", got)
		}
	})

	t.Run("SVGFitScaleWidth", func(t *testing.T) {
		svg := p3SVGWith(t, 100, 100,
			p2CreatePenRec(uint16(PS_SOLID|PS_ENDCAP_FLAT|PS_JOIN_MITER), 8, 8, p3RefRed),
			rec(META_MOVETO, 50, 20),
			rec(META_LINETO, 50, 80),
		)
		// SVG 设备不支持 fit scale：w.scale 保持 1，线宽仍是 8。
		p3WantContains(t, svg, `stroke-width="8"`, "svg ignores raster fit scale")
	})
}

// ---------------------------------------------------------------------------
// P3PenStyles：虚线模式与画笔样式
// ---------------------------------------------------------------------------

func p3SuitePenStyles(t *testing.T) {
	svgDash := func(style uint16, width int16) string {
		return p3SVG(t, p3HorizontalLine(width, style, p3RefRed, 10, 0, 60)...)
	}

	t.Run("SVGDashArrays", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			style  uint16
			width  int16
			want   string
			noDash bool
		}{
			{"dash-1", uint16(PS_DASH), 1, `stroke-dasharray="3,2"`, false},
			{"dash-2", uint16(PS_DASH), 2, `stroke-dasharray="6,4"`, false},
			{"dot-1", uint16(PS_DOT), 1, `stroke-dasharray="1,2"`, false},
			{"dot-2", uint16(PS_DOT), 2, `stroke-dasharray="2,4"`, false},
			{"alternate-1", uint16(PS_ALTERNATE), 1, `stroke-dasharray="1,2"`, false},
			{"dashdot-1", uint16(PS_DASHDOT), 1, `stroke-dasharray="3,2,1,2"`, false},
			{"dashdot-2", uint16(PS_DASHDOT), 2, `stroke-dasharray="6,4,2,4"`, false},
			{"dashdotdot-1", uint16(PS_DASHDOTDOT), 1, `stroke-dasharray="3,2,1,2,1,2"`, false},
			{"dashdotdot-2", uint16(PS_DASHDOTDOT), 2, `stroke-dasharray="6,4,2,4,2,4"`, false},
			{"solid", uint16(PS_SOLID), 1, "", true},
			{"insideframe", uint16(PS_INSIDEFRAME), 1, "", true},
			{"userstyle", uint16(PS_USERSTYLE), 1, "", true},
		} {
			svg := svgDash(tc.style, tc.width)
			p3WantContains(t, svg, `d="M0 10 L60 10"`, tc.name+" dash does not split path")
			if tc.noDash {
				p3WantNotContains(t, svg, "stroke-dasharray", tc.name)
			} else {
				p3WantContains(t, svg, tc.want, tc.name)
			}
		}
	})

	t.Run("SVGDashWithCapAndJoinFlags", func(t *testing.T) {
		style := uint16(PS_DASH | PS_ENDCAP_FLAT | PS_JOIN_MITER)
		svg := svgDash(style, 1)
		p3WantContains(t, svg, `stroke-dasharray="3,2"`, "dashed geometric pen")
		p3WantContains(t, svg, `stroke-linecap="butt"`, "flat cap maps to butt")
		p3WantContains(t, svg, `stroke-linejoin="miter"`, "miter join")
	})

	t.Run("SVGStateDoesNotLeakBetweenPens", func(t *testing.T) {
		svg := p3SVG(t,
			p2CreatePenRec(uint16(PS_DASH|PS_ENDCAP_FLAT|PS_JOIN_MITER), 2, 2, p3RefRed),
			p2CreatePenRec(PS_SOLID, 1, 1, p3RefBlue),
			p2CreateBrushRec(BS_SOLID, p3RefGreen, 0),
			p2SelectObjectRec(0),
			rec(META_MOVETO, 10, 10),
			rec(META_LINETO, 10, 60),
			p2CreatePenRec(uint16(PS_SOLID|PS_ENDCAP_SQUARE|PS_JOIN_BEVEL), 3, 3, p3RefBlue),
			p3SquareRec(20, 20, 80, 80),
		)
		// 第一条路径 Red dashed wide（FLAT→butt、MITER→miter）；第二条路径 Blue solid with square cap/bevel。
		p3WantContains(t, svg, `<path d="M10 10 L60 10" fill="none" stroke="#ff0000" stroke-width="2" stroke-linecap="butt" stroke-linejoin="miter" stroke-dasharray="6,4"`, "first dashed path keeps own properties")
		p3WantContains(t, svg, `stroke="#0000ff" stroke-width="3" stroke-linecap="square" stroke-linejoin="bevel" transform=`, "second path has its own cap/join and no dash")
		if got := strings.Count(svg, "stroke-dasharray"); got != 1 {
			t.Errorf("stroke-dasharray occurrences = %d, want only 1", got)
		}
	})

	t.Run("SVGOnlyDashOnDashedPath", func(t *testing.T) {
		svg := p3SVG(t,
			p2CreatePenRec(PS_DASH, 1, 1, p3RefRed),
			rec(META_MOVETO, 10, 0),
			rec(META_LINETO, 10, 60),
			p2CreatePenRec(PS_SOLID, 1, 1, p3RefBlack),
			rec(META_MOVETO, 30, 10),
			rec(META_LINETO, 30, 60),
		)
		if got := strings.Count(svg, "stroke-dasharray"); got != 1 {
			t.Errorf("stroke-dasharray occurrences = %d, want 1", got)
		}
		p3WantContains(t, svg, `stroke-dasharray="3,2"`, "dashed path")
		p3WantContains(t, svg, `d="M10 30 L60 30" fill="none" stroke="#000000" stroke-width="1"`, "solid path has no dash attribute")
	})

	t.Run("RasterDashOnOffPattern", func(t *testing.T) {
		rows := [][]byte{
			p2CreatePenRec(uint16(PS_DASH|PS_ENDCAP_FLAT|PS_JOIN_MITER), 1, 1, p3RefRed),
			rec(META_MOVETO, 10, 0),
			rec(META_LINETO, 10, 60),
		}
		dev := p3Raster(t, rows...)
		// 线中心 y=10，宽 1 → 行 9；dash: on 3 / off 2。
		for x := 0; x < 60; x++ {
			want := p3Red
			if x%5 >= 3 {
				want = p3White
			}
			p3WantPixel(t, dev, x, 9, want, fmt.Sprintf("dash column %d", x))
		}
		p3WantPixel(t, dev, 10, 8, p3White, "row above dashed line")
		p3WantPixel(t, dev, 10, 10, p3White, "row below dashed line")
		if got, want := p3CountColor(dev, p3Red), 36; got != want {
			t.Errorf("dashed line pixel count = %d, want %d", got, want)
		}
	})

	t.Run("RasterWideDash", func(t *testing.T) {
		// 宽 2 → dash {6,4}，线中心 y=20 → 行 19、20。
		rows := [][]byte{
			p2CreatePenRec(uint16(PS_DASH|PS_ENDCAP_FLAT|PS_JOIN_MITER), 2, 2, p3RefRed),
			rec(META_MOVETO, 20, 0),
			rec(META_LINETO, 20, 80),
		}
		dev := p3Raster(t, rows...)
		for x := 0; x < 80; x++ {
			want := p3Red
			if x%10 >= 6 {
				want = p3White
			}
			p3WantPixel(t, dev, x, 19, want, fmt.Sprintf("wide dash upper row column %d", x))
			p3WantPixel(t, dev, x, 20, want, fmt.Sprintf("wide dash lower row column %d", x))
		}
		if got, want := p3CountColor(dev, p3Red), 48*2; got != want {
			t.Errorf("wide dashed line pixel count = %d, want %d", got, want)
		}
	})

	t.Run("RasterDotAndDashDot", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			style  uint16
			period int
			onMods []int
		}{
			{"dot", uint16(PS_DOT), 3, []int{0}},
			{"alternate", uint16(PS_ALTERNATE), 3, []int{0}},
			// dash {3,2} 周期为 5，再加上点线 {1,2} 的 3 像素空档：周期 8，on 列为 0、1、2 和 5。
			{"dashdot", uint16(PS_DASHDOT), 8, []int{0, 1, 2, 5}},
		} {
			rows := [][]byte{
				p2CreatePenRec(uint16(tc.style|PS_ENDCAP_FLAT|PS_JOIN_MITER), 1, 1, p3RefRed),
				rec(META_MOVETO, 10, 0),
				rec(META_LINETO, 10, 60),
			}
			dev := p3Raster(t, rows...)
			on := 0
			want := 0
			for x := 0; x < 60; x++ {
				wantCol := p3White
				for _, m := range tc.onMods {
					if x%tc.period == m {
						wantCol = p3Red
						want++
					}
				}
				p3WantPixel(t, dev, x, 9, wantCol, fmt.Sprintf("%s column %d", tc.name, x))
				if p3At(dev, x, 9) == p3Red {
					on++
				}
			}
			if on != want {
				t.Errorf("%s painted %d pixels, want %d", tc.name, on, want)
			}
		}
	})

	t.Run("RasterNullPenWithDashNoPixels", func(t *testing.T) {
		rows := [][]byte{
			p2CreatePenRec(uint16(PS_NULL|PS_DASH), 4, 4, p3RefRed),
			rec(META_MOVETO, 0, 10),
			rec(META_LINETO, 60, 10),
		}
		dev := p3Raster(t, rows...)
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("PS_NULL dashed pen should paint nothing")
		}
	})

	t.Run("RasterDashAcrossPolylineCorner", func(t *testing.T) {
		// 两段各长 20，dash on 3 / off 2，折点 (20,10) 处处于 off 段末尾，不产生跨段错误。
		rows := [][]byte{
			p2CreatePenRec(uint16(PS_DASH|PS_ENDCAP_FLAT|PS_JOIN_MITER), 1, 1, p3RefRed),
			p3PolylineRec(PointS{X: 5, Y: 10}, PointS{X: 25, Y: 10}, PointS{X: 25, Y: 30}),
		}
		dev := p3Raster(t, rows...)
		p3WantPixel(t, dev, 5, 9, p3Red, "first on segment starts at 5")
		p3WantPixel(t, dev, 7, 9, p3Red, "first on segment column 7")
		p3WantPixel(t, dev, 8, 9, p3White, "dash gap column 8")
		p3WantPixel(t, dev, 9, 9, p3White, "dash gap column 9")
		// 水平段长 20：on [5,8],[10,13],[15,18],[20,23]；竖直段自 (25,10) 起重新计数。
		p3WantPixel(t, dev, 20, 9, p3Red, "horizontal segment tail on")
		p3WantPixel(t, dev, 24, 9, p3White, "dash gap before corner")
		p3WantPixel(t, dev, 24, 10, p3Red, "vertical segment restarts on at its first pixel")
		p3WantPixel(t, dev, 24, 12, p3Red, "vertical on run length 3")
		p3WantPixel(t, dev, 24, 13, p3White, "vertical off run after corner")
	})
}

// ---------------------------------------------------------------------------
// P3PenCapsJoins：端帽、连接与闭合路径
// ---------------------------------------------------------------------------

func p3SuitePenCapsJoins(t *testing.T) {
	lShape := []PointS{{X: 20, Y: 50}, {X: 50, Y: 50}, {X: 50, Y: 80}}

	t.Run("SVGDefaultPenIsRoundRound", func(t *testing.T) {
		svg := p3SVG(t, rec(META_MOVETO, 10, 10), rec(META_LINETO, 10, 60))
		p3WantContains(t, svg, `stroke-linecap="round"`, "default cap")
		p3WantContains(t, svg, `stroke-linejoin="round"`, "default join")
	})

	t.Run("SVGExplicitCapJoin", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			cap  int
			join int
		}{
			{"square-bevel", PS_ENDCAP_SQUARE, PS_JOIN_BEVEL},
			{"flat-miter", PS_ENDCAP_FLAT, PS_JOIN_MITER},
			{"round-round", PS_ENDCAP_ROUND, PS_JOIN_ROUND},
		} {
			style := uint16(PS_SOLID | tc.cap | tc.join)
			svg := p3SVG(t, p2CreatePenRec(style, 4, 4, p3RefRed), rec(META_MOVETO, 10, 10), rec(META_LINETO, 30, 10))
			wantCap := map[string]string{"square-bevel": "square", "flat-miter": "butt", "round-round": "round"}[tc.name]
			wantJoin := map[string]string{"square-bevel": "bevel", "flat-miter": "miter", "round-round": "round"}[tc.name]
			p3WantContains(t, svg, `stroke-linecap="`+wantCap+`"`, tc.name+" cap")
			p3WantContains(t, svg, `stroke-linejoin="`+wantJoin+`"`, tc.name+" join")
		}
	})

	t.Run("RasterCapsFlat", func(t *testing.T) {
		style := uint16(PS_SOLID | PS_ENDCAP_FLAT | PS_JOIN_MITER)
		rows := [][]byte{
			p2CreatePenRec(style, 10, 10, p3RefRed),
			rec(META_MOVETO, 50, 20),
			rec(META_LINETO, 50, 80),
		}
		dev := p3Raster(t, rows...)
		for x := 20; x <= 79; x++ {
			for y := 45; y <= 54; y++ {
				p3WantPixel(t, dev, x, y, p3Red, "flat body")
			}
		}
		p3WantPixel(t, dev, 19, 50, p3White, "flat: no left cap extension")
		p3WantPixel(t, dev, 80, 50, p3White, "flat: no right cap extension")
		p3WantPixel(t, dev, 18, 50, p3White, "flat: round cap location stays white")
		if got := p3CountColor(dev, p3Red); got != 600 {
			t.Errorf("flat 10x60 line pixels = %d, want 600", got)
		}
	})

	t.Run("RasterCapsSquare", func(t *testing.T) {
		style := uint16(PS_SOLID | PS_ENDCAP_SQUARE | PS_JOIN_MITER)
		rows := [][]byte{
			p2CreatePenRec(style, 10, 10, p3RefRed),
			rec(META_MOVETO, 50, 20),
			rec(META_LINETO, 50, 80),
		}
		dev := p3Raster(t, rows...)
		for x := 15; x <= 84; x++ {
			for y := 45; y <= 54; y++ {
				p3WantPixel(t, dev, x, y, p3Red, "square cap body")
			}
		}
		p3WantPixel(t, dev, 14, 50, p3White, "square: left of cap")
		p3WantPixel(t, dev, 85, 50, p3White, "square: right of cap")
		p3WantPixel(t, dev, 15, 44, p3White, "square: above cap")
		p3WantPixel(t, dev, 15, 55, p3White, "square: below cap")
		if got := p3CountColor(dev, p3Red); got != 70*10 {
			t.Errorf("square-capped 10px line pixels = %d, want %d", got, 70*10)
		}
	})

	t.Run("RasterCapsRound", func(t *testing.T) {
		style := uint16(PS_SOLID | PS_ENDCAP_ROUND | PS_JOIN_MITER)
		rows := [][]byte{
			p2CreatePenRec(style, 10, 10, p3RefRed),
			rec(META_MOVETO, 50, 20),
			rec(META_LINETO, 50, 80),
		}
		dev := p3Raster(t, rows...)
		// 端帽是半径 5 的圆盘，圆心 (20,50)、(80,50)。
		p3WantPixel(t, dev, 18, 50, p3Red, "round cap left")
		p3WantPixel(t, dev, 16, 50, p3Red, "round cap reaches radius 4")
		p3WantPixel(t, dev, 16, 46, p3Red, "round cap pixel inside disc")
		p3WantPixel(t, dev, 16, 45, p3White, "above round cap disc")
		p3WantPixel(t, dev, 15, 50, p3Red, "round cap reaches x=15 (pixel centre distance 4.53 < 5)")
		p3WantPixel(t, dev, 14, 50, p3White, "round cap stops before x=14")
		p3WantPixel(t, dev, 81, 50, p3Red, "round cap right")
		p3WantPixel(t, dev, 82, 48, p3Red, "round cap right pixel inside disc")
		p3WantPixel(t, dev, 83, 46, p3Red, "round cap right reaches diagonal pixel (centre distance 4.95 < 5)")
		// 矩形主体 60x10 = 600 像素；半径 5 的圆帽由含四轴极值点的 24 边形近似，落在主体 x∈[20,80) 之外
		// 每端恰好 40 个像素，与真圆盘逐像素一致，合计 680。
		const expected = 600 + 2*40
		if got := p3CountColor(dev, p3Red); got != expected {
			t.Errorf("round-capped line pixels = %d, want %d", got, expected)
		}
	})

	t.Run("RasterBevelJoin", func(t *testing.T) {
		style := uint16(PS_SOLID | PS_ENDCAP_FLAT | PS_JOIN_BEVEL)
		rows := [][]byte{
			p2CreatePenRec(style, 10, 10, p3RefRed),
			p3PolylineRec(lShape...),
		}
		dev := p3Raster(t, rows...)
		// 拐角外顶点 (55,45) 在斜切连接下被切掉。
		p3WantPixel(t, dev, 54, 46, p3White, "bevel removes outer corner pixel")
		p3WantPixel(t, dev, 53, 47, p3White, "bevel removes next diagonal pixel")
		p3WantPixel(t, dev, 46, 46, p3Red, "inner corner region filled")
		p3WantPixel(t, dev, 30, 47, p3Red, "horizontal arm interior")
		p3WantPixel(t, dev, 47, 70, p3Red, "vertical arm interior")
	})

	t.Run("RasterMiterJoin", func(t *testing.T) {
		style := uint16(PS_SOLID | PS_ENDCAP_FLAT | PS_JOIN_MITER)
		rows := [][]byte{
			p2CreatePenRec(style, 10, 10, p3RefRed),
			p3PolylineRec(lShape...),
		}
		dev := p3Raster(t, rows...)
		p3WantPixel(t, dev, 54, 46, p3Red, "miter keeps outer corner pixel")
		p3WantPixel(t, dev, 54, 45, p3Red, "miter fills full outer corner square")
		p3WantPixel(t, dev, 53, 47, p3Red, "miter fills outer corner")
		p3WantPixel(t, dev, 30, 47, p3Red, "horizontal arm interior")
		p3WantPixel(t, dev, 47, 70, p3Red, "vertical arm interior")
	})

	t.Run("RasterRoundJoin", func(t *testing.T) {
		style := uint16(PS_SOLID | PS_ENDCAP_FLAT | PS_JOIN_ROUND)
		rows := [][]byte{
			p2CreatePenRec(style, 10, 10, p3RefRed),
			p3PolylineRec(lShape...),
		}
		dev := p3Raster(t, rows...)
		// 圆盘半径 5 圆心 (50,50)：(54,46) 距离 sqrt(32)>5 不填；(53,47) 距离 sqrt(18)<5 填充。
		p3WantPixel(t, dev, 54, 46, p3White, "round join leaves (54,46) empty")
		p3WantPixel(t, dev, 53, 47, p3Red, "round join fills (53,47) inside disc")
		p3WantPixel(t, dev, 30, 47, p3Red, "horizontal arm interior")
		p3WantPixel(t, dev, 47, 70, p3Red, "vertical arm interior")
	})

	t.Run("RasterOpenPolylineHasNoJoinAtEndpoints", func(t *testing.T) {
		// 两段折线只有中间顶点有连接；miter/bevel 在 open 路径末段不应延伸。
		style := uint16(PS_SOLID | PS_ENDCAP_FLAT | PS_JOIN_MITER)
		rows := [][]byte{
			p2CreatePenRec(style, 10, 10, p3RefRed),
			p3PolylineRec(PointS{X: 10, Y: 20}, PointS{X: 30, Y: 20}),
		}
		dev := p3Raster(t, rows...)
		p3WantPixel(t, dev, 9, 20, p3White, "flat endpoint no extension")
		p3WantPixel(t, dev, 30, 20, p3White, "flat endpoint right")
		p3WantPixel(t, dev, 20, 17, p3Red, "segment interior")
	})

	t.Run("RasterClosedPathHasJoinButNoCaps", func(t *testing.T) {
		// 闭合方块，宽 10，round join：顶点外侧被圆角填充，但不因 SQUARE 端帽向外延伸 5px。
		flatStyle := uint16(PS_SOLID | PS_ENDCAP_SQUARE | PS_JOIN_MITER)
		flat := p3Raster(t, p2CreatePenRec(flatStyle, 10, 10, p3RefRed), p3SquareRec(20, 20, 80, 80))
		round := p3Raster(t, p2CreatePenRec(uint16(PS_SOLID|PS_ENDCAP_SQUARE|PS_JOIN_ROUND), 10, 10, p3RefRed), p3SquareRec(20, 20, 80, 80))

		// 顶点 (20,20) 外侧的 (16,16)：miter 斜接覆盖到 (15,15)，round 圆盘半径 5 覆盖 (16,16)（距离 4.24）。
		p3WantPixel(t, flat, 16, 16, p3Red, "miter closed vertex covers (16,16)")
		p3WantPixel(t, round, 16, 16, p3Red, "round join disc covers (16,16)")
		// 边的中部外侧 (50,14)：属于 SQUARE 端帽延伸范围，但闭合路径没有端帽 → 白。
		p3WantPixel(t, flat, 50, 14, p3White, "closed path has no square-cap extension on flat edge")
		p3WantPixel(t, round, 50, 14, p3White, "closed path has no end cap extension")
		// 边内缩 5px 的环带仍属于描边。
		p3WantPixel(t, flat, 50, 20, p3Red, "stroke band inside edge")
	})

	t.Run("RasterSharpMiterFallsBackToDisc", func(t *testing.T) {
		// 极锐角折线：miter 长度超过 10*hw，必须回退为圆盘且不能崩溃或拉出长刺。
		style := uint16(PS_SOLID | PS_ENDCAP_FLAT | PS_JOIN_MITER)
		rows := [][]byte{
			p2CreatePenRec(style, 10, 10, p3RefRed),
			p3PolylineRec(PointS{X: 10, Y: 50}, PointS{X: 80, Y: 50}, PointS{X: 10, Y: 51}),
		}
		dev := p3Raster(t, rows...)
		// 圆盘在拐点 (80,50) 周围半径 5，最远 x 到 84。
		p3WantPixel(t, dev, 83, 50, p3Red, "fallback disc right edge")
		p3WantPixel(t, dev, 86, 50, p3White, "miter spike must not extend to x=86")
		p3WantPixel(t, dev, 50, 50, p3Red, "arms interior")
	})

	t.Run("StrokeRunPrimitivesDirect", func(t *testing.T) {
		run := []p3Point{{0, 0}, {10, 0}}
		// FLAT cap → 单矩形，4 个顶点。
		prims := p3StrokeRunPrimitives(run, 4, 0, 1, false)
		if len(prims) != 1 || len(prims[0]) != 4 {
			t.Fatalf("flat open primitives = %d (first %d verts), want one 4-vertex rect", len(prims), len(prims[0]))
		}
		// SQUARE cap → 仍单矩形但 x 从 -2 到 12。
		prims = p3StrokeRunPrimitives(run, 4, 2, 1, false)
		if len(prims) != 1 {
			t.Fatalf("square open primitives = %d, want 1", len(prims))
		}
		minX, maxX := math.Inf(1), math.Inf(-1)
		for _, v := range prims[0] {
			minX = math.Min(minX, v[0])
			maxX = math.Max(maxX, v[0])
		}
		if !p2AlmostEqual(minX, -2) || !p2AlmostEqual(maxX, 12) {
			t.Errorf("square cap x range = [%v,%v], want [-2,12]", minX, maxX)
		}
		// ROUND cap → 矩形 + 两个圆盘。
		prims = p3StrokeRunPrimitives(run, 4, 1, 1, false)
		if len(prims) != 3 {
			t.Fatalf("round open primitives = %d, want 3 (rect + 2 discs)", len(prims))
		}
		if len(prims[1]) != len(p3CirclePoints(0, 0, 2)) || len(prims[2]) != len(p3CirclePoints(10, 0, 2)) {
			t.Errorf("round cap discs = %d and %d vertices, want %d and %d", len(prims[1]), len(prims[2]), len(p3CirclePoints(0, 0, 2)), len(p3CirclePoints(10, 0, 2)))
		}
		// 闭合 → 无端帽，顶点有连接：单段退化，两段转角才有额外图元。
		if got := p3StrokeRunPrimitives([]p3Point{{0, 0}, {10, 0}}, 4, 1, 2, true); len(got) != 0 {
			t.Errorf("closed 2-point run primitives = %d, want 0 (single segment, no caps, no joins)", len(got))
		}
		lRun := []p3Point{{0, 0}, {10, 0}, {10, 10}}
		bevel := p3StrokeRunPrimitives(lRun, 4, 0, 2, false)
		// 两段矩形 + 一个斜切三角。
		if len(bevel) != 3 {
			t.Errorf("bevel open L primitives = %d, want 3", len(bevel))
		}
		// 闭合三角 → 三个连接。
		tri := []p3Point{{0, 0}, {20, 0}, {10, 20}}
		closedBevel := p3StrokeRunPrimitives(tri, 4, 0, 2, true)
		if len(closedBevel) != 3+3 {
			t.Errorf("closed triangle bevel primitives = %d, want 6 (3 rects + 3 joins)", len(closedBevel))
		}
		// 闭合环自动 wrap，不需要重复首点。
		dup := append(append([]p3Point{}, tri...), tri[0])
		if got := p3StrokeRunPrimitives(dup, 4, 0, 2, true); len(got) != 6 {
			t.Errorf("closed triangle with repeated first point primitives = %d, want 6", len(got))
		}
		// 不足两点或零长度无线段。
		if got := p3StrokeRunPrimitives([]p3Point{{1, 1}, {1, 1}}, 4, 0, 0, false); len(got) != 0 {
			t.Errorf("degenerate run primitives = %d, want 0", len(got))
		}
		// 所有图元均转换为正向（面积 > 0）的多边形。
		for i, poly := range bevel {
			pts := make([]p3Point, len(poly))
			for j, p := range poly {
				pts[j] = p3Point{p[0], p[1]}
			}
			if a := p3Area(pts); a <= 0 {
				t.Errorf("primitive[%d] area = %v, want > 0", i, a)
			}
		}
	})
}

// ---------------------------------------------------------------------------
// p3RecordDevice：记录 RenderDevice 调用序列的最小桩设备。
// 有意不实现 HatchFillDevice / StyledTextDevice / UsesFitScale，用于验证回退与报错路径。
// ---------------------------------------------------------------------------

type p3RecordDevice struct {
	calls []string
}

var _ RenderDevice = (*p3RecordDevice)(nil)

func (d *p3RecordDevice) log(format string, args ...interface{}) {
	d.calls = append(d.calls, fmt.Sprintf(format, args...))
}

func (d *p3RecordDevice) BeginPage(width, height, dpi float64) {
	d.log("BeginPage(%g %g %g)", width, height, dpi)
}

func (d *p3RecordDevice) EndPage() { d.log("EndPage()") }

func (d *p3RecordDevice) Concat(a, b, c, d2, e, f float64) {
	d.log("Concat(%g %g %g %g %g %g)", a, b, c, d2, e, f)
}

func (d *p3RecordDevice) SetFillRGB(r, g, b float64) { d.log("SetFillRGB(%g %g %g)", r, g, b) }

func (d *p3RecordDevice) SetStrokeRGB(r, g, b float64) {
	d.log("SetStrokeRGB(%g %g %g)", r, g, b)
}

func (d *p3RecordDevice) SetLineWidth(w float64) { d.log("SetLineWidth(%g)", w) }
func (d *p3RecordDevice) SetLineCap(style int)   { d.log("SetLineCap(%d)", style) }
func (d *p3RecordDevice) SetLineJoin(style int)  { d.log("SetLineJoin(%d)", style) }
func (d *p3RecordDevice) SetDash(dash []float64, phase float64) {
	d.log("SetDash(%v,%g)", dash, phase)
}

func (d *p3RecordDevice) MoveTo(x, y float64) { d.log("MoveTo(%g %g)", x, y) }
func (d *p3RecordDevice) LineTo(x, y float64) { d.log("LineTo(%g %g)", x, y) }
func (d *p3RecordDevice) CurveTo(x1, y1, x2, y2, x3, y3 float64) {
	d.log("CurveTo(%g %g %g %g %g %g)", x1, y1, x2, y2, x3, y3)
}
func (d *p3RecordDevice) ClosePath()              { d.log("ClosePath()") }
func (d *p3RecordDevice) Rect(x, y, w, h float64) { d.log("Rect(%g %g %g %g)", x, y, w, h) }
func (d *p3RecordDevice) Stroke()                 { d.log("Stroke()") }
func (d *p3RecordDevice) Fill(evenOdd bool)       { d.log("Fill(%t)", evenOdd) }
func (d *p3RecordDevice) FillStroke(evenOdd bool) { d.log("FillStroke(%t)", evenOdd) }
func (d *p3RecordDevice) EndPath()                { d.log("EndPath()") }
func (d *p3RecordDevice) DrawImage(img image.Image, a, b, c, e, f, g float64) {
	d.log("DrawImage(nil=%t,%g %g %g %g %g %g)", img == nil, a, b, c, e, f, g)
}
func (d *p3RecordDevice) DrawText(s string, size float64, fill color.RGBA, a, b, c, e, f, g float64) {
	d.log("DrawText(%s,%g,%v,%g %g %g %g %g %g)", s, size, fill, a, b, c, e, f, g)
}

// Bytes 不记录调用：用于断言 PlayOnDevice 不会触碰页面收尾输出。
func (d *p3RecordDevice) Bytes(format string) ([]byte, error) { return nil, nil }

func (d *p3RecordDevice) joined() string { return strings.Join(d.calls, "\n") }

func (d *p3RecordDevice) reset() { d.calls = nil }

func p3WantCallOrder(t *testing.T, calls []string, want ...string) {
	t.Helper()
	next := 0
	for _, call := range calls {
		if next < len(want) && call == want[next] {
			next++
		}
	}
	if next != len(want) {
		t.Errorf("call order: matched %d of %d wanted calls (%v)\nactual calls:\n%s", next, len(want), want, strings.Join(calls, "\n"))
	}
}

func p3SuiteHatch(t *testing.T) {
	t.Run("SVGCrossPatternOpaque", func(t *testing.T) {
		svg := p3SVG(t,
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			p3SquareRec(20, 20, 80, 80),
		)
		p3WantContains(t, svg, `<defs><pattern id="wmfHatch0" width="8" height="8" patternUnits="userSpaceOnUse"><rect width="8" height="8" fill="#000000"/><path d="M0 0.5 H8 M0.5 0 V8 " fill="none" stroke="#ff0000" stroke-width="1"/></pattern></defs>`, "cross hatch pattern")
		p3WantContains(t, svg, `fill="url(#wmfHatch0)" fill-rule="evenodd" transform="matrix(1 0 0 -1 0 200)"/>`, "hatch filled polygon without stroke")
		p3WantContains(t, svg, `<g transform="translate(0 200) scale(1 -1)">`, "outer flip group")
		p3WantNotContains(t, p3AfterDefs(svg), ` stroke="`, "hatch-filled polygon has no stroke attribute")
		if got := strings.Count(svg, "<path"); got != 2 {
			t.Errorf("expected one pattern path plus one polygon path, got %d: %s", got, svg)
		}
	})

	t.Run("SVGAllHatchStyles", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			hatch uint16
			want  string
		}{
			{"horizontal", HS_HORIZONTAL, `d="M0 0.5 H8 "`},
			{"vertical", HS_VERTICAL, `d="M0.5 0 V8 "`},
			{"fdiagonal", HS_FDIAGONAL, `d="M0 0 L8 8 "`},
			{"bdiagonal", HS_BDIAGONAL, `d="M0 1 L1 0 M1 8 L8 1 "`},
			{"cross", HS_CROSS, `d="M0 0.5 H8 M0.5 0 V8 "`},
			{"diagcross", HS_DIAGCROSS, `d="M0 0 L8 8 M0 1 L1 0 M1 8 L8 1 "`},
			{"unknown-6-falls-back-to-horizontal", 6, `d="M0 0.5 H8 "`},
			{"unknown-99-falls-back-to-horizontal", 99, `d="M0 0.5 H8 "`},
		} {
			t.Run(tc.name, func(t *testing.T) {
				svg := p3SVG(t,
					p2CreateBrushRec(BS_HATCHED, p3RefRed, tc.hatch),
					p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
					p3SquareRec(20, 20, 80, 80),
				)
				p3WantContains(t, svg, `<pattern id="wmfHatch0" width="8" height="8" patternUnits="userSpaceOnUse">`, "pattern tile")
				p3WantContains(t, svg, `<path `+tc.want+` fill="none" stroke="#ff0000" stroke-width="1"/></pattern>`, "tile geometry")
				p3WantContains(t, svg, `fill="url(#wmfHatch0)"`, "fill references tile")
			})
		}
	})

	t.Run("SVGBackgroundMode", func(t *testing.T) {
		transparent := p3SVG(t,
			p2SetBkModeRec(TRANSPARENT),
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			p3SquareRec(20, 20, 80, 80),
		)
		p3WantContains(t, transparent, `<pattern id="wmfHatch0" width="8" height="8" patternUnits="userSpaceOnUse"><path d="M0 0.5 H8 M0.5 0 V8 " fill="none" stroke="#ff0000" stroke-width="1"/></pattern>`, "transparent pattern omits backdrop rect")
		p3WantNotContains(t, transparent, "fill=\"#000000\"", "no opaque backdrop colour")

		opaqueBlue := p3SVG(t,
			p2SetBkModeRec(OPAQUE),
			p2SetBkColorRec(p3RefBlue),
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			p3SquareRec(20, 20, 80, 80),
		)
		p3WantContains(t, opaqueBlue, `<rect width="8" height="8" fill="#0000ff"/>`, "opaque backdrop uses SETBKCOLOR")
		p3WantContains(t, opaqueBlue, `stroke="#ff0000"`, "foreground stays brush colour")
	})

	t.Run("SVGPatternReuseAndDedup", func(t *testing.T) {
		svg := p3SVG(t,
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			p3SquareRec(20, 20, 80, 80),
			p3SquareRec(100, 100, 150, 150),
		)
		if got := strings.Count(svg, "<pattern"); got != 1 {
			t.Errorf("identical hatch brushes should share a single pattern, got %d: %s", got, svg)
		}
		if got := strings.Count(svg, `url(#wmfHatch0)`); got != 2 {
			t.Errorf("both polygons should reference wmfHatch0, got %d references: %s", got, svg)
		}
		p3WantNotContains(t, svg, "wmfHatch1", "no extra pattern id")

		second := p3SVG(t,
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			p3SquareRec(20, 20, 80, 80),
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_DIAGCROSS),
			p3SquareRec(100, 100, 150, 150),
		)
		p3WantContains(t, second, `id="wmfHatch0"`, "first pattern id")
		p3WantContains(t, second, `id="wmfHatch1"`, "second pattern id for different style")
		p3WantContains(t, second, `fill="url(#wmfHatch0)"`, "first polygon reference")
		p3WantContains(t, second, `fill="url(#wmfHatch1)"`, "second polygon reference")

		recolored := p3SVG(t,
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			p3SquareRec(20, 20, 80, 80),
			p2CreateBrushRec(BS_HATCHED, p3RefGreen, HS_CROSS),
			p3SquareRec(100, 100, 150, 150),
		)
		p3WantContains(t, recolored, `stroke="#ff0000"`, "first foreground")
		p3WantContains(t, recolored, `stroke="#00c800"`, "second foreground")
		if got := strings.Count(recolored, "<pattern"); got != 2 {
			t.Errorf("different foreground colours must create distinct patterns, got %d", got)
		}
	})

	t.Run("SVGSolidBrushAfterHatch", func(t *testing.T) {
		svg := p3SVG(t,
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			p3SquareRec(20, 20, 80, 80),
			p2CreateBrushRec(BS_SOLID, p3RefGreen, 0),
			p3SquareRec(100, 100, 150, 150),
		)
		p3WantContains(t, svg, `fill="url(#wmfHatch0)"`, "hatch polygon keeps pattern fill")
		p3WantContains(t, svg, `fill="#00c800" fill-rule="evenodd"`, "solid polygon resets hatch reference")
		p3WantNotContains(t, svg, "url(#wmfHatch1)", "no pattern for solid brush")
		p3WantContains(t, svg, "</defs>", "defs still emitted for earlier pattern")
	})

	t.Run("RasterOpaqueHatchPeriodicTile", func(t *testing.T) {
		for _, hatch := range []uint16{HS_HORIZONTAL, HS_VERTICAL, HS_FDIAGONAL, HS_BDIAGONAL, HS_CROSS, HS_DIAGCROSS} {
			t.Run(fmt.Sprintf("hatch-%d", hatch), func(t *testing.T) {
				dev := p3Raster(t,
					p2SetBkModeRec(OPAQUE),
					p2SetBkColorRec(p3RefBlue),
					p2CreateBrushRec(BS_HATCHED, p3RefRed, hatch),
					p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
					p3SquareRec(10, 10, 50, 50),
				)
				hits, misses := 0, 0
				for y := 10; y < 50; y++ {
					for x := 10; x < 50; x++ {
						want := p3Blue
						if p3HatchHit(hatch, x, y) {
							want = p3Red
							hits++
						} else {
							misses++
						}
						if got := p3At(dev, x, y); got != want {
							t.Fatalf("hatch %d pixel(%d,%d) = %+v, want %+v", hatch, x, y, got, want)
						}
					}
				}
				if hits == 0 || misses == 0 {
					t.Errorf("hatch %d produced hits=%d misses=%d, expected both", hatch, hits, misses)
				}
				if got := p3CountColor(dev, p3White); got != 200*200-1600 {
					t.Errorf("hatch %d: white pixels = %d, want %d (outside polygon untouched)", hatch, got, 200*200-1600)
				}
				if got := p3CountColor(dev, p3Red); got != hits {
					t.Errorf("hatch %d: red pixels = %d, want %d", hatch, got, hits)
				}
				if got := p3CountColor(dev, p3Blue); got != misses {
					t.Errorf("hatch %d: blue pixels = %d, want %d", hatch, got, misses)
				}
			})
		}
	})

	t.Run("RasterTransparentHatchPreservesBackground", func(t *testing.T) {
		dev := p3Raster(t,
			p2CreateBrushRec(BS_SOLID, p3RefGreen, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			rec(META_RECTANGLE, 60, 60, 10, 10),
			p2SetBkModeRec(TRANSPARENT),
			p2SetBkColorRec(p3RefBlue),
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS),
			p3SquareRec(20, 20, 50, 50),
		)
		hits := 0
		for y := 20; y < 50; y++ {
			for x := 20; x < 50; x++ {
				want := p3Green
				if p3HatchHit(HS_CROSS, x, y) {
					want = p3Red
					hits++
				}
				if got := p3At(dev, x, y); got != want {
					t.Fatalf("transparent hatch pixel(%d,%d) = %+v, want %+v", x, y, got, want)
				}
			}
		}
		if hits == 0 {
			t.Fatal("expected at least one hatch hit")
		}
		if got := p3CountColor(dev, p3Blue); got != 0 {
			t.Errorf("transparent hatch must not paint backdrop colour, found %d blue pixels", got)
		}
		// 外框仍在，绿色背景区域 50x50 减去被 hatch 覆盖的像素后保持绿色。
		if got := p3At(dev, 15, 15); got != p3Green {
			t.Errorf("solid green rectangle at (15,15) = %+v, want green", got)
		}
	})

	t.Run("RasterPatternAnchorAtDeviceOrigin", func(t *testing.T) {
		// 绘制起点 (13,11) 不改变 8x8 周期锚点：命中仍由设备像素坐标决定。
		dev := p3Raster(t,
			p2SetBkModeRec(OPAQUE),
			p2SetBkColorRec(p3RefBlue),
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_FDIAGONAL),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			p3SquareRec(13, 11, 45, 43),
		)
		for y := 11; y < 43; y++ {
			for x := 13; x < 45; x++ {
				want := p3Blue
				if p3HatchHit(HS_FDIAGONAL, x, y) {
					want = p3Red
				}
				if got := p3At(dev, x, y); got != want {
					t.Fatalf("diagonal hatch pixel(%d,%d) = %+v, want %+v", x, y, got, want)
				}
			}
		}
		p3WantPixel(t, dev, 12, 11, p3White, "outside left")
	})

	t.Run("RasterPatBltUsesHatch", func(t *testing.T) {
		dev := p3Raster(t,
			p2SetBkModeRec(OPAQUE),
			p2SetBkColorRec(p3RefBlue),
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_DIAGCROSS),
			recU32(META_PATBLT, ropPATCOPY, 20, 30, 10, 10),
		)
		for y := 10; y < 30; y++ {
			for x := 10; x < 40; x++ {
				want := p3Blue
				if p3HatchHit(HS_DIAGCROSS, x, y) {
					want = p3Red
				}
				if got := p3At(dev, x, y); got != want {
					t.Fatalf("PATBLT hatch pixel(%d,%d) = %+v, want %+v", x, y, got, want)
				}
			}
		}
		if got := p3CountColor(dev, p3White); got != 200*200-600 {
			t.Errorf("PATBLT hatch: white pixels = %d, want %d", got, 200*200-600)
		}
		svg := p3SVG(t,
			p2SetBkModeRec(OPAQUE),
			p2SetBkColorRec(p3RefBlue),
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_DIAGCROSS),
			recU32(META_PATBLT, ropPATCOPY, 20, 30, 10, 10),
		)
		p3WantContains(t, svg, `<rect width="8" height="8" fill="#0000ff"/>`, "PATBLT hatch backdrop")
		p3WantContains(t, svg, `d="M0 0 L8 8 M0 1 L1 0 M1 8 L8 1 "`, "diagcross tile geometry")
		p3WantContains(t, svg, `fill="url(#wmfHatch0)" fill-rule="nonzero"`, "PATBLT hatch fill")
		p3WantNotContains(t, p3AfterDefs(svg), ` stroke="`, "PATBLT emits no outline")
	})
}

func p3SuiteBrushDefaults(t *testing.T) {
	t.Run("SolidBrushColours", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			ref  ColorRef
			want color.RGBA
			hex  string
		}{
			{"red", p3RefRed, p3Red, "#ff0000"},
			{"green", p3RefGreen, p3Green, "#00c800"},
			{"blue", p3RefBlue, p3Blue, "#0000ff"},
			{"black", p3RefBlack, p3Black, "#000000"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				dev := p3Raster(t,
					p2CreateBrushRec(BS_SOLID, tc.ref, 0),
					p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
					p3SquareRec(20, 20, 80, 80),
				)
				p3WantPixel(t, dev, 50, 50, tc.want, "interior")
				p3WantPixel(t, dev, 5, 5, p3White, "outside")
				if got := p3CountColor(dev, tc.want); got != 3600 {
					t.Errorf("solid %s fill count = %d, want 3600", tc.name, got)
				}
				svg := p3SVG(t,
					p2CreateBrushRec(BS_SOLID, tc.ref, 0),
					p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
					p3SquareRec(20, 20, 80, 80),
				)
				p3WantContains(t, svg, `fill="`+tc.hex+`" fill-rule="evenodd"`, "solid fill colour")
				p3WantNotContains(t, svg, "<defs>", "solid brush has no patterns")
			})
		}
	})

	t.Run("NullBrushStrokesOnly", func(t *testing.T) {
		dev := p3Raster(t,
			p2CreateBrushRec(BS_NULL, p3RefRed, 0),
			p2CreatePenRec(PS_SOLID, 1, 1, p3RefBlue),
			p3SquareRec(20, 20, 80, 80),
		)
		p3WantPixel(t, dev, 50, 50, p3White, "null brush leaves interior untouched")
		p3WantPixel(t, dev, 10, 10, p3White, "outside untouched")
		if got := p3CountColor(dev, p3Red); got != 0 {
			t.Errorf("null brush painted red: %d pixels", got)
		}
		if got := p3CountColor(dev, p3Blue); got == 0 {
			t.Error("expected blue outline pixels for null-brush polygon")
		}
		svg := p3SVG(t,
			p2CreateBrushRec(BS_NULL, p3RefRed, 0),
			p2CreatePenRec(PS_SOLID, 1, 1, p3RefBlue),
			p3SquareRec(20, 20, 80, 80),
		)
		p3WantContains(t, svg, `fill="none" stroke="#0000ff"`, "null brush emits fill none with stroke")
		p3WantNotContains(t, svg, "fill-rule", "no fill rule without fill")
	})

	t.Run("NullPenAndNullBrushPaintNothing", func(t *testing.T) {
		dev := p3Raster(t,
			p2CreateBrushRec(BS_NULL, p3RefRed, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlue),
			p3SquareRec(20, 20, 80, 80),
		)
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("null pen and null brush must leave the canvas white")
		}
		svg := p3SVG(t,
			p2CreateBrushRec(BS_NULL, p3RefRed, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlue),
			p3SquareRec(20, 20, 80, 80),
		)
		p3WantNotContains(t, svg, "<path", "no path emitted")
		p3WantContains(t, svg, "</svg>", "svg wrapper still closed")
	})

	t.Run("UnsupportedBrushStylesFallBackToBlack", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			style uint16
		}{
			{"BS_PATTERN", BS_PATTERN},
			{"BS_INDEXED", BS_INDEXED},
			{"BS_DIBPATTERN", BS_DIBPATTERN},
			{"BS_DIBPATTERNPT", BS_DIBPATTERNPT},
			{"BS_PATTERN8X8", BS_PATTERN8X8},
			{"BS_DIBPATTERN8X8", BS_DIBPATTERN8X8},
			{"unknown-99", 99},
		} {
			t.Run(tc.name, func(t *testing.T) {
				dev := p3Raster(t,
					p2CreateBrushRec(tc.style, p3RefRed, 0),
					p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
					p3SquareRec(20, 20, 80, 80),
				)
				p3WantPixel(t, dev, 50, 50, p3Black, "fallback brush is solid black")
				p3WantPixel(t, dev, 5, 5, p3White, "outside")
				if got := p3CountColor(dev, p3Black); got != 3600 {
					t.Errorf("%s fallback fill count = %d, want 3600", tc.name, got)
				}
				if got := p3CountColor(dev, p3Red); got != 0 {
					t.Errorf("%s must ignore brush colour, found %d red pixels", tc.name, got)
				}
				svg := p3SVG(t,
					p2CreateBrushRec(tc.style, p3RefRed, 0),
					p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
					p3SquareRec(20, 20, 80, 80),
				)
				p3WantContains(t, svg, `fill="#000000" fill-rule="evenodd"`, "fallback fill is black")
				p3WantNotContains(t, svg, "#ff0000", "brush colour ignored")

				doc := p2Parse(t, p3Canvas(p2CreateBrushRec(tc.style, p3RefRed, 0)))
				if doc.dc.brush.BrushStyle != tc.style {
					t.Errorf("%s: parsed brush style = %d, want raw %d", tc.name, doc.dc.brush.BrushStyle, tc.style)
				}
				if doc.dc.brush.ColorRef != p3RefRed {
					t.Errorf("%s: parsed brush colour = %+v, want red", tc.name, doc.dc.brush.ColorRef)
				}
			})
		}
	})

	t.Run("PatBltDefaultBlackBrush", func(t *testing.T) {
		dev := p3Raster(t,
			p2CreateBrushRec(BS_PATTERN, p3RefRed, 0),
			recU32(META_PATBLT, ropPATCOPY, 20, 30, 10, 10),
		)
		p3WantPixel(t, dev, 10, 10, p3Black, "top-left corner")
		p3WantPixel(t, dev, 39, 29, p3Black, "bottom-right interior")
		p3WantPixel(t, dev, 9, 10, p3White, "left of rect")
		p3WantPixel(t, dev, 40, 29, p3White, "right of rect")
		if got := p3CountColor(dev, p3Black); got != 600 {
			t.Errorf("PATBLT fallback brush black count = %d, want 600", got)
		}
		svg := p3SVG(t,
			p2CreateBrushRec(BS_PATTERN, p3RefRed, 0),
			recU32(META_PATBLT, ropPATCOPY, 20, 30, 10, 10),
		)
		p3WantContains(t, svg, `d="M10 10 h30 v20 h-30 Z"`, "PATBLT rect path")
		p3WantContains(t, svg, `fill="#000000" fill-rule="nonzero"`, "PATBLT fallback fill black")
	})

	t.Run("PatBltNullBrushPaintsNothing", func(t *testing.T) {
		dev := p3Raster(t,
			p2CreateBrushRec(BS_NULL, p3RefRed, 0),
			recU32(META_PATBLT, ropPATCOPY, 20, 20, 10, 10),
		)
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("PATBLT with BS_NULL brush must not paint")
		}
		svg := p3SVG(t,
			p2CreateBrushRec(BS_NULL, p3RefRed, 0),
			recU32(META_PATBLT, ropPATCOPY, 20, 30, 10, 10),
		)
		p3WantNotContains(t, svg, "<path", "PATBLT with BS_NULL brush emits no path")
	})

	t.Run("DefaultBrushAndPenBeforeAnyObject", func(t *testing.T) {
		// 未创建任何对象时：默认画刷 BS_NULL、默认画笔为黑色 1 像素发丝线。
		svg := p3SVG(t, p3SquareRec(20, 20, 80, 80))
		p3WantContains(t, svg, `fill="none"`, "default brush is null")
		p3WantContains(t, svg, ` stroke="#000000" stroke-width="1"`, "default pen is black 1px")
		p3WantContains(t, svg, `stroke-linecap="round" stroke-linejoin="round"`, "default cosmetic pen is round/round")
	})
}

// ---------------------------------------------------------------------------
// P3Geometry：ELLIPSE / ROUNDRECT / ARC / CHORD / PIE 的栅格与 SVG 输出
// ---------------------------------------------------------------------------

func p3SuiteGeometry(t *testing.T) {
	t.Run("RasterEllipseFillAndOutline", func(t *testing.T) {
		records := [][]byte{
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_SOLID, 1, 1, p3RefBlue),
			rec(META_ELLIPSE, 80, 80, 20, 20),
		}
		dev := p3Raster(t, records...)
		if dev.width != 200 || dev.height != 200 {
			t.Fatalf("canvas = %dx%d, want 200x200", dev.width, dev.height)
		}
		for _, p := range [][2]int{{50, 50}, {50, 35}, {35, 50}, {65, 50}, {50, 65}} {
			p3WantPixel(t, dev, p[0], p[1], p3Red, "ellipse interior")
		}
		p3WantPixel(t, dev, 22, 22, p3White, "bounding box corner outside ellipse")
		p3WantPixel(t, dev, 5, 100, p3White, "outside ellipse")
		if reds := p3CountColor(dev, p3Red); reds < 2000 || reds > 2900 {
			t.Errorf("ellipse red pixels = %d, want about the flattened area (~2825)", reds)
		}
		if blues := p3CountColor(dev, p3Blue); blues < 100 || blues > 500 {
			t.Errorf("ellipse outline blue pixels = %d, want a thin 1px ring (~190-300)", blues)
		}
		if got := p3CountColor(dev, p3White) + p3CountColor(dev, p3Red) + p3CountColor(dev, p3Blue); got != 200*200 {
			t.Errorf("colour histogram sums to %d, want %d", got, 200*200)
		}
	})

	t.Run("DegenerateEllipseDrawsNothing", func(t *testing.T) {
		records := [][]byte{
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_SOLID, 1, 1, p3RefBlue),
			rec(META_ELLIPSE, 20, 50, 20, 20),
		}
		dev := p3Raster(t, records...)
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("zero-height ellipse must not paint")
		}
		svg := p3SVG(t, records...)
		p3WantNotContains(t, svg, "<path", "zero-height ellipse emits no path")
		p3WantContains(t, svg, "</svg>", "svg wrapper still closed")
	})

	t.Run("RasterRoundRectFill", func(t *testing.T) {
		records := [][]byte{
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			rec(META_ROUNDRECT, 20, 20, 80, 80, 20, 20),
		}
		dev := p3Raster(t, records...)
		// 角部半径 10：像素中心 (21.5,21.5) 距角圆心 (30,30) 约 12.02 > 10，应保持白色。
		p3WantPixel(t, dev, 21, 21, p3White, "rounded corner cut-out")
		p3WantPixel(t, dev, 19, 19, p3White, "outside top-left corner")
		p3WantPixel(t, dev, 25, 25, p3Red, "inside rounded corner")
		for _, p := range [][2]int{{50, 50}, {20, 50}, {50, 20}, {50, 21}, {21, 50}, {76, 76}} {
			p3WantPixel(t, dev, p[0], p[1], p3Red, "rounded rectangle body")
		}
		// 圆角半径 10，对角像素中心 (79.5,79.5) 到圆心 (70,70) 的距离约 13.44 > 10，位于圆角切除区。
		for _, p := range [][2]int{{79, 79}, {79, 20}, {20, 79}} {
			p3WantPixel(t, dev, p[0], p[1], p3White, "rounded corner cut-out")
		}
		p3WantPixel(t, dev, 80, 80, p3White, "past bottom-right corner")
	})

	t.Run("RasterRoundRectZeroRadiusIsRectangle", func(t *testing.T) {
		dev := p3Raster(t,
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			rec(META_ROUNDRECT, 0, 0, 80, 80, 20, 20),
		)
		p3WantPixel(t, dev, 21, 21, p3Red, "zero radius keeps square corner")
		p3WantPixel(t, dev, 79, 79, p3Red, "bottom-right interior")
		p3WantPixel(t, dev, 19, 19, p3White, "outside")
		p3WantPixel(t, dev, 80, 80, p3White, "past bottom-right corner")
		if got := p3CountColor(dev, p3Red); got != 3600 {
			t.Errorf("zero-radius rounded rectangle red pixels = %d, want 3600", got)
		}
	})

	t.Run("RasterRoundRectRadiusClampedToHalfSize", func(t *testing.T) {
		// 半径 100 被钳制到 30，得到直径 60 的圆。
		dev := p3Raster(t,
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			rec(META_ROUNDRECT, 200, 200, 80, 80, 20, 20),
		)
		p3WantPixel(t, dev, 21, 21, p3White, "clamped corner rounded away")
		p3WantPixel(t, dev, 30, 30, p3Red, "inside clamped circle")
		p3WantPixel(t, dev, 50, 50, p3Red, "centre")
		p3WantPixel(t, dev, 50, 21, p3Red, "top of circle")
		p3WantPixel(t, dev, 50, 20, p3Red, "top row inside")
		p3WantPixel(t, dev, 20, 50, p3Red, "left row inside")
		p3WantPixel(t, dev, 19, 50, p3White, "left of circle")
	})

	t.Run("RasterArcStrokeOnly", func(t *testing.T) {
		records := [][]byte{
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_SOLID, 1, 1, p3RefBlue),
			rec(META_ARC, 50, 100, 10, 50, 80, 80, 20, 20),
		}
		dev := p3Raster(t, records...)
		// 右上四分之一圆弧从 (50,20) 到 (80,50)；ARC 只描边，不填充也不画弦/半径。
		for _, p := range [][2]int{{60, 45}, {50, 50}, {55, 55}, {45, 55}, {30, 70}, {25, 25}, {79, 30}} {
			if got := p3At(dev, p[0], p[1]); got == p3Red || got == p3Blue {
				t.Errorf("arc interior/outside pixel(%d,%d) = %+v, want untouched white", p[0], p[1], got)
			}
		}
		if got := p3CountColor(dev, p3Red); got != 0 {
			t.Errorf("arc must ignore the brush; found %d red pixels", got)
		}
		if got := p3CountColor(dev, p3White) + p3CountColor(dev, p3Blue); got != 200*200 {
			t.Errorf("arc painted unexpected colours: white+blue=%d", got)
		}
		if blues := p3CountColor(dev, p3Blue); blues < 20 || blues > 200 {
			t.Errorf("arc outline blue pixels = %d, want a quarter-circle hairline (~50-100)", blues)
		}
		// 弧线经过的中点（45 度方向）应有描边像素。
		mid := p3At(dev, int(50+30*math.Cos(-math.Pi/4)), int(50+30*math.Sin(-math.Pi/4)))
		if mid != p3Blue {
			t.Errorf("pixel on the 45-degree arc point = %+v, want blue stroke", mid)
		}
		svg := p3SVG(t, records...)
		p3WantContains(t, svg, `d="M50 20 L`, "arc starts at start point")
		p3WantContains(t, svg, `fill="none"`, "arc is stroke only")
		p3WantContains(t, svg, ` stroke="#0000ff" stroke-width="1"`, "arc uses current pen")
		p3WantContains(t, svg, `stroke-linejoin="round"`, "arc keeps pen join")
		p3WantNotContains(t, svg, `fill-rule`, "stroke-only arc has no fill rule")
		p3WantNotContains(t, svg, `" Z`, "open arc is not closed")
		p3WantNotContains(t, svg, `C`, "arc flattened to line segments")
	})

	t.Run("RasterArcWithNullPenAndDegenerateRect", func(t *testing.T) {
		nullPen := [][]byte{
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlue),
			rec(META_ARC, 50, 100, 10, 50, 80, 80, 20, 20),
		}
		dev := p3Raster(t, nullPen...)
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("arc with PS_NULL pen and red brush must not paint")
		}
		svg := p3SVG(t, nullPen...)
		p3WantNotContains(t, svg, "<path", "arc with PS_NULL pen emits no path")

		degenerate := [][]byte{
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_SOLID, 1, 1, p3RefBlue),
			rec(META_ARC, 50, 100, 10, 50, 20, 80, 20, 20),
		}
		dev = p3Raster(t, degenerate...)
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("arc with zero-width bounding box must not paint")
		}
		svg = p3SVG(t, degenerate...)
		p3WantNotContains(t, svg, "<path", "degenerate arc emits no path")
	})

	t.Run("RasterChordFill", func(t *testing.T) {
		records := [][]byte{
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			rec(META_CHORD, 50, 100, 10, 50, 80, 80, 20, 20),
		}
		dev := p3Raster(t, records...)
		// 弓形位于弧 (50,20)-(80,50) 与弦 y=x-30 之间、圆心一侧之外。
		for _, p := range [][2]int{{70, 30}, {60, 29}, {70, 35}, {65, 30}} {
			p3WantPixel(t, dev, p[0], p[1], p3Red, "chord segment interior")
		}
		for _, p := range [][2]int{{50, 50}, {70, 50}, {55, 35}, {70, 25}, {30, 30}} {
			if got := p3At(dev, p[0], p[1]); got == p3Red {
				t.Errorf("chord outside pixel(%d,%d) was filled red", p[0], p[1])
			}
		}
		svg := p3SVG(t, records...)
		p3WantContains(t, svg, `fill="#ff0000" fill-rule="evenodd"`, "chord filled with even-odd default")
		p3WantContains(t, svg, `L80 50 Z`, "chord closes back to the start point")
		p3WantContains(t, svg, `d="M50 20 L`, "chord starts at the arc start")
		p3WantNotContains(t, svg, ` stroke="`, "PS_NULL pen emits no stroke")
	})

	t.Run("RasterPieFill", func(t *testing.T) {
		records := [][]byte{
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			rec(META_PIE, 50, 100, 10, 50, 80, 80, 20, 20),
		}
		dev := p3Raster(t, records...)
		for _, p := range [][2]int{{70, 40}, {55, 45}, {75, 35}, {55, 25}, {78, 48}} {
			p3WantPixel(t, dev, p[0], p[1], p3Red, "pie wedge interior")
		}
		for _, p := range [][2]int{{65, 60}, {35, 65}, {70, 60}, {80, 80}, {45, 70}, {49, 50}, {51, 60}, {30, 30}} {
			if got := p3At(dev, p[0], p[1]); got == p3Red {
				t.Errorf("pie outside pixel(%d,%d) was filled red", p[0], p[1])
			}
		}
		svg := p3SVG(t, records...)
		p3WantContains(t, svg, `L50 50 Z`, "pie closes through the ellipse centre")
		p3WantContains(t, svg, `fill="#ff0000" fill-rule="evenodd"`, "pie fill")
		p3WantNotContains(t, svg, ` stroke="`, "PS_NULL pen emits no stroke")

		stroked := p3SVG(t,
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_SOLID, 1, 1, p3RefBlue),
			rec(META_PIE, 50, 100, 10, 50, 80, 80, 20, 20),
		)
		p3WantContains(t, stroked, `fill="#ff0000" fill-rule="evenodd"`, "stroked pie fill")
		p3WantContains(t, stroked, ` stroke="#0000ff" stroke-width="1"`, "stroked pie outline")
		p3WantContains(t, stroked, `L50 50 Z`, "stroked pie path")
	})

	t.Run("SVGEllipsePath", func(t *testing.T) {
		svg := p3SVG(t,
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_SOLID, 1, 1, p3RefBlue),
			rec(META_ELLIPSE, 80, 80, 20, 20),
		)
		p3WantContains(t, svg, `d="M80 50 C`, "ellipse starts at rightmost point with cubic curves")
		p3WantContains(t, svg, `C`, "ellipse uses cubic bezier segments")
		p3WantContains(t, svg, ` Z"`, "ellipse path is closed")
		p3WantContains(t, svg, `fill="#ff0000" fill-rule="evenodd"`, "ellipse fill")
		p3WantContains(t, svg, ` stroke="#0000ff" stroke-width="1"`, "ellipse stroke")
		if got := strings.Count(svg, "<path"); got != 1 {
			t.Errorf("ellipse emits %d paths, want 1: %s", got, svg)
		}
	})

	t.Run("SVGRoundRectPath", func(t *testing.T) {
		svg := p3SVG(t,
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_SOLID, 1, 1, p3RefBlue),
			rec(META_ROUNDRECT, 20, 20, 80, 80, 20, 20),
		)
		p3WantContains(t, svg, `d="M30 20 L70 20 C`, "rounded rectangle starts with straight top edge then corner curve")
		p3WantContains(t, svg, ` Z"`, "rounded rectangle closed")
		p3WantContains(t, svg, `fill="#ff0000" fill-rule="evenodd"`, "rounded rectangle fill")
		p3WantContains(t, svg, ` stroke="#0000ff" stroke-width="1"`, "rounded rectangle stroke")
		p3WantNotContains(t, svg, `h60 v60`, "rounded corners are not a plain rect")

		zero := p3SVG(t,
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_SOLID, 1, 1, p3RefBlue),
			rec(META_ROUNDRECT, 0, 0, 80, 80, 20, 20),
		)
		p3WantContains(t, zero, `d="M20 20 h60 v60 h-60 Z"`, "zero radius emitted as a rectangle primitive")
		p3WantContains(t, zero, `fill="#ff0000" fill-rule="evenodd"`, "zero radius fill")
		p3WantContains(t, zero, ` stroke="#0000ff" stroke-width="1"`, "zero radius stroke")
		p3WantNotContains(t, zero, " C", "zero radius has no curve commands")
	})

	t.Run("SVGGeometryWithNoPaintEmitsNothing", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			rec  []byte
		}{
			{"ellipse", rec(META_ELLIPSE, 80, 80, 20, 20)},
			{"roundrect", rec(META_ROUNDRECT, 20, 20, 80, 80, 20, 20)},
			{"chord", rec(META_CHORD, 50, 100, 10, 50, 80, 80, 20, 20)},
			{"pie", rec(META_PIE, 50, 100, 10, 50, 80, 80, 20, 20)},
		} {
			t.Run(tc.name, func(t *testing.T) {
				svg := p3SVG(t,
					p2CreateBrushRec(BS_NULL, p3RefRed, 0),
					p2CreatePenRec(PS_NULL, 1, 1, p3RefBlue),
					tc.rec,
				)
				p3WantNotContains(t, svg, "<path", "null brush and null pen emit no path")
				p3WantContains(t, svg, "</svg>", "svg wrapper still closed")
			})
		}
	})

	t.Run("ArcGeometryHelper", func(t *testing.T) {
		g, ok := p3ArcGeometry(&WMF{}, 20, 20, 80, 80, 50, 10, 100, 50)
		if !ok {
			t.Fatal("p3ArcGeometry rejected a valid ellipse box")
		}
		if g.cx != 50 || g.cy != 50 || g.rx != 30 || g.ry != 30 {
			t.Errorf("geometry = %+v, want centre (50,50) radii (30,30)", g)
		}
		p2Almost(t, g.a0, -math.Pi/2, "a0")
		p2Almost(t, g.delta, math.Pi/2, "delta")
		if g.steps != 12 {
			t.Errorf("steps = %d, want 12 (sweep / 7.5 degrees)", g.steps)
		}
		pts := g.points()
		if len(pts) != g.steps+1 {
			t.Fatalf("points = %d, want %d", len(pts), g.steps+1)
		}
		if !p3SamePoint(pts[0], p3Point{50, 20}) {
			t.Errorf("first arc point = %v, want (50,20)", pts[0])
		}
		if !p3SamePoint(pts[len(pts)-1], p3Point{80, 50}) {
			t.Errorf("last arc point = %v, want (80,50)", pts[len(pts)-1])
		}
		// 中点应位于右上四分之一椭圆上。
		mid := pts[len(pts)/2]
		if d := math.Hypot(mid[0]-50, mid[1]-50); !p2AlmostEqual(d, 30) {
			t.Errorf("mid arc point %v radius = %v, want 30", mid, d)
		}

		if _, ok := p3ArcGeometry(&WMF{}, 20, 20, 20, 80, 50, 10, 100, 50); ok {
			t.Error("zero-width bounding box must be rejected")
		}
		if _, ok := p3ArcGeometry(&WMF{}, 20, 20, 80, 20, 50, 10, 100, 50); ok {
			t.Error("zero-height bounding box must be rejected")
		}

		// 左上/右下颠倒时取 min/abs，几何保持不变。
		rev, ok := p3ArcGeometry(&WMF{}, 80, 80, 20, 20, 100, 50, 50, 10)
		if !ok {
			t.Fatal("reversed bounding box must be accepted")
		}
		if rev.cx != 50 || rev.cy != 50 || rev.rx != 30 || rev.ry != 30 {
			t.Errorf("reversed geometry = %+v, want centre (50,50) radii (30,30)", rev)
		}
		p2Almost(t, rev.a0, 0, "reversed start angle")
		p2Almost(t, rev.delta, 3*math.Pi/2, "reversed sweep")
		if rev.steps != 36 {
			t.Errorf("reversed steps = %d, want 36", rev.steps)
		}
	})
}

// ---------------------------------------------------------------------------
// P3PixelPatBlt：SETPIXEL 与 PATBLT（PATCOPY/BLACKNESS/WHITENESS、裁剪、图案画刷）
// ---------------------------------------------------------------------------

func p3SuitePixelPatBlt(t *testing.T) {
	t.Run("RasterSetPixelSinglePixel", func(t *testing.T) {
		dev := p3Raster(t, p3SetPixelRec(p3RefRed, 20, 30))
		if dev.width != 200 || dev.height != 200 {
			t.Fatalf("canvas = %dx%d, want 200x200", dev.width, dev.height)
		}
		p3WantPixel(t, dev, 30, 20, p3Red, "set pixel")
		for _, p := range [][2]int{{29, 20}, {31, 20}, {30, 19}, {30, 21}} {
			p3WantPixel(t, dev, p[0], p[1], p3White, "neighbour")
		}
		if got := p3CountColor(dev, p3Red); got != 1 {
			t.Errorf("red pixel count = %d, want 1", got)
		}
	})

	t.Run("SVGSetPixelEmitsRect", func(t *testing.T) {
		svg := p3SVG(t, p3SetPixelRec(p3RefRed, 20, 30))
		p3WantContains(t, svg, `d="M30 20 h1 v1 h-1 Z"`, "set pixel path")
		p3WantContains(t, svg, `fill="#ff0000"`, "set pixel fill")
		p3WantContains(t, svg, `fill-rule="nonzero"`, "set pixel fill rule")
		p3WantContains(t, svg, `transform="matrix(1 0 0 -1 0 200)"`, "set pixel transform")
		p3WantNotContains(t, svg, ` stroke="`, "set pixel must not stroke")
		p3WantNotContains(t, svg, `fill-rule="evenodd"`, "set pixel must use nonzero")
	})

	t.Run("SetPixelOutOfRangeIsClipped", func(t *testing.T) {
		dev := p3Raster(t,
			p3SetPixelRec(p3RefRed, -5, -5),
			p3SetPixelRec(p3RefRed, 250, 250),
			p3SetPixelRec(p3RefRed, 32767, 32767),
			p3SetPixelRec(p3RefRed, -32768, -32768),
		)
		if !p3AllPixelsAre(dev, p3White) {
			t.Errorf("out-of-range SETPIXEL must not paint any canvas pixel")
		}
	})

	t.Run("SetPixelFollowsCanvasScale", func(t *testing.T) {
		dev := p3RasterLimited(t, 100, 100, p3SetPixelRec(p3RefRed, 25, 50))
		if dev.width != 100 || dev.height != 100 {
			t.Fatalf("scaled canvas = %dx%d, want 100x100", dev.width, dev.height)
		}
		// 设备坐标 (25,12.5)，扩展 1 像素后 fillRect 截断为 [25,26)x[12,13)。
		p3WantPixel(t, dev, 25, 12, p3Red, "scaled set pixel")
		if got := p3CountColor(dev, p3Red); got != 1 {
			t.Errorf("scaled red pixel count = %d, want 1", got)
		}
	})

	t.Run("RasterPatBltPatCopySolidBrush", func(t *testing.T) {
		dev := p3Raster(t,
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			recU32(META_PATBLT, ropPATCOPY, 20, 30, 10, 10),
		)
		for _, p := range [][2]int{{10, 10}, {39, 29}, {10, 29}, {39, 10}} {
			p3WantPixel(t, dev, p[0], p[1], p3Red, "patcopy corner")
		}
		for _, p := range [][2]int{{9, 10}, {40, 10}, {10, 30}, {10, 9}} {
			p3WantPixel(t, dev, p[0], p[1], p3White, "patcopy outside")
		}
		if got := p3CountColor(dev, p3Red); got != 600 {
			t.Errorf("patcopy red pixel count = %d, want 600", got)
		}
		svg := p3SVG(t,
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			recU32(META_PATBLT, ropPATCOPY, 20, 30, 10, 10),
		)
		p3WantContains(t, svg, `d="M10 10 h30 v20 h-30 Z"`, "patcopy path")
		p3WantContains(t, svg, `fill="#ff0000" fill-rule="nonzero"`, "patcopy fill")
		p3WantContains(t, svg, `transform="matrix(1 0 0 -1 0 200)"`, "patcopy transform")
		p3WantNotContains(t, svg, ` stroke="`, "patcopy must not stroke")
	})

	t.Run("PatBltNegativeWidthHeightNormalised", func(t *testing.T) {
		records := [][]byte{
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			recU32(META_PATBLT, ropPATCOPY, -20, -30, 30, 40),
		}
		dev := p3Raster(t, records...)
		p3WantPixel(t, dev, 10, 10, p3Red, "negative patblt top-left")
		p3WantPixel(t, dev, 39, 29, p3Red, "negative patblt bottom-right")
		if got := p3CountColor(dev, p3Red); got != 600 {
			t.Errorf("negative patblt red pixel count = %d, want 600", got)
		}
		svg := p3SVG(t, records...)
		p3WantContains(t, svg, `d="M10 10 h30 v20 h-30 Z"`, "negative patblt path")
	})

	t.Run("PatBltBlacknessAndWhitenessIgnoreBrush", func(t *testing.T) {
		records := [][]byte{
			recU32(META_PATBLT, ropBLACKNESS, 20, 30, 10, 10),
			recU32(META_PATBLT, ropWHITENESS, 10, 10, 10, 10),
		}
		dev := p3Raster(t, records...)
		p3WantPixel(t, dev, 15, 15, p3White, "whiteness overwrite")
		p3WantPixel(t, dev, 30, 20, p3Black, "blackness interior")
		p3WantPixel(t, dev, 39, 29, p3Black, "blackness bottom-right")
		p3WantPixel(t, dev, 30, 9, p3White, "blackness above")
		p3WantPixel(t, dev, 30, 19, p3Black, "blackness row 19 inside rect")
		if got := p3CountColor(dev, p3Black); got != 500 {
			t.Errorf("black pixel count = %d, want 500", got)
		}
		if got := p3CountColor(dev, p3White); got != 40000-500 {
			t.Errorf("white pixel count = %d, want %d", got, 40000-500)
		}
		svg := p3SVG(t, records...)
		p3WantContains(t, svg, `d="M10 10 h10 v10 h-10 Z"`, "whiteness path")
		p3WantContains(t, svg, `fill="#000000" fill-rule="nonzero"`, "blackness fill")
		p3WantContains(t, svg, `fill="#ffffff" fill-rule="nonzero"`, "whiteness fill")
	})

	t.Run("PatBltNullBrushPaintsNothing", func(t *testing.T) {
		records := [][]byte{
			p2CreateBrushRec(BS_NULL, p3RefRed, 0),
			recU32(META_PATBLT, ropPATCOPY, 20, 30, 10, 10),
		}
		dev := p3Raster(t, records...)
		if !p3AllPixelsAre(dev, p3White) {
			t.Error("PATCOPY with BS_NULL brush must leave canvas untouched")
		}
		svg := p3SVG(t, records...)
		p3WantNotContains(t, svg, `<path`, "PATCOPY with BS_NULL brush must emit no path")
	})

	t.Run("PatBltLargeExtentIsClipped", func(t *testing.T) {
		records := [][]byte{
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			recU32(META_PATBLT, ropPATCOPY, 200, 32767, 0, 100),
		}
		dev := p3Raster(t, records...)
		p3WantPixel(t, dev, 100, 0, p3Red, "large patblt left")
		p3WantPixel(t, dev, 199, 199, p3Red, "large patblt bottom-right")
		p3WantPixel(t, dev, 99, 0, p3White, "large patblt outside")
		if got := p3CountColor(dev, p3Red); got != 20000 {
			t.Errorf("large patblt red pixel count = %d, want 20000", got)
		}
		svg := p3SVG(t, records...)
		p3WantContains(t, svg, `d="M100 0 h32767 v200 h-32767 Z"`, "large patblt path")
	})

	t.Run("RasterPatBltOpaqueHatch", func(t *testing.T) {
		dev := p3Raster(t,
			p2SetBkColorRec(p3RefBlue),
			p2SetBkModeRec(OPAQUE),
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_DIAGCROSS),
			recU32(META_PATBLT, ropPATCOPY, 20, 30, 10, 10),
		)
		hits, mismatches := 0, 0
		for y := 0; y < 200; y++ {
			for x := 0; x < 200; x++ {
				in := x >= 10 && x < 40 && y >= 10 && y < 30
				hit := p3HatchHit(HS_DIAGCROSS, x, y)
				want := p3White
				if in {
					if hit {
						want = p3Red
					} else {
						want = p3Blue
					}
				}
				if in && hit {
					hits++
				}
				if got := p3At(dev, x, y); got != want {
					mismatches++
				}
			}
		}
		if mismatches != 0 {
			t.Errorf("opaque hatch PATCOPY mismatched %d pixels", mismatches)
		}
		if hits == 0 || hits == 600 {
			t.Errorf("hatch hit count = %d, expected a mix of foreground and background pixels", hits)
		}
		if got := p3CountColor(dev, p3Red); got != hits {
			t.Errorf("foreground pixel count = %d, want %d", got, hits)
		}
		if got := p3CountColor(dev, p3Blue); got != 600-hits {
			t.Errorf("background pixel count = %d, want %d", got, 600-hits)
		}
		if got := p3CountColor(dev, p3White); got != 40000-600 {
			t.Errorf("untouched white pixel count = %d, want %d", got, 40000-600)
		}
		svg := p3SVG(t,
			p2SetBkColorRec(p3RefBlue),
			p2SetBkModeRec(OPAQUE),
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_DIAGCROSS),
			recU32(META_PATBLT, ropPATCOPY, 20, 30, 10, 10),
		)
		p3WantContains(t, svg, `fill="url(#wmfHatch0)" fill-rule="nonzero"`, "hatch patblt fill")
		p3WantContains(t, svg, `<pattern id="wmfHatch0" width="8" height="8" patternUnits="userSpaceOnUse"><rect width="8" height="8" fill="#0000ff"/><path d="M0 0 L8 8 M0 1 L1 0 M1 8 L8 1 " fill="none" stroke="#ff0000" stroke-width="1"/></pattern>`, "hatch patblt pattern")
		p3WantContains(t, svg, `d="M10 10 h30 v20 h-30 Z"`, "hatch patblt path")
		p3WantNotContains(t, p3AfterDefs(svg), ` stroke="`, "hatch patblt path must not be stroked")
	})

	t.Run("RasterPatBltTransparentHatch", func(t *testing.T) {
		dev := p3Raster(t,
			p2SetBkColorRec(p3RefBlue),
			p2SetBkModeRec(TRANSPARENT),
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_DIAGCROSS),
			recU32(META_PATBLT, ropPATCOPY, 20, 30, 10, 10),
		)
		hits, mismatches := 0, 0
		for y := 0; y < 200; y++ {
			for x := 0; x < 200; x++ {
				in := x >= 10 && x < 40 && y >= 10 && y < 30
				hit := in && p3HatchHit(HS_DIAGCROSS, x, y)
				want := p3White
				if hit {
					want = p3Red
					hits++
				}
				if got := p3At(dev, x, y); got != want {
					mismatches++
				}
			}
		}
		if mismatches != 0 {
			t.Errorf("transparent hatch PATCOPY mismatched %d pixels", mismatches)
		}
		if hits == 0 || hits == 600 {
			t.Errorf("hatch hit count = %d, expected a mix of foreground and background pixels", hits)
		}
		if got := p3CountColor(dev, p3Red); got != hits {
			t.Errorf("foreground pixel count = %d, want %d", got, hits)
		}
		if got := p3CountColor(dev, p3White); got != 40000-hits {
			t.Errorf("white pixel count = %d, want %d", got, 40000-hits)
		}
		if got := p3CountColor(dev, p3Blue); got != 0 {
			t.Errorf("blue pixel count = %d, want 0", got)
		}
	})
}

// ---------------------------------------------------------------------------
// P3MappingState：映射模式、视口/窗口、DC 栈与恢复后的渲染
// ---------------------------------------------------------------------------

func p3SuiteMappingState(t *testing.T) {
	t.Run("DefaultStateAndIdentity", func(t *testing.T) {
		doc := p2Parse(t, p3Canvas())
		if doc.dc.ww != 200 || doc.dc.wh != 200 {
			t.Errorf("window ext = (%d,%d), want (200,200)", doc.dc.ww, doc.dc.wh)
		}
		if doc.dc.mapMode != MM_TEXT {
			t.Errorf("mapMode = %d, want MM_TEXT", doc.dc.mapMode)
		}
		if doc.scale != 1 {
			t.Errorf("scale = %v, want 1", doc.scale)
		}
		if doc.dc.fillMode != OPAQUE {
			t.Errorf("fillMode = %d, want OPAQUE", doc.dc.fillMode)
		}
		if doc.dc.polyfillmode != ALTERNATE {
			t.Errorf("polyfillmode = %d, want ALTERNATE", doc.dc.polyfillmode)
		}
		if len(doc.dcStack) != 0 || doc.dcStackIndex != 0 {
			t.Errorf("DC stack depth = %d/%d, want 0/0", len(doc.dcStack), doc.dcStackIndex)
		}
		p1ExpectDiags(t, doc)
		p2CheckLogical(t, doc, 50, 50, 50, 50, "mm_text identity")
		p2Almost(t, doc.toAbsoluteX(50), 50, "toAbsoluteX(50)")
		p2Almost(t, doc.toAbsoluteY(50), 50, "toAbsoluteY(50)")
	})

	t.Run("MetricMappingModes", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			mode uint16
			unit float64
		}{
			{"lometric", MM_LOMETRIC, 254},
			{"himetric", MM_HIMETRIC, 2540},
			{"loenglish", MM_LOENGLISH, 100},
			{"hienglish", MM_HIENGLISH, 1000},
			{"twips", MM_TWIPS, 1440},
		} {
			doc := p2Parse(t, p3Canvas(p2SetMapModeRec(tc.mode)))
			if doc.dc.mapMode != tc.mode {
				t.Errorf("%s: mapMode = %d, want %d", tc.name, doc.dc.mapMode, tc.mode)
			}
			p2Almost(t, doc.toAbsoluteX(tc.unit), 96, tc.name+" +x unit")
			p2Almost(t, doc.toAbsoluteY(tc.unit), -96, tc.name+" +y unit")
			p2Almost(t, doc.toAbsoluteY(-tc.unit), 96, tc.name+" -y unit")
			p2Almost(t, doc.toAbsoluteX(-tc.unit), -96, tc.name+" -x unit")
			p2Almost(t, doc.toAbsoluteX(200), 200*96/tc.unit, tc.name+" toAbsoluteX(200)")
			p2Almost(t, doc.toAbsoluteY(200), -(200 * 96 / tc.unit), tc.name+" toAbsoluteY(200)")
			p2CheckLogical(t, doc, 0, 0, 0, 0, tc.name+" origin")
		}
	})

	t.Run("RasterMetricWithWindowOrigin", func(t *testing.T) {
		records := [][]byte{
			p2SetMapModeRec(MM_LOMETRIC),
			p2SetWindowOrgRec(254, 0),
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			rec(META_RECTANGLE, 254, 254, 0, 0),
		}
		dev := p3Raster(t, records...)
		p3WantPixel(t, dev, 50, 50, p3Red, "metric rect interior")
		p3WantPixel(t, dev, 95, 95, p3Red, "metric rect bottom-right")
		for _, p := range [][2]int{{100, 100}, {96, 50}, {50, 96}, {0, 97}} {
			p3WantPixel(t, dev, p[0], p[1], p3White, "metric rect outside")
		}
		if got := p3CountColor(dev, p3Red); got != 96*96 {
			t.Errorf("metric rect red pixel count = %d, want %d", got, 96*96)
		}
	})

	t.Run("AnisotropicMapping", func(t *testing.T) {
		doc := p2Parse(t, p3Canvas(
			p2SetMapModeRec(MM_ANISOTROPIC),
			p2SetViewportExtRec(200, 100),
		))
		if doc.dc.vw != 100 || doc.dc.vh != 200 {
			t.Fatalf("viewport ext = (%d,%d), want (100,200)", doc.dc.vw, doc.dc.vh)
		}
		p2CheckLogical(t, doc, 100, 100, 50, 100, "anisotropic (100,100)")
		p2CheckLogical(t, doc, 200, 200, 100, 200, "anisotropic (200,200)")
	})

	t.Run("IsotropicMappingUsesSmallerRatio", func(t *testing.T) {
		doc := p2Parse(t, p3Canvas(
			p2SetMapModeRec(MM_ISOTROPIC),
			p2SetViewportExtRec(200, 100),
		))
		p2CheckLogical(t, doc, 100, 100, 50, 50, "isotropic (100,100)")
		p2CheckLogical(t, doc, 200, 200, 100, 100, "isotropic (200,200)")
		p2CheckLogical(t, doc, 50, 100, 25, 50, "isotropic (50,100)")
	})

	t.Run("RasterAnisotropicRectangle", func(t *testing.T) {
		records := [][]byte{
			p2SetMapModeRec(MM_ANISOTROPIC),
			p2SetViewportExtRec(200, 100),
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			rec(META_RECTANGLE, 120, 120, 20, 20),
		}
		dev := p3Raster(t, records...)
		p3WantPixel(t, dev, 30, 30, p3Red, "anisotropic rect interior")
		p3WantPixel(t, dev, 59, 119, p3Red, "anisotropic rect bottom-right")
		for _, p := range [][2]int{{70, 30}, {30, 130}, {9, 30}, {60, 60}, {30, 19}} {
			p3WantPixel(t, dev, p[0], p[1], p3White, "anisotropic rect outside")
		}
		if got := p3CountColor(dev, p3Red); got != 50*100 {
			t.Errorf("anisotropic rect red pixel count = %d, want %d", got, 50*100)
		}
		svg := p3SVG(t, records...)
		p3WantContains(t, svg, `d="M10 20 h50 v100 h-50 Z"`, "anisotropic rect SVG path")
	})

	t.Run("ViewportAndWindowOrigin", func(t *testing.T) {
		doc := p2Parse(t, p3Canvas(p2SetViewportOrgRec(10, 20)))
		p2CheckLogical(t, doc, 5, 5, 25, 15, "viewport origin")
		p2CheckLogical(t, doc, 0, 0, 20, 10, "viewport origin zero")

		doc = p2Parse(t, p3Canvas(p2SetWindowOrgRec(100, 50)))
		if doc.dc.wx != 50 || doc.dc.wy != 100 {
			t.Errorf("window org = (%d,%d), want (50,100)", doc.dc.wx, doc.dc.wy)
		}
		p2CheckLogical(t, doc, 50, 100, 0, 0, "window origin anchor")
		p2CheckLogical(t, doc, 60, 110, 10, 10, "window origin offset")

		doc = p2Parse(t, p3Canvas(p2SetViewportOrgRec(10, 20), p2SetWindowOrgRec(100, 50)))
		// 视口原点 (20,10) 与窗口原点 (50,100) 叠加：ox=50, oy=100；dx=vx+(x-ox)。
		p2CheckLogical(t, doc, 5, 5, -25, -85, "combined origin")
		p2CheckLogical(t, doc, 50, 100, 20, 10, "combined origin anchor")

		dev := p3Raster(t, p2SetViewportOrgRec(10, 20), p3SetPixelRec(p3RefRed, 5, 5))
		p3WantPixel(t, dev, 25, 15, p3Red, "pixel under viewport origin")
		if got := p3CountColor(dev, p3Red); got != 1 {
			t.Errorf("viewport origin red pixel count = %d, want 1", got)
		}
	})

	t.Run("SaveRestoreDCParserState", func(t *testing.T) {
		doc := p2Parse(t, p3Canvas(
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_SOLID, 4, 4, p3RefBlue),
			p2SetPolyFillModeRec(WINDING),
			p2SetBkModeRec(TRANSPARENT),
			p2SetBkColorRec(ColorRef{Green: 200}),
			p2SetMapModeRec(MM_ANISOTROPIC),
			p2SetViewportExtRec(200, 100),
			p2SaveDCRec(),
			p2CreateBrushRec(BS_SOLID, p3RefGreen, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			p2SetPolyFillModeRec(ALTERNATE),
			p2SetBkModeRec(OPAQUE),
			p2SetBkColorRec(p3RefBlue),
			p2SetMapModeRec(MM_TEXT),
			p2SetViewportExtRec(0, 0),
			p2RestoreDCRec(-1),
		))
		if doc.dc.brush.BrushStyle != BS_SOLID || doc.dc.brush.ColorRef != p3RefRed {
			t.Errorf("brush after restore = %+v, want BS_SOLID red", doc.dc.brush)
		}
		if doc.dc.pen.ColorRef != p3RefBlue || doc.dc.pen.Width.X != 4 {
			t.Errorf("pen after restore = %+v, want blue width 4", doc.dc.pen)
		}
		if doc.dc.polyfillmode != WINDING {
			t.Errorf("polyfillmode after restore = %d, want WINDING", doc.dc.polyfillmode)
		}
		if doc.dc.fillMode != TRANSPARENT {
			t.Errorf("fillMode after restore = %d, want TRANSPARENT", doc.dc.fillMode)
		}
		if doc.dc.fillColor != (ColorRef{Green: 200}) {
			t.Errorf("fillColor after restore = %+v, want green background", doc.dc.fillColor)
		}
		if doc.dc.mapMode != MM_ANISOTROPIC {
			t.Errorf("mapMode after restore = %d, want MM_ANISOTROPIC", doc.dc.mapMode)
		}
		if doc.dc.vw != 100 || doc.dc.vh != 200 {
			t.Errorf("viewport ext after restore = (%d,%d), want (100,200)", doc.dc.vw, doc.dc.vh)
		}
		if len(doc.dcStack) != 0 || doc.dcStackIndex != 0 {
			t.Errorf("DC stack after restore = %d/%d, want 0/0", len(doc.dcStack), doc.dcStackIndex)
		}
		p1ExpectDiags(t, doc)
	})

	t.Run("SaveRestoreDCNestedLevels", func(t *testing.T) {
		doc := p2Parse(t, p3Canvas(
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2SetPolyFillModeRec(WINDING),
			p2SetBkModeRec(TRANSPARENT),
			p2SaveDCRec(),
			p2CreateBrushRec(BS_SOLID, p3RefGreen, 0),
			p2SetPolyFillModeRec(ALTERNATE),
			p2SetBkModeRec(OPAQUE),
			p2SaveDCRec(),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			p2CreateBrushRec(BS_SOLID, p3RefBlack, 0),
			p2RestoreDCRec(-1),
		))
		if doc.dc.brush.ColorRef != p3RefGreen {
			t.Errorf("inner restore brush = %+v, want green", doc.dc.brush.ColorRef)
		}
		if doc.dc.pen.PenStyle != PS_SOLID {
			t.Errorf("inner restore pen style = %#x, want PS_SOLID", doc.dc.pen.PenStyle)
		}
		if doc.dc.polyfillmode != ALTERNATE || doc.dc.fillMode != OPAQUE {
			t.Errorf("inner restore modes = polyfill %d / bk %d, want ALTERNATE/OPAQUE", doc.dc.polyfillmode, doc.dc.fillMode)
		}
		if len(doc.dcStack) != 1 || doc.dcStackIndex != 1 {
			t.Errorf("DC stack depth = %d/%d, want 1/1", len(doc.dcStack), doc.dcStackIndex)
		}

		doc = p2Parse(t, p3Canvas(
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2SetPolyFillModeRec(WINDING),
			p2SetBkModeRec(TRANSPARENT),
			p2SaveDCRec(),
			p2CreateBrushRec(BS_SOLID, p3RefGreen, 0),
			p2SetPolyFillModeRec(ALTERNATE),
			p2SetBkModeRec(OPAQUE),
			p2SaveDCRec(),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			p2CreateBrushRec(BS_SOLID, p3RefBlack, 0),
			p2RestoreDCRec(-2),
		))
		if doc.dc.brush.BrushStyle != BS_SOLID || doc.dc.brush.ColorRef != p3RefRed {
			t.Errorf("outer restore brush = %+v, want red", doc.dc.brush)
		}
		if doc.dc.pen.PenStyle != PS_SOLID {
			t.Errorf("outer restore pen style = %#x, want PS_SOLID", doc.dc.pen.PenStyle)
		}
		if doc.dc.polyfillmode != WINDING || doc.dc.fillMode != TRANSPARENT {
			t.Errorf("outer restore modes = polyfill %d / bk %d, want WINDING/TRANSPARENT", doc.dc.polyfillmode, doc.dc.fillMode)
		}
		if len(doc.dcStack) != 0 || doc.dcStackIndex != 0 {
			t.Errorf("DC stack after outer restore = %d/%d, want 0/0", len(doc.dcStack), doc.dcStackIndex)
		}
		p1ExpectDiags(t, doc)
	})

	t.Run("RasterRestoreRedrawsWithSavedObjects", func(t *testing.T) {
		records := [][]byte{
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_SOLID, 4, 4, p3RefBlue),
			p2SetPolyFillModeRec(WINDING),
			p2SaveDCRec(),
			p2CreateBrushRec(BS_SOLID, p3RefGreen, 0),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlack),
			p2SetPolyFillModeRec(ALTERNATE),
			p2RestoreDCRec(-1),
			p3SquareRec(20, 20, 80, 80),
		}
		dev := p3Raster(t, records...)
		p3WantPixel(t, dev, 50, 50, p3Red, "restored fill")
		p3WantPixel(t, dev, 20, 50, p3Blue, "restored outline")
		if got := p3CountColor(dev, p3Green); got != 0 {
			t.Errorf("green pixel count = %d, want 0 after restore", got)
		}
		if got := p3CountColor(dev, p3Blue); got == 0 {
			t.Error("blue outline pixels missing after restore")
		}
		svg := p3SVG(t, records...)
		p3WantContains(t, svg, `fill="#ff0000" fill-rule="nonzero"`, "restored fill attr keeps saved WINDING mode")
		p3WantContains(t, svg, `stroke="#0000ff" stroke-width="4"`, "restored stroke attr")
	})
}

// ---------------------------------------------------------------------------
// P3DeviceErrors：RenderBackend/SVGDevice 的显式报错、回退与非法输入
// ---------------------------------------------------------------------------

func p3SuiteDeviceErrors(t *testing.T) {
	const hatchErr = "wmf: BS_HATCHED brush requires a renderer implementing HatchFillDevice; refusing to degrade hatched fill to a solid colour"
	// 记录一次 200x200 画布上由 RenderBackend 下发的完整调用序列。
	p3SquareCalls := func(withPen bool) []string {
		calls := []string{
			"Concat(1 0 0 -1 0 200)",
			"MoveTo(20 20)", "LineTo(80 20)", "LineTo(80 80)", "LineTo(20 80)", "ClosePath()",
		}
		if withPen {
			calls = append(calls,
				"SetStrokeRGB(0 0 1)", "SetLineWidth(1)", "SetLineCap(1)", "SetLineJoin(1)", "SetDash([],0)", "Stroke()")
		} else {
			calls = append(calls, "EndPath()")
		}
		return calls
	}

	t.Run("HatchBrushOnPlainDeviceFails", func(t *testing.T) {
		stub := &p3RecordDevice{}
		doc := p3Canvas(
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS),
			p2CreatePenRec(PS_SOLID, 1, 1, p3RefBlue),
			p3SquareRec(20, 20, 80, 80),
		)
		err := PlayOnDevice(doc, stub, 200, 200)
		if err == nil || err.Error() != hatchErr {
			t.Fatalf("PlayOnDevice error = %v, want %q", err, hatchErr)
		}
		p3WantCallOrder(t, stub.calls, p3SquareCalls(true)...)
		if len(stub.calls) != 12 {
			t.Errorf("device calls = %d, want 12:\n%s", len(stub.calls), stub.joined())
		}
		p3WantNotContains(t, stub.joined(), "SetFillRGB(", "failed hatch fill must not set solid fill")
		p3WantNotContains(t, stub.joined(), "Fill(", "failed hatch fill must not fill")
		p3WantNotContains(t, stub.joined(), "FillStroke(", "failed hatch fill must not fill-stroke")
		p3WantNotContains(t, stub.joined(), "BeginPage(", "PlayOnDevice must not begin page")
		p3WantNotContains(t, stub.joined(), "EndPage(", "PlayOnDevice must not end page")
	})

	t.Run("HatchBrushWithNullPenReportsErrorOnce", func(t *testing.T) {
		stub := &p3RecordDevice{}
		doc := p3Canvas(
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS),
			p2CreatePenRec(PS_NULL, 1, 1, p3RefBlue),
			p3SquareRec(20, 20, 80, 80),
		)
		err := PlayOnDevice(doc, stub, 200, 200)
		if err == nil || err.Error() != hatchErr {
			t.Fatalf("PlayOnDevice error = %v, want %q", err, hatchErr)
		}
		p3WantCallOrder(t, stub.calls, p3SquareCalls(false)...)
		if len(stub.calls) != 7 {
			t.Errorf("device calls = %d, want 7:\n%s", len(stub.calls), stub.joined())
		}
		p3WantNotContains(t, stub.joined(), "Stroke()", "PS_NULL pen must not stroke")
		p3WantNotContains(t, stub.joined(), "SetStrokeRGB(", "PS_NULL pen must not configure stroke")
		p3WantNotContains(t, stub.joined(), "SetFillRGB(", "failed hatch fill must not set solid fill")
		p3WantNotContains(t, stub.joined(), "EndPage(", "PlayOnDevice must not end page")
	})

	t.Run("HatchBrushRendersOnSVGDevice", func(t *testing.T) {
		doc := p3Canvas(
			p2CreateBrushRec(BS_HATCHED, p3RefRed, HS_CROSS),
			p2CreatePenRec(PS_SOLID, 1, 1, p3RefBlue),
			p3SquareRec(20, 20, 80, 80),
		)
		out, err := RenderToSVG(doc, 200, 200)
		if err != nil {
			t.Fatalf("RenderToSVG: unexpected error: %v", err)
		}
		svg := string(out)
		p3WantContains(t, svg, `fill="url(#wmfHatch0)" fill-rule="evenodd" stroke="#0000ff" stroke-width="1" stroke-linecap="round" stroke-linejoin="round"`, "svg hatch fill+stroke attrs")
		p3WantContains(t, svg, `<rect width="8" height="8" fill="#000000"/>`, "default opaque background is black")
		p3WantContains(t, svg, `stroke="#ff0000"`, "hatch foreground")
		p3WantContains(t, svg, `<defs><pattern id="wmfHatch0"`, "pattern in defs")
	})

	t.Run("SolidBrushOnPlainDeviceDrawsFillAndStroke", func(t *testing.T) {
		stub := &p3RecordDevice{}
		doc := p3Canvas(
			p2CreateBrushRec(BS_SOLID, p3RefRed, 0),
			p2CreatePenRec(PS_SOLID, 2, 2, p3RefBlue),
			p3SquareRec(20, 20, 80, 80),
		)
		if err := PlayOnDevice(doc, stub, 200, 200); err != nil {
			t.Fatalf("PlayOnDevice: unexpected error: %v", err)
		}
		want := []string{
			"Concat(1 0 0 -1 0 200)",
			"MoveTo(20 20)", "LineTo(80 20)", "LineTo(80 80)", "LineTo(20 80)", "ClosePath()",
			"SetFillRGB(1 0 0)",
			"SetStrokeRGB(0 0 1)", "SetLineWidth(2)", "SetLineCap(1)", "SetLineJoin(1)", "SetDash([],0)",
			"FillStroke(true)",
		}
		p3WantCallOrder(t, stub.calls, want...)
		if len(stub.calls) != len(want) {
			t.Errorf("device calls = %d, want %d:\n%s", len(stub.calls), len(want), stub.joined())
		}
		p3WantNotContains(t, stub.joined(), "BeginPage(", "PlayOnDevice must not begin page")
		p3WantNotContains(t, stub.joined(), "EndPage(", "PlayOnDevice must not end page")
		p3WantNotContains(t, stub.joined(), "Fill(", "both paints must use FillStroke")
		p3WantNotContains(t, stub.joined(), "Stroke()", "both paints must use FillStroke")
	})

	t.Run("SVGBytesRejectsUnsupportedFormat", func(t *testing.T) {
		dev := NewSVGDeviceNoBackdrop()
		data, err := dev.Bytes("png")
		if err == nil {
			t.Fatal("Bytes(\"png\") must fail")
		}
		if data != nil {
			t.Errorf("Bytes(\"png\") data = %q, want nil", data)
		}
		p3WantContains(t, err.Error(), `unsupported SVG output format "png"`, "unsupported format error")
		if _, err := dev.Bytes("SVG"); err == nil {
			t.Error("format comparison must be case-sensitive")
		}

		dev.BeginPage(10, 10, 72)
		out, err := dev.Bytes("svg")
		if err != nil {
			t.Fatalf("Bytes(\"svg\"): unexpected error: %v", err)
		}
		p3WantContains(t, string(out), `<svg `, "begun page svg element")
		p3WantContains(t, string(out), `width="10" height="10"`, "begun page size")

		zero, err := (&SVGDevice{}).Bytes("svg")
		if err != nil {
			t.Fatalf("zero-value SVGDevice Bytes: unexpected error: %v", err)
		}
		p3WantContains(t, string(zero), `width="0" height="0"`, "zero-value device size")
		p3WantContains(t, string(zero), `</svg>`, "zero-value device closes svg")
	})

	t.Run("BackendDimensionAccessorsUseDefaults", func(t *testing.T) {
		b := NewSVGBackend()
		if b.GetMaxWidth() != 720 || b.GetMaxHeight() != 720 {
			t.Errorf("NewSVGBackend defaults = (%v,%v), want (720,720)", b.GetMaxWidth(), b.GetMaxHeight())
		}
		for _, v := range []float64{0, -5} {
			b.SetMaxWidth(v)
			if b.GetMaxWidth() != 720 {
				t.Errorf("GetMaxWidth after SetMaxWidth(%v) = %v, want 720", v, b.GetMaxWidth())
			}
			b.SetMaxHeight(v)
			if b.GetMaxHeight() != 720 {
				t.Errorf("GetMaxHeight after SetMaxHeight(%v) = %v, want 720", v, b.GetMaxHeight())
			}
		}
		b = NewSVGBackend(WithRenderMaxWidth(640), WithRenderMaxHeight(480))
		if b.GetMaxWidth() != 640 || b.GetMaxHeight() != 480 {
			t.Errorf("configured SVG backend = (%v,%v), want (640,480)", b.GetMaxWidth(), b.GetMaxHeight())
		}
		b = NewSVGBackend(WithRenderMaxWidth(0))
		if b.GetMaxWidth() != 720 {
			t.Errorf("zero option width = %v, want 720 fallback", b.GetMaxWidth())
		}
		if b.Bytes() != nil || b.Err() != nil {
			t.Errorf("fresh backend Bytes/Err = (%v,%v), want nil/nil", b.Bytes(), b.Err())
		}

		stub := &p3RecordDevice{}
		rb := NewRenderBackend(stub)
		if rb.GetMaxWidth() != 720 || rb.GetMaxHeight() != 720 {
			t.Errorf("NewRenderBackend defaults = (%v,%v), want (720,720)", rb.GetMaxWidth(), rb.GetMaxHeight())
		}
		rb = NewRenderBackend(stub, WithRenderMaxWidth(320))
		if rb.GetMaxWidth() != 320 || rb.GetMaxHeight() != 720 {
			t.Errorf("NewRenderBackend(320) = (%v,%v), want (320,720)", rb.GetMaxWidth(), rb.GetMaxHeight())
		}
		if rb.Bytes() != nil || rb.Err() != nil {
			t.Errorf("wrapper Bytes/Err = (%v,%v), want nil/nil", rb.Bytes(), rb.Err())
		}

		s := NewSvg(&bytes.Buffer{})
		if s.GetMaxWidth() != 720 || s.GetMaxHeight() != 720 {
			t.Errorf("NewSvg defaults = (%v,%v), want (720,720)", s.GetMaxWidth(), s.GetMaxHeight())
		}
	})

	t.Run("InvalidInputFailsBeforeTouchingDevice", func(t *testing.T) {
		if img, err := RenderToImage([]byte("not a wmf"), 200, 200); err == nil || img != nil {
			t.Errorf("RenderToImage(invalid) = (%v,%v), want (nil,error)", img, err)
		}
		if out, err := RenderToSVG([]byte("not a wmf"), 200, 200); err == nil || out != nil {
			t.Errorf("RenderToSVG(invalid) = (%v,%v), want (nil,error)", out, err)
		}
		stub := &p3RecordDevice{}
		if err := PlayOnDevice([]byte("not a wmf"), stub, 200, 200); err == nil {
			t.Error("PlayOnDevice(invalid) must fail")
		}
		if len(stub.calls) != 0 {
			t.Errorf("invalid input must not touch device, got calls:\n%s", stub.joined())
		}
	})

	t.Run("NewWMFDoesNotCallBeginPageOnEmbeddedDevice", func(t *testing.T) {
		stub := &p3RecordDevice{}
		rb := NewRenderBackend(stub)
		doc := p3Canvas(p3SetPixelRec(p3RefRed, 10, 10))
		if _, err := NewWMF(doc, WithDevice(rb)); err != nil {
			t.Fatalf("NewWMF: unexpected error: %v", err)
		}
		if len(stub.calls) == 0 {
			t.Fatal("expected the embedded device to receive playback calls")
		}
		p3WantNotContains(t, stub.joined(), "BeginPage(", "NewWMF must not begin page on caller-owned device")
		p3WantNotContains(t, stub.joined(), "EndPage(", "NewWMF must not end page on caller-owned device")
		p3WantCallOrder(t, stub.calls, "Concat(1 0 0 -1 0 200)", "SetFillRGB(1 0 0)", "Rect(10 10 1 1)", "Fill(false)")
	})
}

// ---------------------------------------------------------------------------
// P3SamplesRender：用真实样本验证 Raster 与 SVG 端到端渲染回归
// ---------------------------------------------------------------------------

func p3SuiteSamplesRender(t *testing.T) {
	for _, name := range []string{"2doorvan.wmf", "image1.wmf", "image4.wmf"} {
		name := name
		t.Run(name, func(t *testing.T) {
			data := p2SampleData(t, name)

			img, err := RenderToImage(data, 720, 720)
			if err != nil {
				t.Fatalf("RenderToImage(720): unexpected error: %v", err)
			}
			if img == nil {
				t.Fatal("RenderToImage(720) returned nil image")
			}
			if d := img.Bounds(); d.Dx() <= 0 || d.Dy() <= 0 {
				t.Fatalf("RenderToImage(720) bounds = %v, want non-empty", d)
			}

			out, err := RenderToSVG(data, 720, 720)
			if err != nil {
				t.Fatalf("RenderToSVG(720): unexpected error: %v", err)
			}
			if !bytes.HasPrefix(out, []byte("<svg ")) || !bytes.Contains(out, []byte("</svg>")) || len(out) <= 50 {
				t.Errorf("RenderToSVG(720) produced %d bytes that do not look like an SVG document", len(out))
			}

			small, err := RenderToImage(data, 100, 100)
			if err != nil {
				t.Fatalf("RenderToImage(100): unexpected error: %v", err)
			}
			if small == nil {
				t.Fatal("RenderToImage(100) returned nil image")
			}
			if d := small.Bounds(); d.Dx() <= 0 || d.Dy() <= 0 || d.Dx() > 100 || d.Dy() > 100 {
				t.Errorf("RenderToImage(100) bounds = %v, want within 100x100", d)
			}

			smallSVG, err := RenderToSVG(data, 100, 100)
			if err != nil {
				t.Fatalf("RenderToSVG(100): unexpected error: %v", err)
			}
			if !bytes.HasPrefix(smallSVG, []byte("<svg ")) || !bytes.Contains(smallSVG, []byte("</svg>")) {
				t.Errorf("RenderToSVG(100) produced %d bytes that are not an SVG document", len(smallSVG))
			}
		})
	}
}
