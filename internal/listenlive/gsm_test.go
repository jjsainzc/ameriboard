package listenlive

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"
	"testing"
)

func TestGSMDecoderRejectsInvalidFrame(t *testing.T) {
	var d gsmDecoder
	out := make([]byte, 320)
	for _, frame := range [][]byte{nil, make([]byte, gsmFrameSize), make([]byte, gsmFrameSize-1)} {
		if err := d.decode(frame, out); err == nil {
			t.Fatal("accepted invalid GSM frame")
		}
	}
	frame := make([]byte, gsmFrameSize)
	frame[0] = 0xd0
	if err := d.decode(frame, out[:319]); err == nil {
		t.Fatal("accepted short output buffer")
	}
}

func TestSentPacketDecodesToTheSameAudio(t *testing.T) {
	pcm := make([]byte, 10*SendBytes)
	for i := range len(pcm) / 2 {
		x := float64(i) / 8000
		v := 6000*math.Sin(2*math.Pi*440*x) + 3000*math.Sin(2*math.Pi*1150*x)
		binary.LittleEndian.PutUint16(pcm[2*i:], uint16(int16(v)))
	}
	var encoder gsmEncoder
	var decoder gsmDecoder
	var signal, noise float64
	out := make([]byte, 320)
	for p := range 10 {
		payload, err := gsmPayload(rtpGSM(&encoder, uint16(p), 0, pcm[p*SendBytes:(p+1)*SendBytes]))
		if err != nil {
			t.Fatal(err)
		}
		for f := range len(payload) / gsmFrameSize {
			if err := decoder.decode(payload[f*gsmFrameSize:(f+1)*gsmFrameSize], out); err != nil {
				t.Fatal(err)
			}
			for i := range 160 {
				want := float64(int16(binary.LittleEndian.Uint16(pcm[p*SendBytes+f*320+2*i:])))
				got := float64(int16(binary.LittleEndian.Uint16(out[2*i:])))
				signal += want * want
				noise += (want - got) * (want - got)
			}
		}
	}
	if snr := 10 * math.Log10(signal/noise); snr < 10 {
		t.Fatalf("SNR = %.1f dB", snr)
	}
}

func TestGSMDecoderReferenceSequence(t *testing.T) {
	// Four successive frames and the PCM hash from a reference decoder.
	const encoded = "0jbsLaJQT3yAm0SdUAb45a05I6gCNg39ku3wQgO/ZLti0jbsbeLwAKjSdrSmtsAwZs0ZtGzgFXVF3RqRQDljSlqS0jbsLaJvADsZUsiTkwBa03a25bdgNOXNuWu3IDcliUti0jfsKaLcoClrSlzSlsBbGnLElNrAWNOWRKWSgEaUtiUl"
	frames, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	var decoder gsmDecoder
	pcm := make([]byte, len(frames)/gsmFrameSize*320)
	for i := 0; i < len(frames)/gsmFrameSize; i++ {
		if err := decoder.decode(frames[i*gsmFrameSize:(i+1)*gsmFrameSize], pcm[i*320:]); err != nil {
			t.Fatal(err)
		}
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(pcm)); got != "e1e6fd8f8a84bd9e255687b1700bcd5dcb0274934d78dea14ff9b61fbaf020bd" {
		t.Fatalf("decoded PCM does not match reference: %s", got)
	}
}
