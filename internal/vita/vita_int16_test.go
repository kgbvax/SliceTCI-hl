package vita

import (
	"math"
	"testing"
)

func TestBuildAudioInt16(t *testing.T) {
	in := make([]float32, TXFrames*2)
	for i := range in {
		in[i] = 0.5
	}
	in[0], in[1] = 2, 2   // clipped to full scale
	in[2], in[3] = -2, -2 // clipped to full scale
	b := BuildAudioInt16(0x84000001, 3, in)
	if len(b) != 28+TXFrames*2 {
		t.Fatalf("packet is %d bytes", len(b))
	}
	p, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if p.PacketClass != ClassInt16_24k || p.StreamID != 0x84000001 || p.OUI != FlexOUI {
		t.Fatalf("bad header %+v", p)
	}
	s := Stereo(p)
	if len(s) != TXFrames*2 {
		t.Fatalf("%d samples", len(s))
	}
	if s[0] != 1 || s[2] != -1 || math.Abs(float64(s[len(s)-1])-0.5) > 0.001 {
		t.Fatalf("values %v %v %v", s[0], s[2], s[len(s)-1])
	}
}
