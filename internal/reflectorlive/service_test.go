package reflectorlive

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSharedReceiverDisconnectsAfterLastSubscriber(t *testing.T) {
	server, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	config := filepath.Join(t.TempDir(), "NXDNReflector.ini")
	content := fmt.Sprintf("[General]\nTG=8465\n[Network]\nPort=%d\n", server.LocalAddr().(*net.UDPAddr).Port)
	if err := os.WriteFile(config, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	ready := make(chan struct{})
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
		if len(poll) != 17 || !bytes.HasPrefix(poll, []byte("NXDNPAMBN")) || !bytes.Equal(poll[15:], []byte{0x21, 0x11}) {
			result <- fmt.Errorf("invalid poll: %x", poll)
			return
		}
		if _, err := server.WriteToUDP(poll, peer); err != nil {
			result <- err
			return
		}
		packet := make([]byte, 43)
		copy(packet, "NXDND")
		packet[10] = 0xac
		for i := 15; i < len(packet); i++ {
			packet[i] = byte(i * 19)
		}
		<-ready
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
			if bytes.HasPrefix(buf[:n], []byte("NXDNU")) {
				if n != 17 || !bytes.Equal(buf[5:n], poll[5:]) {
					result <- fmt.Errorf("invalid unlink: %x", buf[:n])
				}
				return
			}
		}
	}()
	svc := New(config)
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
	for _, audio := range []<-chan []byte{first, second} {
		select {
		case pcm := <-audio:
			if len(pcm) != 1280 {
				t.Fatalf("got %d PCM bytes, want 1280", len(pcm))
			}
		case <-time.After(3 * time.Second):
			t.Fatal("no audio")
		}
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

func TestRejectsInvalidConfiguration(t *testing.T) {
	config := filepath.Join(t.TempDir(), "NXDNReflector.ini")
	if err := os.WriteFile(config, []byte("[General]\nTG=0\n[Network]\nPort=41400\n"), 0600); err != nil {
		t.Fatal(err)
	}
	svc := New(config)
	defer svc.Close()
	if _, _, err := svc.Subscribe(context.Background()); err == nil {
		t.Fatal("accepted invalid TG")
	}
}

func TestVoiceFramesExtractsBothVoiceBlocks(t *testing.T) {
	packet := make([]byte, 43)
	copy(packet, "NXDND")
	packet[10] = 0xac
	for i := range packet[15:] {
		packet[15+i] = byte(i*29 + 7)
	}
	frames := voiceFrames(packet)
	if len(frames) != 4 {
		t.Fatalf("got %d frames", len(frames))
	}
	for frame := range frames {
		if !frames[frame].voice {
			t.Fatalf("frame %d unexpectedly silent", frame)
		}
		start := 15 + (frame/2)*14
		for i, got := range frames[frame].bits {
			bit := (frame%2)*49 + i
			want := (packet[start+bit/8] >> (7 - uint(bit%8))) & 1
			if got != want {
				t.Fatalf("frame %d bit %d: got %d, want %d", frame, i, got, want)
			}
		}
	}
	for _, test := range []struct {
		lich byte
		want [4]bool
	}{
		{0xa4, [4]bool{false, false, true, true}},
		{0xa8, [4]bool{true, true, false, false}},
	} {
		packet[10] = test.lich
		frames = voiceFrames(packet)
		if len(frames) != 4 {
			t.Fatalf("LICH %x returned %d frames", test.lich, len(frames))
		}
		for i, frame := range frames {
			if frame.voice != test.want[i] {
				t.Fatalf("LICH %x frame %d voice=%t", test.lich, i, frame.voice)
			}
		}
	}
	packet[9] = 4
	if voiceFrames(packet) != nil || voiceFrames(packet[:42]) != nil {
		t.Fatal("accepted a header or truncated packet")
	}
}
