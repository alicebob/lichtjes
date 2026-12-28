package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"strings"
)

const (
	hideCursor = "\x1b[?25l"
	showCursor = "\x1b[?25h"
)

// draw renders a frame as a single line: every pixel a char.
func draw(w io.Writer, frame []pixel) {
	var b strings.Builder
	b.WriteString("\r\x1b[2K") // carriage return + erase line, so no previous frame remains
	for _, p := range frame {
		r, g, bl := p.rgb()
		fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀", r, g, bl, r, g, bl)
	}
	b.WriteString("\x1b[0m")
	w.Write([]byte(b.String()))
}

// rgb returns the pixel as screen bytes. Channels add as light on the strip,
// not as bytes, so each channel is decoded to light, summed with the white
// channel, and re-encoded for the screen.
func (p pixel) rgb() (r, g, b int) {
	decode := func(shift uint) float64 {
		return math.Pow(float64(byte(p>>shift))/255, screenGamma)
	}
	encode := func(l float64) int {
		return int(math.Pow(min(1, max(0, l)), 1/screenGamma)*255 + 0.5)
	}
	w := decode(0)
	return encode(decode(24) + w), encode(decode(16) + w), encode(decode(8) + w)
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
