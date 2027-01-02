package main

import (
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
)

// TestColorPipeline pins the color pipeline end to end: the floats a show
// produces must come back as f^screenGamma of light per channel on the wire
// (after Frame's per-channel gamma) and as byte 255*f in the terminal
// preview, so the lights and the preview agree.
func TestColorPipeline(t *testing.T) {
	colors := [][3]float64{
		{0.9, 0.75, 0.18},  // Candle base
		{0.05, 0.08, 0.22}, // Sky dark blue
		{0.4, 0.7, 1.0},    // Raindrops blue
		{1, 0.5, 0},        // orange, no white split
		{1, 1, 1},          // white
		{0.22, 0.22, 0.22}, // gray
		{1.5, 0.5, 0.2},    // over-bright: clamps
		{-0.5, 0.5, 1.5},   // negative and over-bright: clamps
	}
	for _, c := range colors {
		p := rgbw(c[0], c[1], c[2])
		wire := p.gamma()
		w := float64(byte(wire)) / 255
		// light on the strip: the color LED plus the white LED, which
		// contributes to every channel; LED output is linear in wire byte
		light := []float64{
			float64(byte(wire>>24))/255 + w,
			float64(byte(wire>>16))/255 + w,
			float64(byte(wire>>8))/255 + w,
		}
		pr, pg, pb := p.rgb()
		preview := []int{pr, pg, pb}
		for ch, f := range c {
			f = min(1, max(0, f))
			if want := math.Pow(f, screenGamma); math.Abs(light[ch]-want) > 0.02 {
				t.Errorf("rgbw%v ch %d: wire light %.3f, want %.3f", c, ch, light[ch], want)
			}
			want := int(f*255 + 0.5)
			if diff := preview[ch] - want; diff < -1 || diff > 1 {
				t.Errorf("rgbw%v ch %d: preview byte %d, want %d", c, ch, preview[ch], want)
			}
		}
	}
}

// TestHSVPipeline checks that colors without a white channel round-trip
// unchanged through the preview.
func TestHSVPipeline(t *testing.T) {
	for _, h := range []float64{0, 45, 120, 225, 300} {
		p := hsv(h, 0.8, 0.9)
		if byte(p) != 0 {
			t.Errorf("hsv(%v): white channel = %d, want 0", h, byte(p))
		}
		r, g, b := hsvRGB(h, 0.8, 0.9)
		pr, pg, pb := p.rgb()
		preview := []int{pr, pg, pb}
		for ch, f := range []float64{r, g, b} {
			want := int(f*255 + 0.5)
			if diff := preview[ch] - want; diff < -1 || diff > 1 {
				t.Errorf("hsv(%v) ch %d: preview %d, want %d", h, ch, preview[ch], want)
			}
		}
	}
}

// TestInchworm pins the gait: the worm enters from alternating sides, crawls
// monotonically across the string, and the body stretches by one leg gap and
// contracts back as the legs step front to back. Inchworm uses no rand, so
// this test is fully deterministic.
func TestInchworm(t *testing.T) {
	bg := rgbw(0, 0.3, 0)
	bgr, bgg, bgb := bg.rgb()
	if !(bgg > bgr && bgg > bgb) {
		t.Fatalf("background not green: %d,%d,%d", bgr, bgg, bgb)
	}
	type info struct {
		lo, hi int
		legs   int
		center float64
	}
	var infos []info
	const frames = 1300 // two full passes plus the pauses between them
	n := 0
	for frame := range Inchworm() {
		n++
		lo, hi, cnt, legs := lights, -1, 0, 0
		sum := 0.0
		for i, p := range frame {
			r, g, b := p.rgb()
			if r < 0 || r > 255 || g < 0 || g > 255 || b < 0 || b > 255 {
				t.Fatalf("frame %d light %d: insane pixel %d,%d,%d", n, i, r, g, b)
			}
			if p != bg {
				lo = min(lo, i)
				hi = max(hi, i)
				cnt++
				sum += float64(i)
				if r > 150 && g > 100 && b < 100 {
					legs++
				}
			}
		}
		cur := info{lo: -1, hi: -1}
		if cnt > 0 {
			cur = info{lo: lo, hi: hi, legs: legs, center: sum / float64(cnt)}
		}
		infos = append(infos, cur)
		if n >= frames {
			break
		}
	}
	// passes are contiguous runs of frames with the worm on the string
	type pass struct{ start, end int }
	var passes []pass
	for i, cur := range infos {
		if cur.lo >= 0 && (i == 0 || infos[i-1].lo < 0) {
			passes = append(passes, pass{start: i})
		}
		if cur.lo < 0 && i > 0 && infos[i-1].lo >= 0 {
			passes[len(passes)-1].end = i
		}
	}
	if infos[len(infos)-1].lo >= 0 {
		passes[len(passes)-1].end = len(infos)
	}
	if len(passes) < 2 {
		t.Fatalf("expected at least 2 passes in %d frames, got %d", frames, len(passes))
	}
	for pi, p := range passes {
		var sum float64
		cnt := 0
		for i := p.start; i < p.start+5 && i < p.end; i++ {
			sum += infos[i].center
			cnt++
		}
		entry := sum / float64(cnt)
		mid := float64(lights) / 2
		if pi%2 == 0 && entry > mid {
			t.Errorf("pass %d: expected entry from the left, center %.1f", pi, entry)
		}
		if pi%2 == 1 && entry < mid {
			t.Errorf("pass %d: expected entry from the right, center %.1f", pi, entry)
		}
		dir := 1.0
		if entry > mid {
			dir = -1
		}
		prev := infos[p.start].center
		maxWidth, minWidth, legFrames := 0, lights, 0
		for i := p.start; i < p.end; i++ {
			c := infos[i].center
			if dir*(c-prev) < -0.01 {
				t.Errorf("pass %d frame %d: crawl went backwards (%.1f -> %.1f)", pi, i, prev, c)
				break
			}
			prev = c
			if infos[i].lo >= 2 && infos[i].hi <= lights-3 { // fully on screen
				w := infos[i].hi - infos[i].lo + 1
				maxWidth = max(maxWidth, w)
				minWidth = min(minWidth, w)
				if infos[i].legs >= 2 && infos[i].legs <= 8 {
					legFrames++
				}
			}
		}
		if p.end == len(infos) {
			continue // truncated by the frame limit; width needs a full pass
		}
		if maxWidth < 14 || minWidth > 12 || maxWidth-minWidth < 4 {
			t.Errorf("pass %d: body width %d..%d, want a one-leg-gap stretch around 11..15", pi, minWidth, maxWidth)
		}
		if legFrames == 0 {
			t.Errorf("pass %d: no fully-on-screen frame with yellow legs", pi)
		}
	}
}

