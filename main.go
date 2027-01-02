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
	show iter.Seq[[]pixel]
)

var (
	dest     = "192.168.2.5"
	port     = 5568
	lights   = 50
	universe = 1
	fps      float64 // < 1.0 is fine

	prog = map[string]func() show{
		"rgb":       RGB,
		"rainbow":   Rainbow,
		"waves":     Waves,
		"plasma":    Plasma,
		"lava":      Lava,
		"raindrops": Raindrops,
		"downhill":  Downhill,
		"splash":    Splash,
		"cycle":     Cycle,
		"wash":      Wash,
		"twinkle":   Twinkle,
		"candle":    Candle,
		"sky":       Sky,
		"xmas":      Xmas,
		"inchworm":  Inchworm,
		"noise":     Noise,
		"netflix":   Netflix,
		"quicksort": Quicksort,
		"fractal":   Fractal,
	}

	flagFPS  = flag.Float64("fps", 1, "Frames per second")
	flagNOOP = flag.Bool("demo", false, "if true, don't send actual packets")
)

func main() {
	flag.Parse()
	fps = *flagFPS

	var program show
	switch flag.NArg() {
	case 0:
		program = RGB()
	case 1:
		p := flag.Arg(0)
		pr, ok := prog[p]
		if !ok {
			fmt.Printf("invalid program: %s\n", p)
			os.Exit(2)
		}
		program = pr()
	default:
		flag.Usage()
		os.Exit(1)
	}

	if *flagNOOP {
		fmt.Printf("server: not connecting\n")
	} else {
		fmt.Printf("server: %s:%d\n", dest, port)
	}
	fmt.Printf("lights: %d\n", lights)
	fmt.Printf("fps   : %.2f\n", fps)
	fmt.Printf("\n")

	var c net.Conn
	if !*flagNOOP {
		ip := net.ParseIP(dest)
		if ip == nil {
			log.Printf("invalid IP: %s", dest)
			os.Exit(2)
		}
		addr := &net.UDPAddr{IP: ip, Port: port}
		c_, err := net.DialUDP("udp4", nil, addr)
		if err != nil {
			log.Printf("dial error: %s", err)
			os.Exit(3)
		}
		defer c_.Close()
		c = c_
	}

	termOn := isTerminal(os.Stdout)
	if termOn {
		fmt.Fprint(os.Stdout, hideCursor)
		defer fmt.Fprint(os.Stdout, showCursor)
	}
	tick := time.Duration(float64(time.Second) / fps)
	s := newStream(universe)
	for frame := range program {
		s.Sequence++
		if c != nil {
			if _, err := c.Write(s.Frame(frame)); err != nil {
				log.Printf("write: %s", err)
			}
		}
		if termOn {
			draw(os.Stdout, frame)
		}
		time.Sleep(tick)
	}
}

func flush(u []pixel, c pixel) {
	for i := range u {
		u[i] = c
	}
}
