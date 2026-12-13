package listenlive

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewDoesNotRequireIptables(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	tlb := filepath.Join(dir, "tlbcmd")
	if err := os.WriteFile(tlb, []byte("#!/bin/sh\nexit 0\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := New(34140, tlb); err != nil {
		t.Fatalf("iptables should not be required: %v", err)
	}
}

func TestFirewallFailureDoesNotConnectTLB(t *testing.T) {
	for _, firewall := range []struct {
		name   string
		script string
	}{
		{name: "cannot insert rule", script: "#!/bin/sh\nif [ \"$4\" = -C ]; then exit 1; fi\nexit 2\n"},
	} {
		t.Run(firewall.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("PATH", dir)
			marker := filepath.Join(dir, "connected")
			t.Setenv("LISTEN_TEST_MARKER", marker)
			tlb := filepath.Join(dir, "tlbcmd")
			if err := os.WriteFile(tlb, []byte("#!/bin/sh\nprintf connected > \"$LISTEN_TEST_MARKER\"\n"), 0755); err != nil {
				t.Fatal(err)
			}
			if firewall.script != "" {
				if err := os.WriteFile(filepath.Join(dir, "iptables"), []byte(firewall.script), 0755); err != nil {
					t.Fatal(err)
				}
			}
			port := freeRTPPort(t)
			service := &Service{port: port, command: []string{tlb}}
			if _, err := service.start(); err == nil || (!strings.Contains(err.Error(), "cortafuegos") && !strings.Contains(err.Error(), "proteger RTP")) {
				t.Fatalf("expected firewall error, got %v", err)
			}
			if _, err := os.Stat(marker); !os.IsNotExist(err) {
				t.Fatalf("TLB was invoked or marker could not be checked: %v", err)
			}
			for _, p := range []int{port, port + 1} {
				conn, err := net.ListenPacket("udp4", fmt.Sprintf("0.0.0.0:%d", p))
				if err != nil {
					t.Fatalf("port %d not released: %v", p, err)
				}
				conn.Close()
			}
		})
	}
}

func freeRTPPort(t *testing.T) int {
	t.Helper()
	for range 20 {
		first, err := net.ListenPacket("udp4", "0.0.0.0:0")
		if err != nil {
			t.Fatal(err)
		}
		port := first.LocalAddr().(*net.UDPAddr).Port
		if port%2 == 0 && port < 65535 {
			second, err := net.ListenPacket("udp4", fmt.Sprintf("0.0.0.0:%d", port+1))
			if err == nil {
				second.Close()
				first.Close()
				return port
			}
		}
		first.Close()
	}
	t.Fatal("could not find an available RTP port pair")
	return 0
}