// TestNoise pins the invariants of the Noise show: every pixel stays above
// the brightness floor, fades are gradual rather than strobing, the initial
// frame is genuinely random, and colors actually change over time. Noise
// uses rand, so the change-count assertions carry wide margins.
func TestNoise(t *testing.T) {
	const frames = 600 // two minutes at the intended 5 fps
	minBright := 255   // smallest max-channel over all pixels (brightness floor)
	maxStep := 0       // largest single-frame channel jump on one light
	maxChanged := 0    // most lights changing in a single frame
	changed := make([]bool, lights)
	distinct := map[pixel]bool{}
	var prev []pixel
	n := 0
	for frame := range Noise() {
		n++
		if n == 1 {
			for _, p := range frame {
				distinct[p] = true
			}
		}
		perFrame := 0
		for i, p := range frame {
			r, g, b := p.rgb()
			minBright = min(minBright, max(r, max(g, b)))
			if prev != nil {
				pr, pg, pb := prev[i].rgb()
				step := max(iabs(r-pr), max(iabs(g-pg), iabs(b-pb)))
				maxStep = max(maxStep, step)
				if step > 8 {
					changed[i] = true
					perFrame++
				}
			}
		}
		maxChanged = max(maxChanged, perFrame)
		prev = slices.Clone(frame)
		if n >= frames {
			break
		}
	}
	nChanged := 0
	for _, c := range changed {
		if c {
			nChanged++
		}
	}
	t.Logf("min brightness %d, max frame step %d, max changed/frame %d, lights changed %d/%d, distinct first frame %d",
		minBright, maxStep, maxChanged, nChanged, lights, len(distinct))
	if minBright < 160 {
		t.Errorf("pixel too dark: max channel %d, want >= 160", minBright)
	}
	if maxStep > 160 {
		t.Errorf("fade too abrupt: channel jumped %d in one frame", maxStep)
	}
	if maxChanged > 15 {
		t.Errorf("too many lights changing at once: %d", maxChanged)
	}
	if len(distinct) < 40 {
		t.Errorf("first frame not random enough: %d distinct colors", len(distinct))
	}
	if nChanged < 40 {
		t.Errorf("too few lights changed color: %d/%d", nChanged, lights)
	}
}

