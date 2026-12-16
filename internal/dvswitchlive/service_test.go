//go:build linux && (amd64 || arm64)

package dvswitchlive

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestReadPCMPort(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Analog_Bridge.ini")
	if err := os.WriteFile(path, []byte("[OTHER]\npcmPort=1234\n[GENERAL]\npcmPort=2222 ; WebProxy\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if port, err := readPCMPort(path); err != nil || port != 2222 {
		t.Fatalf("port=%d err=%v", port, err)
	}
	if err := os.WriteFile(path, []byte("[GENERAL]\npcmPort=65536\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readPCMPort(path); err == nil {
		t.Fatal("accepted invalid port")
	}
}

func TestPCMPayload(t *testing.T) {
	packet := make([]byte, 32)
	packet[0], packet[9] = 0x45, unix.IPPROTO_UDP
	copy(packet[12:16], net.IPv4(127, 0, 0, 1).To4())
	copy(packet[16:20], net.IPv4(127, 0, 0, 1).To4())
	binary.BigEndian.PutUint16(packet[22:24], 2222)
	binary.BigEndian.PutUint16(packet[24:26], 12)
	copy(packet[28:], []byte{1, 2, 3, 4})
	if got := pcmPayload(packet, 2222); !bytes.Equal(got, []byte{1, 2, 3, 4}) {
		t.Fatalf("payload = %v", got)
	}
	if got := pcmPayload(packet, 1111); got != nil {
		t.Fatal("accepted wrong port")
	}
	binary.BigEndian.PutUint16(packet[24:26], 11)
	if got := pcmPayload(packet, 2222); got != nil {
		t.Fatal("accepted incomplete PCM sample")
	}
}

func TestCaptureSharesAudioWithoutTakingUDPPort(t *testing.T) {
	udp, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close()
	port := udp.LocalAddr().(*net.UDPAddr).Port
	fd, err := openCapture(uint16(port))
	if errors.Is(err, unix.EPERM) || errors.Is(err, unix.EACCES) {
		t.Skip("CAP_NET_RAW no disponible")
	}
	if err != nil {
		t.Fatal(err)
	}
	unix.Close(fd)
	path := filepath.Join(t.TempDir(), "Analog_Bridge.ini")
	if err := os.WriteFile(path, []byte(fmt.Sprintf("[GENERAL]\npcmPort=%d\n", port)), 0600); err != nil {
		t.Fatal(err)
	}
	service := New(path)
	defer service.Close()
	first, stopFirst, err := service.Subscribe(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	second, stopSecond, err := service.Subscribe(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	sender, err := net.DialUDP("udp4", nil, udp.LocalAddr().(*net.UDPAddr))
	if err != nil {
		t.Fatal(err)
	}
	defer sender.Close()
	audio := []byte{1, 2, 3, 4}
	if _, err := sender.Write(audio); err != nil {
		t.Fatal(err)
	}
	udp.SetReadDeadline(time.Now().Add(time.Second))
	var buf [32]byte
	n, _, err := udp.ReadFromUDP(buf[:])
	if err != nil || !bytes.Equal(buf[:n], audio) {
		t.Fatalf("existing receiver: %v %v", buf[:n], err)
	}
	for _, ch := range []<-chan []byte{first, second} {
		select {
		case got := <-ch:
			if !bytes.Equal(got, audio) {
				t.Fatalf("capture: %v", got)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("no captured audio")
		}
	}
	stopFirst()
	if !service.Active() {
		t.Fatal("closed while another subscriber remains")
	}
	nextAudio := []byte{5, 6, 7, 8}
	if _, err := sender.Write(nextAudio); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-second:
		if !bytes.Equal(got, nextAudio) {
			t.Fatalf("remaining subscriber: %v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("remaining subscriber received no audio")
	}
	stopSecond()
	deadline := time.Now().Add(2 * time.Second)
	for service.Active() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if service.Active() {
		t.Fatal("capture remained active")
	}
	_, stopAgain, err := service.Subscribe(context.Background())
	if err != nil {
		t.Fatalf("restarting capture: %v", err)
	}
	stopAgain()
}
