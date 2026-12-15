package mbelib

import (
	"math"
	"testing"
	"unsafe"
)

func TestDecodeReferenceFrame(t *testing.T) {
	decoder, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer decoder.Close()
	pcm := decoder.Decode([49]byte{})
	state := (*mbe_parms)(unsafe.Pointer(decoder.mem[0]))
	// Reference values are from mbelib's C decoder for 49 zero bits.
	if state.FL != 9 || state.FK != 10 || math.Abs(float64(state.Fw0-math.Float32frombits(0x3ea0c19a))) > 1e-6 {
		t.Fatalf("unexpected decoded parameters: L=%d K=%d w0=%g", state.FL, state.FK, state.Fw0)
	}
	for _, sample := range pcm {
		if sample != 0 {
			return
		}
	}
	t.Fatal("reference frame unexpectedly produced no audio")
}
