package main

import "math"

func RGB() show {
	frame := make([]pixel, lights)
	return func(yield func([]pixel) bool) {
		for {
			for _, c := range []pixel{red, green, blue} {
				flush(frame, c)
				if !yield(frame) {
					return
				}
			}
		}
	}
}

// Rainbow is RainbowWaves centered on the middle of the strip.
func Rainbow() show { return RainbowWaves(lights / 2) }

const waveCenter = 40

// Waves is RainbowWaves with a fixed center point.
func Waves() show { return RainbowWaves(waveCenter) }

// RainbowWaves is like Rainbow, but the two rainbows meet at light n (the
// high point of the string) and each half is scaled to fit a full rainbow.
func RainbowWaves(n int) show {
	frame := make([]pixel, lights)
	n = min(max(n, 1), lights-2)
	return func(yield func([]pixel) bool) {
		phase := 0.0
		for {
			for i := range frame {
				var t float64 // 0..1 across this light's half
				if i < n {
					t = float64(i) / float64(n)
				} else {
					t = float64(lights-1-i) / float64(lights-1-n)
				}
				frame[i] = hsv(t*360+phase, 1, 1)
			}
			if !yield(frame) {
				return
			}
			phase = math.Mod(phase+360/float64(lights), 360)
		}
	}
}

// hsv converts a color in HSV (h in degrees, s and v in [0,1]) to a pixel.
func hsv(h, s, v float64) pixel {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return pixel(rgb8(r+m)<<24 | rgb8(g+m)<<16 | rgb8(b+m)<<8)
}

func rgb8(f float64) uint32 {
	return uint32(f*255 + 0.5)
}
