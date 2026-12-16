package main

import (
	"bytes"
	"testing"
)

// TestFrame is a sanity check that Frame marshals the header fields in wire
// order and gamma-encodes the channel data.
func TestFrame(t *testing.T) {
	s := newStream(1)
	s.Sequence = 7
	px := []pixel{0xFF800000, white} // R=255 G=128 B=0 W=0, and W=255
	b := s.Frame(px)

	n := 126 + len(px)*4
	if len(b) != n {
		t.Fatalf("len(b) = %d, want %d (tail should be trimmed)", len(b), n)
	}
	fields := []struct {
		off  int
		want []byte
	}{
		{0, []byte{0x00, 0x10}},               // preamble size
		{4, []byte("ASC-E1.17")},              // ACN packet identifier
		{16, []byte{0x70, byte(n - 16)}},      // root flags + length
		{18, []byte{0, 0, 0, 0x04}},           // root vector
		{22, s.CID[:]},                        // CID
		{38, []byte{0x70, byte(n - 38)}},      // framing flags + length
		{40, []byte{0, 0, 0, 0x02}},           // framing vector
		{44, []byte("lichtjes")},              // source name
		{108, []byte{1}},                      // priority
		{111, []byte{7}},                      // sequence number
		{113, []byte{0, 1}},                   // universe
		{115, []byte{0x70, byte(n - 115)}},    // DMP flags + length
		{117, []byte{0x02, 0xa1}},             // DMP vector, address/data type
		{119, []byte{0, 0, 0, 1}},             // first property address
		{123, []byte{0, byte(len(px)*4 + 1)}}, // property value count
		{125, []byte{0}},                      // start code
		{126, []byte{0xFF, 0x38, 0x00, 0x00}}, // G=128 gamma-encoded to 0x38
		{130, []byte{0x00, 0x00, 0x00, 0xFF}}, // W=255 is unchanged by gamma
	}
	for _, f := range fields {
		if got := b[f.off : f.off+len(f.want)]; !bytes.Equal(got, f.want) {
			t.Errorf("off %d = % x, want % x", f.off, got, f.want)
		}
	}
}

func TestGammaLUT(t *testing.T) {
	if gammaLUT[0] != 0 || gammaLUT[255] != 255 {
		t.Errorf("gammaLUT endpoints = %d, %d, want 0, 255", gammaLUT[0], gammaLUT[255])
	}
	if gammaLUT[128] != 56 { // 255*(128/255)^2.2 rounded
		t.Errorf("gammaLUT[128] = %d, want 56", gammaLUT[128])
	}
}
