package wmf

import "math"

// p3Point is a device-space point used by the path/geometry helpers.
type p3Point [2]float64

func p3SamePoint(a, b p3Point) bool {
	return math.Abs(a[0]-b[0]) < 1e-9 && math.Abs(a[1]-b[1]) < 1e-9
}

// p3CleanPoints removes consecutive duplicates and, for closed rings, a
// trailing point equal to the first one.
func p3CleanPoints(pts []p3Point, closed bool) []p3Point {
	out := make([]p3Point, 0, len(pts))
	for _, p := range pts {
		if len(out) > 0 && p3SamePoint(out[len(out)-1], p) {
			continue
		}
		out = append(out, p)
	}
	if closed && len(out) > 1 && p3SamePoint(out[0], out[len(out)-1]) {
		out = out[:len(out)-1]
	}
	return out
}

// p3EnsureOrientation returns the polygon with counter-clockwise winding so
// overlapping primitives behave predictably under the nonzero rule.
func p3EnsureOrientation(poly []p3Point) []p3Point {
	area := 0.0
	n := len(poly)
	for i := 0; i < n; i++ {
		a := poly[i]
		b := poly[(i+1)%n]
		area += a[0]*b[1] - b[0]*a[1]
	}
	if area >= 0 {
		return poly
	}
	out := make([]p3Point, n)
	for i := range poly {
		out[i] = poly[n-1-i]
	}
	return out
}

func p3RectRing(x, y, ww, hh float64) []p3Point {
	return []p3Point{{x, y}, {x + ww, y}, {x + ww, y + hh}, {x, y + hh}}
}

func p3EllipseSteps(rx, ry float64) int {
	r := math.Max(math.Abs(rx), math.Abs(ry))
	n := int(math.Ceil(2 * math.Pi * r / 2))
	if n < 24 {
		n = 24
	}
	if n > 720 {
		n = 720
	}
	return n
}

// p3EllipsePoints flattens an ellipse into a closed polygon (no repeated end).
func p3EllipsePoints(cx, cy, rx, ry float64) []p3Point {
	n := p3EllipseSteps(rx, ry)
	out := make([]p3Point, 0, n)
	for i := 0; i < n; i++ {
		t := 2 * math.Pi * float64(i) / float64(n)
		out = append(out, p3Point{cx + rx*math.Cos(t), cy + ry*math.Sin(t)})
	}
	return out
}

func p3ArcQuarterSteps(rx, ry float64) int {
	r := math.Max(math.Abs(rx), math.Abs(ry))
	n := int(math.Ceil(math.Pi * r / 4))
	if n < 4 {
		n = 4
	}
	if n > 180 {
		n = 180
	}
	return n
}

// p3RoundRectPoints flattens a rounded rectangle (y-down device space).
func p3RoundRectPoints(x, y, ww, hh, rx, ry float64) []p3Point {
	if rx <= 0 || ry <= 0 || ww <= 0 || hh <= 0 {
		return p3RectRing(x, y, ww, hh)
	}
	if rx > ww/2 {
		rx = ww / 2
	}
	if ry > hh/2 {
		ry = hh / 2
	}
	steps := p3ArcQuarterSteps(rx, ry)
	out := make([]p3Point, 0, 4*steps+4)
	// Straight-edge endpoints and arc starts coincide, so each arc skips its
	// first sample: the ring has exactly 4 + 4*steps distinct vertices.
	arc := func(cx, cy, start float64, count int) {
		for i := 1; i <= count; i++ {
			t := start + (math.Pi/2)*float64(i)/float64(steps)
			out = append(out, p3Point{cx + rx*math.Cos(t), cy + ry*math.Sin(t)})
		}
	}
	out = append(out, p3Point{x + rx, y})
	out = append(out, p3Point{x + ww - rx, y})
	arc(x+ww-rx, y+ry, -math.Pi/2, steps)
	out = append(out, p3Point{x + ww, y + hh - ry})
	arc(x+ww-rx, y+hh-ry, 0, steps)
	out = append(out, p3Point{x + rx, y + hh})
	arc(x+rx, y+hh-ry, math.Pi/2, steps)
	out = append(out, p3Point{x, y + ry})
	// 最后一段弧跳过与首顶点重合的终点，环中不重复追加闭合点。
	arc(x+rx, y+ry, math.Pi, steps-1)
	return out
}

// p3ArcSpan computes the start angle, CCW sweep and sample count for an arc
// defined by its bounding ellipse and two radial endpoints. The sweep is
// sampled every 7.5 degrees or finer; steps is the number of chords, so the
// flattened arc (see p3ArcPoints) always carries steps+1 points.
func p3ArcSpan(cx, cy, rx, ry, sx, sy, ex, ey float64) (a0, delta float64, steps int) {
	a0 = math.Atan2((sy-cy)/ry, (sx-cx)/rx)
	a1 := math.Atan2((ey-cy)/ry, (ex-cx)/rx)
	delta = a1 - a0
	for delta <= 0 {
		delta += 2 * math.Pi
	}
	steps = int(math.Ceil(delta / (math.Pi / 24)))
	if steps < 2 {
		steps = 2
	}
	return
}

