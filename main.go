package main

import (
	"flag"
	"fmt"
	"iter"
	"log"
	"net"
	"os"
	"time"
)

type (
	pixelGen func() iter.Seq[[]pixel]
)

var (
	dest     = "192.168.2.5"
	port     = 5568
	lights   = 50
	universe = 1
	fps      = float32(1) // 0.1 is fine

	prog = map[string]pixelGen{
		"rgb":     RGB,
		"rainbow": Rainbow,
	}
)

func main() {
	flag.Parse()
	var program pixelGen
	switch flag.NArg() {
	case 0:
		program = RGB
	case 1:
		p := flag.Arg(0)
		pr, ok := prog[p]
		if !ok {
			fmt.Printf("invalid program: %s\n", p)
			os.Exit(2)
		}
		program = pr
	}

	fmt.Printf("server: %s:%d\n", dest, port)
	fmt.Printf("lights: %d\n", lights)
	fmt.Printf("fps   : %.2f\n", fps)
	fmt.Printf("\n")

	ip := net.ParseIP(dest)
	if ip == nil {
		log.Fatalf("invalid IP: %s", dest)
		os.Exit(2)
	}
	addr := &net.UDPAddr{IP: ip, Port: port}
	c, err := net.DialUDP("udp4", nil, addr)
	if err != nil {
		log.Fatalf("dial error: %s", err)
		os.Exit(3)
	}
	defer c.Close()

	tick := time.Second * time.Duration(1.0/fps)
	s := newStream(universe)
	for frame := range program() {
		s.Sequence++
		if _, err := c.Write(s.Frame(frame)); err != nil {
			log.Printf("write: %s", err)
		}
		time.Sleep(tick)
	}
}

func flush(u []pixel, c pixel) {
	for i := range u {
		u[i] = c
	}
}

func RGB() iter.Seq[[]pixel] {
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

var Rainbow = RGB
