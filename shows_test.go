package main

import (
	"math"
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
