package listenlive

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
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

func TestGSMDecoderReferenceSequence(t *testing.T) {
	// Four successive frames and their PCM hash generated with libgsm/FFmpeg.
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
