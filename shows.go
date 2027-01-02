package main

import (
	"math"
	"math/rand"
)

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

const waveCenter = 33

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

// Plasma morphs slowly through shifting waves of color.
func Plasma() show {
	frame := make([]pixel, lights)
	return func(yield func([]pixel) bool) {
		t := 0.0
		for {
			for i := range frame {
				x := float64(i)
				v := math.Sin(x*0.30+t) + math.Sin(x*0.13-t*0.7) + math.Sin((x+t)*0.21)
				frame[i] = hsv(t*10+v*50, 0.8, 0.95)
			}
			if !yield(frame) {
				return
			}
			t += 0.15
		}
	}
}

// Lava drifts a few soft glowing blobs back and forth along the string.
func Lava() show {
	frame := make([]pixel, lights)
	L := float64(lights)
	type blob struct {
		off, speed, hue, width float64
	}
	blobs := []blob{
		{5, 0.25, 20, 6},    // orange
		{22, -0.18, 330, 8}, // rose
		{40, 0.12, 260, 5},  // violet
		{12, -0.3, 180, 4},  // teal
	}
	return func(yield func([]pixel) bool) {
		t := 0.0
		for {
			for i := range frame {
				var r, g, b float64
				for _, bl := range blobs {
					q := math.Mod(t*bl.speed+bl.off, 2*L)
					if q < 0 {
						q += 2 * L
					}
					if q > L {
						q = 2*L - q // bounce off the end
					}
					d := float64(i) - q
					w := math.Exp(-d * d / (2 * bl.width * bl.width))
					br, bg, bb := hsvRGB(bl.hue+t*2, 0.9, 1)
					r += w * br
					g += w * bg
					b += w * bb
				}
				frame[i] = rgbw(r, g, b)
			}
			if !yield(frame) {
				return
			}
			t++
		}
	}
}

// Raindrops spawns drops at random positions that slide along the string
// with a fading trail, in cold blue-white.
func Raindrops() show {
	frame := make([]pixel, lights)
	glow := make([]float64, lights) // persistent, decays each frame
	type drop struct {
		x, v float64
	}
	var drops []drop
	return func(yield func([]pixel) bool) {
		for {
			for i := range glow {
				glow[i] *= 0.8
			}
			if rand.Float64() < 0.5 {
				v := 1 + rand.Float64()*2
				if rand.Intn(2) == 0 {
					v = -v
				}
				drops = append(drops, drop{x: rand.Float64() * float64(lights), v: v})
			}
			alive := drops[:0]
			for _, d := range drops {
				d.x += d.v
				if d.x < 0 || d.x >= float64(lights) {
					continue // fell off the end
				}
				glow[int(d.x)] += 1.2
				alive = append(alive, d)
			}
			drops = alive
			for i := range frame {
				g := glow[i]
				frame[i] = rgbw(0.4*g, 0.7*g, 1.0*g)
			}
			if !yield(frame) {
				return
			}
		}
	}
}

// Downhill is like Raindrops, but drops spawn at the high point of the
// string and run downhill along both halves, like water off a draped line.
func Downhill() show {
	frame := make([]pixel, lights)
	glow := make([]float64, lights) // persistent, decays each frame
	type drop struct {
		x, v float64 // signed distance from the high point; v points away from it
	}
	var drops []drop
	return func(yield func([]pixel) bool) {
		n := 0
		for {
			for i := range glow {
				glow[i] *= 0.85
			}
			n++
			if n%7 == 0 { // exactly one drop every 7 frames
				v := 0.3 + rand.Float64()*0.7 // 0.3..1 light/frame: varied speed, still no gaps
				if rand.Float64() < float64(waveCenter)/float64(lights-1) {
					v = -v // the long half gets drops more often, so both sides stay equally busy
				}
				drops = append(drops, drop{x: (rand.Float64() - 0.5) * 2, v: v})
			}
			alive := drops[:0]
			for _, d := range drops {
				d.x += d.v
				if d.x < -float64(waveCenter) || d.x > float64(lights-1-waveCenter) {
					continue // ran off the low end
				}
				// sub-pixel: spread the drop over the two neighboring lights
				fl := math.Floor(d.x)
				f := d.x - fl
				i := waveCenter + int(fl)
				if i >= 0 && i < lights {
					glow[i] += 1.2 * (1 - f)
				}
				if i+1 >= 0 && i+1 < lights {
					glow[i+1] += 1.2 * f
				}
				alive = append(alive, d)
			}
			drops = alive
			for i := range frame {
				g := glow[i]
				frame[i] = rgbw(0.4*g, 0.7*g, 1.0*g)
			}
			if !yield(frame) {
				return
			}
		}
	}
}

