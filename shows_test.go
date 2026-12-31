package main

import (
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
