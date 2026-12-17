package main

import (
	"fmt"
	"io"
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

func (p pixel) rgb() (r, g, b int) {
	w := int(byte(p))
	r = min(255, int(byte(p>>24))+w)
	g = min(255, int(byte(p>>16))+w)
	b = min(255, int(byte(p>>8))+w)
	return
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