// splashPalette holds the RGB colors a splash can take.
var splashPalette = [][3]float64{
	{1, 0.1, 0.1}, // red
	{1, 0.5, 0},   // orange
	{1, 1, 0},     // yellow
	{0.2, 1, 0.2}, // green
	{0, 1, 1},     // cyan
	{0.3, 0.3, 1}, // blue
	{1, 0, 1},     // magenta
}

// Splash keeps the bar white and occasionally splashes a colored bulb
// that expands while fading out, like a raindrop hitting pavement.
func Splash() show {
	frame := make([]pixel, lights)
	type splash struct {
		c, sigma, a float64
		col         [3]float64
	}
	var splashes []splash
	return func(yield func([]pixel) bool) {
		for {
			if rand.Float64() < 0.25 {
				splashes = append(splashes, splash{
					c:     rand.Float64() * float64(lights),
					sigma: 1,
					a:     1,
					col:   splashPalette[rand.Intn(len(splashPalette))],
				})
			}
			alive := splashes[:0]
			for _, s := range splashes {
				s.sigma += 0.4 // expand
				s.a *= 0.90    // fade
				if s.a > 0.02 {
					alive = append(alive, s)
				}
			}
			splashes = alive
			for i := range frame {
				var w, r, g, b float64
				for _, s := range splashes {
					d := float64(i) - s.c
					x := s.a * math.Exp(-d*d/(2*s.sigma*s.sigma))
					w += x
					r += x * s.col[0]
					g += x * s.col[1]
					b += x * s.col[2]
				}
				if w > 0 {
					r, g, b = r/w, g/w, b/w // average hue where splashes overlap
				}
				w = min(w, 1)
				// splash color at intensity w over a white background
				frame[i] = rgbw(w*r+1-w, w*g+1-w, w*b+1-w)
			}
			if !yield(frame) {
				return
			}
		}
	}
}

// Cycle slowly rotates the whole string through the full spectrum, every
// light the same color.
func Cycle() show {
	frame := make([]pixel, lights)
	return func(yield func([]pixel) bool) {
		phase := 0.0
		for {
			flush(frame, hsv(phase, 1, 1))
			if !yield(frame) {
				return
			}
			phase = math.Mod(phase+2, 360)
		}
	}
}

// Wash is like Cycle, but each new color comes from the bottom: it rises
// from the low ends of the draped string and washes up over both halves
// towards the high point, like liquid filling up, instead of all lights
// changing color at once.
func Wash() show {
	frame := make([]pixel, lights)
	// height of each light, normalized per half: 0 at the low ends, 1 at the high point
	height := make([]float64, lights)
	for i := range height {
		if i < waveCenter {
			height[i] = float64(i) / float64(waveCenter)
		} else {
			height[i] = float64(lights-1-i) / float64(lights-1-waveCenter)
		}
	}
	const (
		step = 30.0  // hue difference between washes: 12 washes per full rotation
		edge = 0.25  // width of the soft leading edge, in normalized height
		rise = 0.025 // how fast the wash rises per frame
	)
	return func(yield func([]pixel) bool) {
		base := 0.0  // hue of the last completed wash
		front := 0.0 // how high the new color has risen
		for {
			for i := range frame {
				// mix runs from 0 (still the old color) to 1 (fully washed over);
				// interpolate in hue, so the leading edge stays saturated
				m := min(1, max(0, (front-height[i])/edge))
				frame[i] = hsv(base+step*m, 1, 1)
			}
			if !yield(frame) {
				return
			}
			front += rise
			if front > 1+edge { // whole string washed over: start the next color
				front = 0
				base = math.Mod(base+step, 360)
			}
		}
	}
}