func iabs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// TestNetflix pins the stripe-curtain structure: it loops exactly, fans out
// from a central bar with glints, holds a full curtain with a warm-left/cool-right
// gradient, drifts, contracts, and ends dark.
// Netflix uses no rand, so this test is fully deterministic. Phase boundaries
// mirror the show's constants (fanF=30, driftF=40, foldF=30, beatF=5).
func TestNetflix(t *testing.T) {
	const (
		fanF   = 30
		driftF = 40
		foldF  = 30
		beatF  = 5
		total  = fanF + driftF + foldF + beatF
	)
	bg := rgbw(0.02, 0.02, 0.02)
	var frames [][]pixel
	n := 0
	for frame := range Netflix() {
		frames = append(frames, slices.Clone(frame))
		n++
		if n >= 2*total {
			break
		}
	}
	lit := func(f int) []int {
		var idx []int
		for i, p := range frames[f] {
			if p != bg {
				idx = append(idx, i)
			}
		}
		return idx
	}
	// the show loops exactly
	for i := 0; i < total; i++ {
		if !slices.Equal(frames[i], frames[i+total]) {
			t.Fatalf("frame %d differs between loops", i)
		}
	}
	// frame 0 is a small bar at the center
	bar := lit(0)
	if len(bar) == 0 || len(bar) > 8 {
		t.Errorf("frame 0: expected a small center bar, got %d lit lights", len(bar))
	}
	for _, i := range bar {
		if iabs(i-24) > 4 && iabs(i-25) > 4 {
			t.Errorf("frame 0: lit light %d far from center", i)
		}
	}
	// the curtain fans out: lit count grows during the fan phase
	prev := len(bar)
	for f := 1; f < fanF; f++ {
		c := len(lit(f))
		if c < prev {
			t.Errorf("fan frame %d: lit count shrank (%d -> %d)", f, prev, c)
		}
		prev = c
	}
	// full curtain during drift: every light lit
	for i, p := range frames[fanF] {
		if p == bg {
			t.Errorf("frame %d light %d still dark at full curtain", fanF, i)
		}
	}
	// warm left, cool right during the drift
	var lr, lb, rr, rb int
	for f := fanF + 2; f < fanF+driftF-2; f += 6 {
		for i := 0; i <= 10; i++ {
			r, _, b := frames[f][i].rgb()
			lr += r
			lb += b
		}
		for i := 40; i < lights; i++ {
			r, _, b := frames[f][i].rgb()
			rr += r
			rb += b
		}
	}
	// glints at the fan front
	glint := 0
	for f := 0; f < fanF; f++ {
		for _, p := range frames[f] {
			_, g, _ := p.rgb()
			glint = max(glint, g)
		}
	}
	t.Logf("leftR=%d leftB=%d rightR=%d rightB=%d glint=%d", lr, lb, rr, rb, glint)
	if lr < lb+30 {
		t.Errorf("left side not warm: r sum %d vs b sum %d", lr, lb)
	}
	if rb < rr+30 {
		t.Errorf("right side not cool: b sum %d vs r sum %d", rb, rr)
	}
	if glint < 100 {
		t.Errorf("no glint at the fan front (max g channel %d)", glint)
	}
	// the pattern drifts: frames differ across the drift phase
	if slices.Equal(frames[fanF+2], frames[fanF+driftF-10]) {
		t.Errorf("stripe pattern did not drift")
	}
	// the curtain contracts during the fold and the beat is dark
	prev = len(lit(fanF + driftF))
	for f := fanF + driftF + 1; f < fanF+driftF+foldF; f++ {
		c := len(lit(f))
		if c > prev {
			t.Errorf("fold frame %d: lit count grew (%d -> %d)", f, prev, c)
		}
		prev = c
	}
	for f := fanF + driftF + foldF; f < total; f++ {
		for i, p := range frames[f] {
			if p != bg {
				t.Errorf("beat frame %d light %d not dark", f, i)
			}
		}
	}
}

