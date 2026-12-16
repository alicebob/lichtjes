package main

import (
	"fmt"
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

	rgbw := make([]byte, lights*4)
	for {
		fmt.Printf("pling\n")
		for i := range lights {
			set(rgbw, i, 255, 0, 0, 0)
		}
		s.Sequence++
		if _, err := c.Write(s.Encode(rgbw)); err != nil {
			log.Printf("write: %s", err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func set(u []byte, i int, r, g, b, w byte) {
	u[i*4+0] = r
	u[i*4+1] = g
	u[i*4+2] = b
	u[i*4+3] = w
}
