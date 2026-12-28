package main

import (
	"encoding/binary"
	"math"
	"uuid"
)

type (
	Stream struct {
		CID      uuid.UUID
		Priority int
		Source   string // max 64 bytes
		Universe int
		Sequence byte
	}

	pixel uint32
)

const (
	red     = pixel(255 << 24)
	green   = pixel(255 << 16)
	blue    = pixel(255 << 8)
	white   = pixel(255 << 0)
	yellow  = red | green
	cyan    = green | blue
	magenta = red | blue
)

// screenGamma is the gamma screens apply. LEDs are linear, so channel bytes
// are gamma-encoded before sending (gammaLUT), and shows work in screen
// space: a float f means screen byte 255*f, which is f^screenGamma of light
// on the strip and f^screenGamma of luminance on the screen.
const screenGamma = 2.2

// gammaLUT encodes a channel byte for the strip. Screens apply ~2.2 gamma but
// LEDs are linear, so sending raw bytes makes mid-tones render much paler on
// the lights than in the terminal preview (washed-out, purple-ish colors).
var gammaLUT = func() [256]byte {
	var l [256]byte
	for i := range l {
		l[i] = byte(math.Round(255 * math.Pow(float64(i)/255, screenGamma)))
	}
	return l
}()

// gamma returns p with every channel gamma-encoded for the LED strip.
func (p pixel) gamma() pixel {
	return pixel(gammaLUT[p>>24&0xff])<<24 |
		pixel(gammaLUT[p>>16&0xff])<<16 |
		pixel(gammaLUT[p>>8&0xff])<<8 |
		pixel(gammaLUT[p&0xff])
}

// gammaAll returns pixels gamma-encoded into a fixed-size packet array,
// leaving the caller's slice untouched for the terminal preview.
func gammaAll(pixels []pixel) [maxLights]pixel {
	var w [maxLights]pixel
	for i := 0; i < len(pixels) && i < maxLights; i++ {
		w[i] = pixels[i].gamma()
	}
	return w
}

func newStream(uni int) *Stream {
	return &Stream{
		CID:      uuid.NewV4(),
		Priority: 1,
		Source:   "lichtjes", // max 64
		Universe: uni,
	}
}

// maxLights is the most RGBW lights that fit in one DMX universe:
// 512 channels / 4 channels per light.
const maxLights = 512 / 4

// sacnPacket is one sACN data packet. Field order is the wire order; binary
// encodes struct fields sequentially, no padding.
type sacnPacket struct {
	Preamble  uint16   // 0x0010
	Postamble uint16   // 0
	ACNID     [12]byte // "ASC-E1.17"
	RootLen   uint16   // flags 0x7000 + length of the rest of the root layer
	RootVec   uint32   // 0x00000004
	CID       [16]byte
	FrameLen  uint16 // flags 0x7000 + length of the rest of the framing layer
	FrameVec  uint32 // 0x00000002
	Source    [64]byte
	Priority  byte
	SyncAddr  uint16 // 0
	Sequence  byte
	Options   byte // 0
	Universe  uint16
	DMPLen    uint16           // flags 0x7000 + length of the rest of the DMP layer
	DMPVec    byte             // 0x02
	DMPType   byte             // 0xa1
	FirstAddr uint32           // 0x00000001
	PropCount uint16           // start code + channel data
	StartCode byte             // 0
	Data      [maxLights]pixel // channel data, gamma-encoded
}

// fixed returns s as a fixed-width, zero-padded array, e.g. fixed[[12]byte](s).
func fixed[A ~[12]byte | ~[64]byte](s string) A {
	var b A
	for i := 0; i < len(s) && i < len(b); i++ {
		b[i] = s[i]
	}
	return b
}

// Frame marshals one sACN data packet with a single binary.Append and trims
// the unused tail, so the header lengths describe the actual packet size.
func (s Stream) Frame(pixels []pixel) []byte {
	n := 126 + min(len(pixels), maxLights)*4
	p := sacnPacket{
		Preamble:  0x0010,
		ACNID:     fixed[[12]byte]("ASC-E1.17"),
		RootLen:   0x7000 | uint16(n-16),
		RootVec:   0x00000004,
		CID:       s.CID,
		FrameLen:  0x7000 | uint16(n-38),
		FrameVec:  0x00000002,
		Source:    fixed[[64]byte](s.Source),
		Priority:  byte(min(200, max(0, s.Priority))),
		Sequence:  s.Sequence,
		Universe:  uint16(s.Universe),
		DMPLen:    0x7000 | uint16(n-115),
		DMPVec:    0x02,
		DMPType:   0xa1,
		FirstAddr: 0x00000001,
		PropCount: uint16(n - 126 + 1), // start code + channel data
		Data:      gammaAll(pixels),
	}
	b, _ := binary.Append(nil, binary.BigEndian, p)
	return b[:n]
}