// TestPlayPNG pins the generic image scroller: rows play top to bottom, one
// per frame, the image is box-sampled to lights wide, the loop is exact, and
// the seam fades to black.
func TestPlayPNG(t *testing.T) {
	// full-width image: row y is solid red 10+y*20
	const h = 10
	img := image.NewRGBA(image.Rect(0, 0, lights, h))
	for y := 0; y < h; y++ {
		for x := 0; x < lights; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(10 + y*20), A: 255})
		}
	}
	var frames [][]pixel
	n := 0
	for frame := range PlayPNG(img) {
		frames = append(frames, slices.Clone(frame))
		n++
		if n >= 2*h {
			break
		}
	}
	// the show loops exactly
	for i := 0; i < h; i++ {
		if !slices.Equal(frames[i], frames[i+h]) {
			t.Fatalf("frame %d differs between loops", i)
		}
	}
	// the seam fades to black at both ends
	for _, f := range []int{0, h - 1} {
		for i, p := range frames[f] {
			if p != 0 {
				t.Errorf("frame %d light %d not black at the seam: %x", f, i, p)
			}
		}
	}
	// rows play top to bottom at full brightness (fade = min(6, h/4) = 2)
	for _, tc := range []struct {
		f    int
		want uint8
	}{{2, 50}, {5, 110}, {7, 150}} {
		for i, p := range frames[tc.f] {
			if p != rgbw(float64(tc.want)/255, 0, 0) {
				t.Errorf("frame %d light %d = %x, want row color %d", tc.f, i, p, tc.want)
			}
		}
	}
	// the fade scales brightness: frame 1 is row 1 at env 0.5
	for i, p := range frames[1] {
		if p != rgbw(30.0/255*0.5, 0, 0) {
			t.Errorf("fade frame 1 light %d = %x, want half of row 1", i, p)
		}
	}

	// narrow image: 10 columns over 50 lights, so each light repeats column i/5
	narrow := image.NewRGBA(image.Rect(0, 0, 10, 3))
	for x := 0; x < 10; x++ {
		narrow.SetRGBA(x, 0, color.RGBA{R: uint8(20 * x), A: 255})
	}
	var nf [][]pixel
	n = 0
	for frame := range PlayPNG(narrow) {
		nf = append(nf, slices.Clone(frame))
		n++
		if n >= 3 {
			break
		}
	}
	for i, p := range nf[0] {
		want := rgbw(float64(20*(i/5))/255, 0, 0)
		if p != want {
			t.Errorf("narrow light %d = %x, want column %d color %x", i, p, i/5, want)
		}
	}

	// wide image: 100 columns box-averaged down; alternating columns average
	// to half brightness, a solid row stays full
	wide := image.NewRGBA(image.Rect(0, 0, 100, 2))
	for x := 0; x < 100; x++ {
		if x%2 == 0 {
			wide.SetRGBA(x, 0, color.RGBA{R: 255, A: 255})
		}
		wide.SetRGBA(x, 1, color.RGBA{R: 255, A: 255})
	}
	var wf [][]pixel
	n = 0
	for frame := range PlayPNG(wide) {
		wf = append(wf, slices.Clone(frame))
		n++
		if n >= 2 {
			break
		}
	}
	for i, p := range wf[0] {
		if p != rgbw(0.5, 0, 0) {
			t.Errorf("wide light %d = %x, want half-bright red", i, p)
		}
	}
	for i, p := range wf[1] {
		if p != rgbw(1, 0, 0) {
			t.Errorf("wide row 1 light %d = %x, want full red", i, p)
		}
	}
}

// TestFractal pins the Mandelbrot scroll: it loops exactly, fades to black at
// the seam, stays bright and warm, scrolls smoothly, and shows both bright
// bands and dim interior in the same row. Deterministic: no rand.
func TestFractal(t *testing.T) {
	const rows = 280 // mirrors Fractal's constants
	var frames [][]pixel
	n := 0
	for frame := range Fractal() {
		frames = append(frames, slices.Clone(frame))
		n++
		if n >= 2*rows {
			break
		}
	}
	// the show loops exactly
	for i := 0; i < rows; i++ {
		if !slices.Equal(frames[i], frames[i+rows]) {
			t.Fatalf("frame %d differs between loops", i)
		}
	}
	// the seam fades to black at both ends
	for _, f := range []int{0, rows - 1} {
		for i, p := range frames[f] {
			if p != 0 {
				t.Errorf("frame %d light %d not black at the seam", f, i)
			}
		}
	}
	// bright, warm, and smooth through the middle of the pass
	minMean := 1e9
	maxStep := 0
	var sumR, sumB, cnt int
	for f := 10; f < rows-10; f++ {
		mean := 0
		for i, p := range frames[f] {
			r, g, b := p.rgb()
			m := max(r, max(g, b))
			mean += m
			sumR += r
			sumB += b
			cnt++
			if f > 10 {
				pr, pg, pb := frames[f-1][i].rgb()
				maxStep = max(maxStep, iabs(m-max(pr, max(pg, pb))))
			}
		}
		minMean = math.Min(minMean, float64(mean)/float64(lights))
	}
	t.Logf("minRowMean=%.0f maxStep=%d meanR=%d meanB=%d", minMean, maxStep, sumR/cnt, sumB/cnt)
	if minMean < 100 {
		t.Errorf("too dark: dimmest mid-pass row averages %.0f/255", minMean)
	}
	if maxStep > 150 {
		t.Errorf("scroll too choppy: max adjacent step %d/255", maxStep)
	}
	if sumR < 3*sumB {
		t.Errorf("not warm: mean r %d vs mean b %d", sumR/cnt, sumB/cnt)
	}
	// structure: bright bands and dim interior in the same row
	lo, hi := 255, 0
	for _, p := range frames[rows/2] {
		r, g, b := p.rgb()
		m := max(r, max(g, b))
		lo = min(lo, m)
		hi = max(hi, m)
	}
	t.Logf("mid row %d: min=%d max=%d", rows/2, lo, hi)
	if hi < 200 || lo > 150 {
		t.Errorf("mid row lacks contrast: min %d max %d", lo, hi)
	}
	// the scroll advances
	if slices.Equal(frames[50], frames[150]) {
		t.Errorf("frames 50 and 150 identical; scroll not advancing")
	}
}