func p3ArcPoints(cx, cy, rx, ry, a0, delta float64, steps int) []p3Point {
	out := make([]p3Point, 0, steps+1)
	for i := 0; i <= steps; i++ {
		t := a0 + delta*float64(i)/float64(steps)
		out = append(out, p3Point{cx + rx*math.Cos(t), cy + ry*math.Sin(t)})
	}
	return out
}

// p3CircleSteps returns the vertex count of the flattened disc used for round
// caps, joins and ellipses: about 1.5 device units of arc per chord, rounded
// up to a multiple of four so the polygon keeps the four axis extremes and
// stays mirror-symmetric in both directions.
func p3CircleSteps(r float64) int {
	r = math.Abs(r)
	n := int(math.Ceil(2 * math.Pi * r / 1.5))
	n = (n + 3) / 4 * 4
	if n < 12 {
		n = 12
	}
	if n > 96 {
		n = 96
	}
	return n
}

// p3CirclePoints flattens a disc into a positively oriented polygon (no
// repeated end). Vertices include the four axis extremes, so the flattened
// disc reaches exactly radius r at 0/90/180/270 degrees.
func p3CirclePoints(cx, cy, r float64) []p3Point {
	n := p3CircleSteps(r)
	out := make([]p3Point, 0, n)
	for i := 0; i < n; i++ {
		t := 2 * math.Pi * float64(i) / float64(n)
		out = append(out, p3Point{cx + r*math.Cos(t), cy + r*math.Sin(t)})
	}
	return p3EnsureOrientation(out)
}

// p3Segments returns the consecutive segments of a polyline or closed ring.
func p3Segments(pts []p3Point, closedRing bool) [][2]p3Point {
	n := len(pts)
	if n < 2 {
		return nil
	}
	count := n - 1
	if closedRing {
		count = n
	}
	out := make([][2]p3Point, 0, count)
	for i := 0; i < count; i++ {
		a := pts[i]
		b := pts[(i+1)%n]
		if p3SamePoint(a, b) {
			continue
		}
		out = append(out, [2]p3Point{a, b})
	}
	return out
}

// p3DashRuns splits a polyline into the visible "on" runs of a dash pattern.
// An empty or invalid pattern returns the whole polyline as one run.
func p3DashRuns(pts []p3Point, closedRing bool, pattern []float64) [][]p3Point {
	work := pts
	if closedRing && len(pts) > 1 {
		work = append(append([]p3Point(nil), pts...), pts[0])
	}
	segs := p3Segments(work, false)
	if len(segs) == 0 {
		return nil
	}
	total := 0.0
	valid := len(pattern) > 0
	for _, p := range pattern {
		if p <= 0 {
			valid = false
			break
		}
		total += p
	}
	segsLen := make([]float64, len(segs))
	for i, s := range segs {
		segsLen[i] = math.Hypot(s[1][0]-s[0][0], s[1][1]-s[0][1])
	}
	if !valid || total <= 0 {
		run := []p3Point{segs[0][0]}
		for _, s := range segs {
			run = append(run, s[1])
		}
		return [][]p3Point{run}
	}

	var runs [][]p3Point
	var cur []p3Point
	appendPoint := func(p p3Point) {
		if len(cur) == 0 || !p3SamePoint(cur[len(cur)-1], p) {
			cur = append(cur, p)
		}
	}
	flush := func() {
		if len(cur) >= 2 {
			runs = append(runs, cur)
		}
		cur = nil
	}
	pi := 0
	used := 0.0
	advance := func() {
		if pi%2 == 0 {
			flush()
		} else {
			cur = nil
		}
		pi = (pi + 1) % len(pattern)
		used = 0
	}
	for si, s := range segs {
		start := s[0]
		segLen := segsLen[si]
		pos := 0.0
		for pos < segLen-1e-12 {
			remain := pattern[pi] - used
			if remain <= 1e-12 {
				advance()
				continue
			}
			step := segLen - pos
			if remain < step {
				step = remain
			}
			if pi%2 == 0 {
				appendPoint(p3SubPolylineSegment(start, s[1], pos))
				appendPoint(p3SubPolylineSegment(start, s[1], pos+step))
			}
			pos += step
			used += step
			if used >= pattern[pi]-1e-12 {
				advance()
			}
		}
	}
	if pi%2 == 0 {
		flush()
	}
	return runs
}

func p3SubPolylineSegment(a, b p3Point, s float64) p3Point {
	l := math.Hypot(b[0]-a[0], b[1]-a[1])
	if l == 0 || s <= 0 {
		return a
	}
	if s >= l {
		return b
	}
	t := s / l
	return p3Point{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t}
}
