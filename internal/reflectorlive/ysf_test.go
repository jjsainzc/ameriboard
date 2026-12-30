package reflectorlive

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestYSFHeaderReferenceVectors(t *testing.T) {
	vectors := []string{
		"30f000acd5c39003915741f001e2324cc00168828ac001cbe3",
		"30f30491fac3929f75af41f0c19d644cc3b2628c8ac1f35e98",
		"30f19c472fc39263e60141f352e83f4cc243f1f88acdd13b50",
		"30f2987a00c390ff02f941f39297694cc1f0fbf68acc23ae2b",
	}
	for mode, vector := range vectors {
		packet := make([]byte, 155)
		copy(packet, "YSFD")
		copy(packet[35:], []byte{0xd4, 0x71, 0xc9, 0x63, 0x4d})
		fich, err := hex.DecodeString(vector)
		if err != nil {
			t.Fatal(err)
		}
		copy(packet[40:], fich)
		header, ok := decodeYSFHeader(packet)
		if !ok || header.frameType != 1 || header.dataType != byte(mode) {
			t.Fatalf("mode %d: header=%+v valid=%t", mode, header, ok)
		}
		packet[45] ^= 0x04
		header, ok = decodeYSFHeader(packet)
		if !ok || header.dataType != byte(mode) {
			t.Fatalf("mode %d: single-bit error was not corrected", mode)
		}
	}
	packet := make([]byte, 155)
	copy(packet, "YSFD")
	copy(packet[35:], []byte{0xd4, 0x71, 0xc9, 0x63, 0x4d})
	if _, ok := decodeYSFHeader(packet); ok {
		t.Fatal("accepted a FICH with an invalid CRC")
	}
}

func TestYSFVoiceReferenceSilence(t *testing.T) {
	packet := make([]byte, 155)
	channel, err := hex.DecodeString("7bb28e4336e4a2397849336833")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		copy(packet[70+i*18:], channel)
	}
	want, err := hex.DecodeString("f801a99f8ce080")
	if err != nil {
		t.Fatal(err)
	}
	for frameIndex, frame := range ysfVoiceFrames(packet) {
		for i, got := range frame {
			if expected := bitAt(want, i); got != expected {
				t.Fatalf("frame %d bit %d: got %d want %d", frameIndex, i, got, expected)
			}
		}
	}
}

func TestBoostYSFPCM(t *testing.T) {
	pcm := make([]byte, 8)
	for i, sample := range []int16{100, -100, 100, -100} {
		binary.LittleEndian.PutUint16(pcm[i*2:], uint16(sample))
	}

	boostYSFPCM(pcm)

	maxGainSample := int16(binary.LittleEndian.Uint16(pcm))
	if maxGainSample < 700 || maxGainSample > 900 {
		t.Fatalf("weak YSF PCM did not receive bounded AGC: first sample=%d", maxGainSample)
	}
}

func TestBoostYSFPCMLeavesSilenceUnchanged(t *testing.T) {
	pcm := make([]byte, 8)
	original := append([]byte(nil), pcm...)

	boostYSFPCM(pcm)

	if !bytes.Equal(pcm, original) {
		t.Fatalf("silence was amplified: got %x", pcm)
	}
}

func TestYSFReceiverSharedAudioAndUnsupportedMode(t *testing.T) {
	testYSFReceiverSharedAudioAndUnsupportedMode(t, false)
}

func TestPYSFReceiverSharedAudioAndUnsupportedMode(t *testing.T) {
	testYSFReceiverSharedAudioAndUnsupportedMode(t, true)
}

func testYSFReceiverSharedAudioAndUnsupportedMode(t *testing.T, pysf bool) {
	t.Helper()
	server, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	config := filepath.Join(t.TempDir(), "YSFReflector.ini")
	content := fmt.Sprintf("[Network]\nPort=%d\n", server.LocalAddr().(*net.UDPAddr).Port)
	if err := os.WriteFile(config, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	ready := make(chan struct{})
	sendSupported := make(chan struct{})
	go func() {
		defer close(result)
		if err := server.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
			result <- err
			return
		}
		var buf [2048]byte
		n, peer, err := server.ReadFromUDP(buf[:])
		if err != nil {
			result <- err
			return
		}
		poll := append([]byte(nil), buf[:n]...)
		if len(poll) != 14 || !bytes.HasPrefix(poll, []byte("YSFPAMBY")) {
			result <- fmt.Errorf("invalid YSF poll: %x", poll)
			return
		}
		if _, err := server.WriteToUDP([]byte("YSFPREFLECTOR "), peer); err != nil {
			result <- err
			return
		}
		packet := make([]byte, 155)
		copy(packet, "YSFD")
		copy(packet[35:], []byte{0xd4, 0x71, 0xc9, 0x63, 0x4d})
		unsupported, _ := hex.DecodeString("30f000acd5c39003915741f001e2324cc00168828ac001cbe3")
		supported, _ := hex.DecodeString("30f19c472fc39263e60141f352e83f4cc243f1f88acdd13b50")
		channel, _ := hex.DecodeString("7bb28e4336e4a2397849336833")
		for i := 0; i < 5; i++ {
			copy(packet[70+i*18:], channel)
		}
		<-ready
		copy(packet[40:], unsupported)
		if _, err := server.WriteToUDP(packet, peer); err != nil {
			result <- err
			return
		}
		<-sendSupported
		copy(packet[40:], supported)
		if _, err := server.WriteToUDP(packet, peer); err != nil {
			result <- err
			return
		}
		for {
			n, _, err := server.ReadFromUDP(buf[:])
			if err != nil {
				result <- err
				return
			}
			if bytes.HasPrefix(buf[:n], []byte("YSFU")) {
				if n != 14 || !bytes.Equal(buf[4:n], poll[4:]) {
					result <- fmt.Errorf("invalid YSF unlink: %x", buf[:n])
				}
				return
			}
		}
	}()
	svc := NewYSF(config)
	if pysf {
		svc = NewPYSF(config, "ameriboard-test-pysf-no-such-service")
	}
	defer svc.Close()
	first, stopFirst, err := svc.Subscribe(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	second, stopSecond, err := svc.Subscribe(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	close(ready)
	deadline := time.Now().Add(2 * time.Second)
	for !svc.UnsupportedMode() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !svc.UnsupportedMode() {
		t.Fatal("unsupported voice mode was not reported")
	}
	close(sendSupported)
	for _, audio := range []<-chan []byte{first, second} {
		select {
		case pcm := <-audio:
			if len(pcm) != 1600 {
				t.Fatalf("got %d PCM bytes, want 1600", len(pcm))
			}
		case <-time.After(3 * time.Second):
			t.Fatal("no YSF audio")
		}
	}
	if svc.UnsupportedMode() {
		t.Fatal("supported DN audio did not clear the warning")
	}
	stopFirst()
	if !svc.Active() {
		t.Fatal("receiver stopped while another subscriber remains")
	}
	stopSecond()
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("receiver did not unlink")
	}
}