// Twinkle lights up random bulbs like stars and lets them fade out again.
func Twinkle() show {
	frame := make([]pixel, lights)
	glow := make([]float64, lights)
	hue := make([]float64, lights)
	for i := range hue {
		hue[i] = rand.Float64() * 360
	}
	return func(yield func([]pixel) bool) {
		for {
			for i := range glow {
				glow[i] *= 0.8
				if glow[i] < 0.05 && rand.Float64() < 0.1 {
					glow[i] = 1
					hue[i] = rand.Float64() * 360
				}
				frame[i] = hsv(hue[i], 0.3, glow[i]) // low saturation: whitish stars
			}
			if !yield(frame) {
				return
			}
		}
	}
}

// Candle is a warm bright yellow, like fairy lights on a winter evening.
// Every bulb has its own slight tint and breathes on its own slow cycle,
// and now and then one twinkles: it flashes to full white and eases back
// to the baseline yellow.
func Candle() show {
	frame := make([]pixel, lights)
	glow := make([]float64, lights) // twinkle blend: 1 is full white, 0 is the baseline; decays each frame
	phase := make([]float64, lights)
	tint := make([]float64, lights) // per-bulb warmth: 0 is warm yellow, 1 is light yellow
	for i := range frame {
		phase[i] = rand.Float64() * 2 * math.Pi
		tint[i] = rand.Float64()
	}
	return func(yield func([]pixel) bool) {
		t := 0.0
		for {
			for i := range frame {
				glow[i] *= 0.85
				if glow[i] < 0.02 && rand.Float64() < 0.002 {
					glow[i] = 1
				}
				// each bulb breathes on its own slow cycle, so the string
				// shimmers instead of pulsing in unison
				v := 0.9 + 0.05*math.Sin(t+phase[i])
				// warm yellow, every bulb slightly its own tint; a twinkle
				// flashes the bulb to full white and eases back as glow decays
				frame[i] = flash(rgbw(v, v*(0.78+0.1*tint[i]), v*(0.15+0.1*tint[i])), glow[i])
			}
			if !yield(frame) {
				return
			}
			t += 0.03
		}
	}
}

// Sky is a van Gogh starry night: a dark blue string where yellow stars
// twinkle in place, each about 6 lights wide with softly fading edges, so
// the lights under a star first glow faintly, brighten, and fade again as
// the star passes through the line.
func Sky() show {
	frame := make([]pixel, lights)
	type star struct {
		x, age, ttl float64 // position along the string, age, total life
	}
	var stars []star
	return func(yield func([]pixel) bool) {
		t := 0.0
		for {
			if rand.Float64() < 0.3 {
				// a star crosses the line in about 6 frames (t grows 0.1/frame)
				stars = append(stars, star{x: rand.Float64() * float64(lights), ttl: 0.5 + rand.Float64()*0.3})
			}
			alive := stars[:0]
			for _, s := range stars {
				s.age += 0.1
				if s.age < s.ttl {
					alive = append(alive, s)
				}
			}
			stars = alive
			for i := range frame {
				// dark blue sky with a slow swirl
				h := 225 + 15*math.Sin(t*0.1+float64(i)*0.35)
				v := 0.22 + 0.05*math.Sin(t*0.23+float64(i)*0.8)
				r, g, b := hsvRGB(h, 0.85, v)
				var w float64
				for _, s := range stars {
					d := float64(i) - s.x
					a := math.Sin(math.Pi * s.age / s.ttl) // smooth rise and fall
					sigma := 1.5 * a                       // round: narrow when faint, ~7 lights wide at the peak
					// max, not sum: overlapping stars must not blow out to white
					w = max(w, a*math.Exp(-d*d/(2*sigma*sigma)))
				}
				r += w
				g += w // pure yellow at the peak: no blue, so the white LED stays off
				frame[i] = rgbw(r, g, b)
			}
			if !yield(frame) {
				return
			}
			t += 0.1
		}
	}
}

