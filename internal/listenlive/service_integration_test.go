package listenlive

import (
	"context"
	"net"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestStationRemainsKnownDuringCleanup(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := make(chan []byte)
	service := &Service{current: &stream{
		ctx: ctx, name: "AMBL0123ABCD", subs: map[chan []byte]struct{}{ch: {}},
	}}
	if got := service.Station(); got != "AMBL0123ABCD" {
		t.Fatalf("active station = %q", got)
	}
	cancel()
	delete(service.current.subs, ch)
	if got := service.Station(); got != "AMBL0123ABCD" {
		t.Fatalf("station lost during cleanup: %q", got)
	}
	service.current = nil
	if got := service.Station(); got != "" {
		t.Fatalf("station retained after cleanup: %q", got)
	}
}

func TestSubscribersShareOneConnection(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	existing := make(chan []byte)
	current := &stream{
		ctx: ctx, cancel: cancel, name: "AMBL0123ABCD", subs: map[chan []byte]struct{}{existing: {}},
	}
	service := &Service{current: current}
	first, stopFirst, err := service.Subscribe(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	second, stopSecond, err := service.Subscribe(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	delete(current.subs, existing)
	if first == second || service.current != current || len(current.subs) != 2 {
		t.Fatal("listeners did not share the existing connection")
	}
	stopFirst()
	if ctx.Err() != nil || len(current.subs) != 1 {
		t.Fatal("first listener disconnected the shared connection")
	}
	stopSecond()
	if ctx.Err() == nil || len(current.subs) != 0 {
		t.Fatal("last listener did not cancel the shared connection")
	}
}

func TestSentAudioReachesOtherListenersOnly(t *testing.T) {
	audio, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer audio.Close()
	own, web := make(chan []byte, 1), make(chan []byte, 1)
	service := &Service{port: 9, current: &stream{audio: audio, subs: map[chan []byte]struct{}{own: {}, web: {}}}}
	service.Send(own, make([]byte, SendBytes))
	if len(own) != 0 || len(web) != 1 {
		t.Fatalf("propio = %d, navegador = %d", len(own), len(web))
	}
}

func TestLocalEchoLinkAudioIntegration(t *testing.T) {
	if os.Getenv("AMERIBOARD_LISTEN_LIVE_INTEGRATION") != "1" {
		t.Skip("requires an explicitly enabled local TLB and a test transmission")
	}
	service, err := New(34140, "tlbcmd")
	if err != nil {
		t.Fatal(err)
	}
	defer service.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	ch, stop, err := service.Subscribe(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	t.Log("LISTEN LIVE LISTO: transmitir audio de prueba")
	for {
		select {
		case data, ok := <-ch:
			if !ok {
				t.Fatal("la transmisión terminó antes de recibir audio")
			}
			for _, b := range data {
				if b != 0 {
					stop()
					service.Close()
					if !service.portsReleased() {
						t.Fatal("TLB no liberó los puertos de prueba")
					}
					rule := []string{"-w", "-t", "raw", "-C", "PREROUTING", "!", "-i", "lo", "-p", "udp", "--dport", "34140:34141", "-m", "comment", "--comment", "ameriboard-listen-live", "-j", "DROP"}
					if err := exec.Command("iptables", rule...).Run(); err == nil {
						t.Fatal("la regla temporal no se retiró")
					}
					return
				}
			}
		case <-ctx.Done():
			t.Fatal("no se recibió audio PCM antes del plazo")
		}
	}
}
