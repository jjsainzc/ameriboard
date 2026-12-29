package echobridge

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
	"time"

	"ameriboard/internal/listenlive"
)

func TestPTTKeysOnAudioAndUnkeysAfterHang(t *testing.T) {
	var p ptt
	if p.next() != nil {
		t.Fatal("no debe transmitir sin audio")
	}
	p.push(make([]byte, 2*frameBytes))
	// Las dos tramas de voz y el silencio de gracia van con PTT activo.
	for i := 0; i < 2+hangFrames; i++ {
		packet := p.next()
		if len(packet) != 32+frameBytes || binary.BigEndian.Uint32(packet[12:]) != 1 {
			t.Fatalf("trama %d sin PTT: %d bytes", i, len(packet))
		}
		if got := binary.BigEndian.Uint32(packet[4:]); got != uint32(i) {
			t.Fatalf("secuencia = %d, se esperaba %d", got, i)
		}
	}
	if packet := p.next(); len(packet) != 32 || binary.BigEndian.Uint32(packet[12:]) != 0 {
		t.Fatalf("falta el fin de transmisión: %v", packet)
	}
	if p.next() != nil {
		t.Fatal("debe quedar en reposo")
	}
}

func TestReturnVoiceIsGroupedAndFlushedOnUnkey(t *testing.T) {
	var v voice
	var sent [][]byte
	send := func(pcm []byte) { sent = append(sent, bytes.Clone(pcm)) }
	frame := bytes.Repeat([]byte{7}, frameBytes)
	v.add([]byte("USRP"), send)
	for i := range 5 {
		v.add(usrpPacket(uint32(i), true, frame), send)
	}
	if len(sent) != 1 || len(sent[0]) != listenlive.SendBytes {
		t.Fatalf("bloques tras 5 tramas: %d", len(sent))
	}
	v.add(usrpPacket(5, false, nil), send)
	if len(sent) != 2 || !bytes.Equal(sent[1], append(frame, make([]byte, listenlive.SendBytes-frameBytes)...)) {
		t.Fatalf("el final no se completó con silencio: %d bloques", len(sent))
	}
	v.add(usrpPacket(6, false, nil), send)
	if len(sent) != 2 {
		t.Fatal("un PTT suelto no debe enviar audio")
	}
}

func TestRelayForwardsBothDirections(t *testing.T) {
	listen := func() *net.UDPConn {
		conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		return conn
	}
	gateway, mmdvm, reflector := listen(), listen(), listen()
	port := func(conn *net.UDPConn) int { return conn.LocalAddr().(*net.UDPAddr).Port }
	b := &Bridge{port: func(string) (int, bool) { return port(reflector), true }}
	go b.relay(gateway, "id", port(mmdvm))

	read := func(conn *net.UDPConn) (string, *net.UDPAddr) {
		t.Helper()
		var buf [64]byte
		conn.SetReadDeadline(time.Now().Add(time.Second))
		n, addr, err := conn.ReadFromUDP(buf[:])
		if err != nil {
			t.Fatal(err)
		}
		return string(buf[:n]), addr
	}
	mmdvm.WriteToUDP([]byte("YSFPECHOLINK"), gateway.LocalAddr().(*net.UDPAddr))
	_, from := read(reflector)
	reflector.WriteToUDP([]byte("YSFDvoz"), from)
	if got, _ := read(mmdvm); got != "YSFDvoz" {
		t.Fatalf("MMDVM_Bridge recibió %q", got)
	}
}