// Xmas is a Christmas string: the bulbs around the high point are fixed
// yellow like a star on top of a tree, the rest are full red or green;
// every now and then one fades to black and comes back as a random color.
func Xmas() show {
	frame := make([]pixel, lights)
	type bulb struct {
		red  bool
		b, t float64 // brightness, target brightness
	}
	bulbs := make([]bulb, lights)
	for i := range bulbs {
		bulbs[i] = bulb{red: rand.Intn(2) == 0, b: 1, t: 1}
	}
	return func(yield func([]pixel) bool) {
		for {
			for i := range frame {
				if math.Abs(float64(i-waveCenter)) <= 1 {
					frame[i] = yellow // fixed yellow, like a star on top
					continue
				}
				bl := &bulbs[i]
				switch {
				case bl.b <= 0:
					bl.red = rand.Intn(2) == 0 // come back as a random color
					bl.t = 1
				case bl.b >= 1 && rand.Float64() < 0.005:
					bl.t = 0 // fade to black
				}
				if bl.b < bl.t {
					bl.b = min(bl.t, bl.b+0.06)
				} else {
					bl.b = max(bl.t, bl.b-0.06)
				}
				if bl.red {
					frame[i] = rgbw(bl.b, 0, 0)
				} else {
					frame[i] = rgbw(0, bl.b, 0)
				}
			}
			if !yield(frame) {
				return
			}
		}
	}
}

// Inchworm is a Christmas inchworm: a red body with yellow legs in the blbb
// pattern crawls over a dim green string. It inches forward in surges: the
// front leg reaches out and the body stretches, then each leg behind it
// catches up in turn, so the stretch ripples back to the tail. It enters
// from one side, exits the other, and returns from the opposite side.
func Inchworm() show {
	frame := make([]pixel, lights)
	const (
		legGap      = 4.0 // lights between legs: the blbb pattern
		legCount    = 3
		stepFrames  = 12  // frames per leg step
		pauseFrames = 25  // green beat between passes
		edge        = 0.7 // soft fade just outside the body ends, in lights
	)
	bg := rgbw(0, 0.3, 0)
	legs := make([]float64, legCount)
	dir := 1 // +1 crawls left to right, -1 right to left
	step := legCount - 1
	from := 0.0 // stepping leg's position when its step started
	stepT := 0  // frames into the current step
	pause := 0
	reset := func() {
		for k := range legs {
			legs[k] = -3 - float64(legCount-1-k)*legGap
		}
		step = legCount - 1
		from = legs[step]
		stepT = 0
	}
	reset()
	return func(yield func([]pixel) bool) {
		for {
			if pause > 0 {
				pause--
				flush(frame, bg)
				if !yield(frame) {
					return
				}
				continue
			}
			// the stepping leg surges forward by legGap, easing in and out
			stepT++
			p := min(1, float64(stepT)/float64(stepFrames))
			legs[step] = from + legGap*p*p*(3-2*p)
			if stepT >= stepFrames {
				step = (step + legCount - 1) % legCount // next leg behind, wrapping to the front
				from = legs[step]
				stepT = 0
			}
			if legs[0]-1 > float64(lights-1) { // whole body off the far end
				dir = -dir
				pause = pauseFrames
				reset()
			}
			tail := legs[0] - 1
			head := legs[legCount-1] + 1
			for i := range frame {
				x := float64(i)
				if dir < 0 {
					x = float64(lights - 1 - i)
				}
				r, g, b := 0.0, 0.3, 0.0 // green background
				if cov := min(1, max(0, min(x-tail+edge, head+edge-x)/edge)); cov > 0 {
					r += (1 - r) * cov // red body
					g += (0 - g) * cov
					b += (0 - b) * cov
				}
				for _, legPos := range legs {
					d := x - legPos
					if d < 0 {
						d = -d
					}
					if d < 1 {
						leg := 1 - d // yellow leg, shared between two lights when between them
						r += (1 - r) * leg
						g += (1 - g) * leg
						b += (0 - b) * leg
					}
				}
				frame[i] = rgbw(r, g, b)
			}
			if !yield(frame) {
				return
			}
		}
	}
}

