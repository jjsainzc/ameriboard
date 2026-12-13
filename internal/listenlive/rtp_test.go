package listenlive

import (
	"bytes"
	"strings"
	"testing"
)

func TestConnectCommandIncludesBridgeDescription(t *testing.T) {
	command := connectCommand(34140, "AMBL0123ABCD")
	if !strings.HasSuffix(command, "AMBL0123ABCD Puente de escucha Ameriboard") {
		t.Fatalf("unexpected temporary station description: %q", command)
	}
}

func TestGSMPayload(t *testing.T) {
	data := bytes.Repeat([]byte{7}, 132)
	packet := append([]byte{0x80, 3, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0}, data...)
	got, err := gsmPayload(packet)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("valid RTP/GSM: %v", err)
	}
	packet[1] = 0
	if _, err := gsmPayload(packet); err == nil {
		t.Fatal("accepted wrong codec")
	}
	packet[1] = 3
	if _, err := gsmPayload(packet[:len(packet)-1]); err == nil {
		t.Fatal("accepted incomplete GSM frame")
	}
	packet[0] = 0x90
	packet = packet[:14]
	if _, err := gsmPayload(packet); err == nil {
		t.Fatal("accepted truncated extension")
	}
}
