package main

// adapted from github.com/marrasen/gunim-dmx@v0.0.0-20261018150839-750404a99f76/sacn/sacn.go

import (
	"encoding/binary"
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
	red   = pixel(255 << 24)
	green = pixel(255 << 16)
	blue  = pixel(255 << 8)
	white = pixel(255 << 0)
)

func newStream(uni int) *Stream {
	return &Stream{
		CID:      uuid.NewV4(),
		Priority: 1,
		Source:   "lichtjes", // max 64
		Universe: uni,
	}
}
func (s Stream) Frame(pixels []pixel) []byte {
	n := len(pixels)*4 + 126
	b := make([]byte, n)
	enc := binary.BigEndian
	// The root layer.
	enc.PutUint16(b[0:], 0x0010)
	copy(b[4:], "ASC-E1.17")
	enc.PutUint16(b[16:], 0x7000|uint16(n-16))
	enc.PutUint32(b[18:], 0x00000004)
	copy(b[22:38], s.CID[:])
	// The framing layer.
	enc.PutUint16(b[38:], 0x7000|uint16(n-38))
	enc.PutUint32(b[40:], 0x00000002)
	copy(b[44:108], s.Source)
	b[108] = byte(min(200, max(0, s.Priority)))
	b[111] = s.Sequence
	enc.PutUint16(b[113:], uint16(s.Universe))
	// The DMP layer, which carries the start code and the channels.
	enc.PutUint16(b[115:], 0x7000|uint16(n-115))
	b[117] = 0x02
	b[118] = 0xa1
	enc.PutUint16(b[121:], 0x0001)
	enc.PutUint16(b[123:], uint16(len(pixels)*4+1)) // start code + channel data
	b[125] = 0                                      // start code
	b, _ = binary.Append(b[:126], enc, pixels)
	// copy(b[126:], pixels[:])
	return b
}