// Noise fills the string with totally random bright colors, then keeps
// picking random lights and fading them to new random colors. Fades travel
// the short way around the hue wheel and never dip below the brightness
// floor, so nothing goes dark or muddy. Tuned for 5 fps.
func Noise() show {
	frame := make([]pixel, lights)
	const (
		fadeFrames = 10.0 // frames per color fade; 2s at 5 fps
		eventP     = 0.35 // chance per frame of starting a new fade
		minV       = 0.65 // brightness floor: nothing too dark
		minS       = 0.6  // saturation floor: colors stay vivid
		minHueGap  = 30.0 // a new color must differ at least this much in hue
	)
	type color struct{ h, s, v float64 }
	type fade struct {
		from, to color
		t        float64
		active   bool
	}
	randomColor := func() color {
		return color{
			h: rand.Float64() * 360,
			s: minS + rand.Float64()*(1-minS),
			v: minV + rand.Float64()*(1-minV),
		}
	}
	hueGap := func(a, b float64) float64 {
		d := math.Mod(b-a+540, 360) - 180
		if d < 0 {
			d = -d
		}
		return d
	}
	lerp := func(a, b color, t float64) color {
		return color{
			h: a.h + (math.Mod(b.h-a.h+540, 360)-180)*t,
			s: a.s + (b.s-a.s)*t,
			v: a.v + (b.v-a.v)*t,
		}
	}
	cur := make([]color, lights)
	fades := make([]fade, lights)
	for i := range cur {
		cur[i] = randomColor()
	}
	return func(yield func([]pixel) bool) {
		for {
			// advance active fades
			for i := range cur {
				f := &fades[i]
				if !f.active {
					continue
				}
				f.t += 1 / fadeFrames
				if f.t >= 1 {
					cur[i] = f.to
					f.active = false
				} else {
					t := f.t * f.t * (3 - 2*f.t) // smoothstep
					cur[i] = lerp(f.from, f.to, t)
				}
			}
			// start a new fade on a random light that isn't already fading
			if rand.Float64() < eventP {
				i := rand.Intn(lights)
				if !fades[i].active {
					to := randomColor()
					for tries := 0; tries < 5 && hueGap(cur[i].h, to.h) < minHueGap; tries++ {
						to = randomColor()
					}
					fades[i] = fade{from: cur[i], to: to, active: true}
				}
			}
			for i := range frame {
				frame[i] = hsv(cur[i].h, cur[i].s, cur[i].v)
			}
			if !yield(frame) {
				return
			}
		}
	}
}

