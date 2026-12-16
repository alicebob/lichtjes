package main

import (
	"fmt"
	"iter"
	"log"
	"net"
	"os"
	"time"
)

var (
	dest     = "192.168.2.5"
	port     = 5568
	lights   = 50
	universe = 1
)

func main() {
	fmt.Print("hi\n")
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

	s := newStream(universe)
	for frame := range RGB() {
		s.Sequence++
		fmt.Printf("ping\n")
		if _, err := c.Write(s.Frame(frame)); err != nil {
			log.Printf("write: %s", err)
		}
		time.Sleep(500 * time.Millisecond)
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
				fmt.Printf("c: %032b\n", c)
				flush(frame, c)
				if !yield(frame) {
					return
				}
			}
		}
	}
}