// Netflix evokes the light-stripe curtain from the ident: each light is one
// vertical stripe, colored in the reference's warm-to-cool gradient (cream and
// magenta between the warm and cool ends, not a plain rainbow). The curtain
// fans out from a central bar, drifts along the string, and contracts again.
// Tuned for 5 fps.
func Netflix() show {
	frame := make([]pixel, lights)
	const (
		fanF   = 10  // frames to fan the curtain out from the center bar
		driftF = 40  // frames the full curtain drifts
		foldF  = 10  // frames to contract back to the bar
		beatF  = 5   // dark frames between loops
		driftA = 6.0 // how far the stripe pattern slides, in lights
	)
	total := fanF + driftF + foldF + beatF
	bg := rgbw(0.02, 0.02, 0.02)
	center := float64(lights-1) / 2

	// gradient anchors approximating the reference curtain, left to right:
	// warm reds and golds, a cream/white zone, then pink, magenta, purple,
	// blue, cyan, and a teal hint at the far end -- not a plain rainbow.
	anchors := [][4]float64{
		{0.00, 0.30, 0.02, 0.02},
		{0.08, 0.90, 0.05, 0.04},
		{0.16, 1.00, 0.20, 0.03},
		{0.24, 1.00, 0.45, 0.05},
		{0.32, 1.00, 0.75, 0.15},
		{0.40, 1.00, 0.95, 0.75},
		{0.46, 1.00, 0.90, 0.85},
		{0.52, 1.00, 0.45, 0.60},
		{0.58, 0.90, 0.10, 0.60},
		{0.64, 0.55, 0.10, 0.80},
		{0.70, 0.25, 0.15, 0.95},
		{0.76, 0.08, 0.25, 1.00},
		{0.82, 0.05, 0.15, 0.85},
		{0.88, 0.10, 0.55, 1.00},
		{0.94, 0.10, 0.85, 1.00},
		{1.00, 0.15, 0.90, 0.70},
	}
	gradient := func(x float64) (float64, float64, float64) {
		x = min(1, max(0, x))
		for j := 1; j < len(anchors); j++ {
			if x <= anchors[j][0] {
				a, b := anchors[j-1], anchors[j]
				t := (x - a[0]) / (b[0] - a[0])
				return a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t, a[3] + (b[3]-a[3])*t
			}
		}
		l := anchors[len(anchors)-1]
		return l[1], l[2], l[3]
	}
	fract := func(x float64) float64 { return x - math.Floor(x) }
	// stripe returns the color of pattern stripe j: the gradient plus a
	// deterministic per-stripe brightness jitter so neighbors differ.
	stripe := func(j float64) (float64, float64, float64) {
		r, g, b := gradient(j / float64(lights-1))
		jitter := 0.8 + 0.4*fract(math.Sin(j*12.9898)*43758.5453)
		return r * jitter, g * jitter, b * jitter
	}
	// patternColor samples the stripe pattern at fractional position s,
	// blending neighboring stripes so the pattern slides smoothly.
	patternColor := func(s float64) (float64, float64, float64) {
		j := math.Floor(s)
		fr := s - j
		r0, g0, b0 := stripe(j)
		r1, g1, b1 := stripe(j + 1)
		return r0 + (r1-r0)*fr, g0 + (g1-g0)*fr, b0 + (b1-b0)*fr
	}
	t := 0
	return func(yield func([]pixel) bool) {
		for {
			if t >= fanF+driftF+foldF {
				flush(frame, bg) // dark beat between loops
				if !yield(frame) {
					return
				}
				t = (t + 1) % total
				continue
			}
			// the stripe pattern sways along the string, one sine per loop
			drift := driftA * math.Sin(2*math.Pi*float64(t)/float64(total))
			// lit window around the center: fans out, holds, contracts
			halfW := float64(lights) / 2
			glint := 0.0
			switch {
			case t < fanF:
				p := float64(t) / float64(fanF)
				halfW = 1 + (float64(lights)/2-1)*p*p*(3-2*p)
				glint = 1
			case t < fanF+driftF:
				// full curtain
			default:
				p := float64(t-fanF-driftF) / float64(foldF)
				halfW = 1 + (float64(lights)/2-1)*(1-p*p*(3-2*p))
				glint = 1
			}
			for i := range frame {
				edge := math.Abs(float64(i)-center) - halfW
				if edge > 1.5 {
					frame[i] = bg
					continue
				}
				win := 1.0
				if edge > 0 {
					win = 1 - edge/1.5 // soft fade at the window edge
				}
				r, g, b := patternColor(float64(i) - drift)
				// slow brightness wave traveling along the stripes
				sh := 1 + 0.25*math.Sin(4*math.Pi*float64(t)/float64(total)-float64(i)*0.35)
				r *= sh * win
				g *= sh * win
				b *= sh * win
				if glint > 0 { // bright glint at the fan/fold front edge
					e := edge / 1.2
					gl := glint * 0.9 * math.Exp(-e*e)
					r += (1 - r) * gl
					g += (0.85 - g) * gl
					b += (0.85 - b) * gl
				}
				frame[i] = rgbw(r, g, b)
			}
			if !yield(frame) {
				return
			}
			t = (t + 1) % total
		}
	}
}

// Quicksort visualizes Lomuto partition on a shuffled rainbow. Each value
// is a rainbow position; sorting the values puts the colors back in order.
// Colors stay at a steady brightness and swaps crossfade, so the show does
// not strobe as the algorithm runs.
func Quicksort() show {
	frame := make([]pixel, lights)
	values := make([]int, lights)
	return func(yield func([]pixel) bool) {
		const fadeFrames = 4

		// draw renders a transition from from to the current values. Hue
		// interpolation takes the short way around the color wheel.
		draw := func(from []int, t float64) bool {
			for k, value := range values {
				h := float64(value) * 360 / float64(lights)
				if t < 1 {
					fromHue := float64(from[k]) * 360 / float64(lights)
					h = fromHue + (math.Mod(h-fromHue+540, 360)-180)*t
				}
				frame[k] = hsv(h, 0.8, 0.9)
			}
			return yield(frame)
		}
		transition := func(from []int) bool {
			for step := 1; step <= fadeFrames; step++ {
				if !draw(from, float64(step)/float64(fadeFrames)) {
					return false
				}
			}
			return true
		}
		swap := func(i, j int) bool {
			if i == j {
				return true
			}
			from := append([]int(nil), values...)
			values[i], values[j] = values[j], values[i]
			return transition(from)
		}

		var quickSort func(lo, hi int) bool
		quickSort = func(lo, hi int) bool {
			if lo >= hi {
				return true
			}
			pivot := values[hi]
			i := lo
			for j := lo; j < hi; j++ {
				if values[j] < pivot {
					if !swap(i, j) {
						return false
					}
					i++
				}
			}
			if !swap(i, hi) {
				return false
			}
			return quickSort(lo, i-1) && quickSort(i+1, hi)
		}

		for i := range values {
			values[i] = i
		}
		for {
			for n := 0; n < 8; n++ { // rest on the sorted rainbow
				if !draw(values, 1) {
					return
				}
			}
			from := append([]int(nil), values...)
			rand.Shuffle(lights, func(i, j int) {
				values[i], values[j] = values[j], values[i]
			})
			if !transition(from) || !quickSort(0, lights-1) {
				return
			}
		}
	}
}

// hsv converts a color in HSV (h in degrees, s and v in [0,1]) to a pixel.
func hsv(h, s, v float64) pixel {
	r, g, b := hsvRGB(h, s, v)
	return pixel(rgb8(r)<<24 | rgb8(g)<<16 | rgb8(b)<<8)
}

// hsvRGB converts a color in HSV (h in degrees, s and v in [0,1]) to RGB, each in [0,1].
func hsvRGB(h, s, v float64) (r, g, b float64) {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c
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
	return r + m, g + m, b + m
}

func rgb8(f float64) uint32 {
	return uint32(min(1, max(0, f))*255 + 0.5)
}

// rgbw packs screen-space RGB floats into a pixel, moving the common part of
// the channels into the white channel (standard RGB->RGBW conversion), so
// bright mixes glow via the white LED instead of clipping RGB to white.
//
// Channels add as light on the strip, not as bytes, so the split must happen
// in light space: decode, split, and pack back encoded. The per-channel gamma
// in Frame then decodes to exactly f^screenGamma of light per channel,
// matching the terminal preview.
func rgbw(r, g, b float64) pixel {
	r = min(1, max(0, r))
	g = min(1, max(0, g))
	b = min(1, max(0, b))
	lr, lg, lb := math.Pow(r, screenGamma), math.Pow(g, screenGamma), math.Pow(b, screenGamma)
	w := min(lr, lg, lb)
	enc := func(l float64) float64 { return math.Pow(l, 1/screenGamma) }
	return pixel(rgb8(enc(lr-w))<<24 | rgb8(enc(lg-w))<<16 | rgb8(enc(lb-w))<<8 | rgb8(enc(w)))
}

// flash blends a pixel toward full white — every LED at maximum — by t in
// light space, so the blend looks linear to the eye. At t=1 all four
// channels are 255: brighter than any screen color, so the terminal preview
// clips it to white.
func flash(p pixel, t float64) pixel {
	if t <= 0 {
		return p
	}
	dec := func(ch byte) float64 { return math.Pow(float64(ch)/255, screenGamma) }
	enc := func(l float64) uint32 { return rgb8(math.Pow(min(1, l), 1/screenGamma)) }
	r := dec(byte(p >> 24))
	g := dec(byte(p >> 16))
	b := dec(byte(p >> 8))
	w := dec(byte(p))
	r += (1 - r) * t
	g += (1 - g) * t
	b += (1 - b) * t
	w += (1 - w) * t
	return pixel(enc(r)<<24 | enc(g)<<16 | enc(b)<<8 | enc(w))
}
