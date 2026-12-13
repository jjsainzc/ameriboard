package listenlive

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/google/nftables"
	"golang.org/x/sys/unix"
)

func TestNFTGuardIsolatedNetwork(t *testing.T) {
	if os.Getenv("AMERIBOARD_NFT_TEST") != "1" {
		t.Skip("requires an explicitly isolated network namespace")
	}
	self, err := os.Readlink("/proc/self/ns/net")
	if err != nil {
		t.Fatal(err)
	}
	host := os.Getenv("AMERIBOARD_HOST_NETNS")
	if host == "" || self == host {
		t.Fatal("refusing to alter the host network namespace")
	}
	for _, args := range [][]string{
		{"link", "set", "lo", "up"},
		{"link", "add", "abtest0", "type", "veth", "peer", "name", "abtest1"},
		{"addr", "add", "198.18.0.2/24", "dev", "abtest1"},
		{"link", "set", "abtest0", "up"},
		{"link", "set", "abtest1", "up"},
	} {
		cmd := exec.Command("ip", args...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("ip %v: %v: %s", args, err, out)
		}
	}

	port := freeRTPPort(t)
	listeners := make([]net.PacketConn, 2)
	for i := range listeners {
		listeners[i], err = net.ListenPacket("udp4", fmt.Sprintf("0.0.0.0:%d", port+i))
		if err != nil {
			t.Fatal(err)
		}
		defer listeners[i].Close()
	}
	iface, err := net.InterfaceByName("abtest0")
	if err != nil {
		t.Fatal(err)
	}
	peer, err := net.InterfaceByName("abtest1")
	if err != nil {
		t.Fatal(err)
	}
	for i := range listeners {
		sendEthernetUDP(t, iface, peer, port+i)
		expectPacket(t, listeners[i], true)
	}

	guard, err := installNFTGuard(port)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if guard != nil {
			if err := guard.remove(); err != nil {
				t.Error(err)
			}
		}
	}()
	if err := guard.check(); err != nil {
		t.Fatal(err)
	}
	if _, err := installNFTGuard(port); err == nil {
		t.Fatal("accepted a duplicate protection table")
	}
	for i := range listeners {
		sendEthernetUDP(t, iface, peer, port+i)
		expectPacket(t, listeners[i], false)
		conn, err := net.Dial("udp4", fmt.Sprintf("127.0.0.1:%d", port+i))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Write([]byte("test")); err != nil {
			t.Fatal(err)
		}
		conn.Close()
		expectPacket(t, listeners[i], true)
	}
	conn := &nftables.Conn{}
	conn.FlushTable(guard.table)
	if err := conn.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := guard.check(); err == nil {
		t.Fatal("did not detect removed protection rules")
	}
	if err := guard.remove(); err != nil {
		t.Fatal(err)
	}
	guard = nil
	for i := range listeners {
		sendEthernetUDP(t, iface, peer, port+i)
		expectPacket(t, listeners[i], true)
	}
	for _, listener := range listeners {
		listener.Close()
	}
	testNFTListenLive(t, false)
	testNFTListenLive(t, true)
}

func testNFTListenLive(t *testing.T, removeRule bool) {
	t.Helper()
	t.Setenv("PATH", t.TempDir())
	t.Setenv("AMERIBOARD_TLB_HELPER", "1")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	port := freeRTPPort(t)
	service, err := New(port, exe+" -test.run=^TestTLBHelperProcess$")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	audio, stop, err := service.Subscribe(ctx)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case data := <-audio:
		if len(data) == 0 {
			t.Fatal("no decoded audio")
		}
	case <-ctx.Done():
		t.Fatal("no audio from the mock TLB")
	}
	name := fmt.Sprintf("ameriboard_live_%d", port)
	if removeRule {
		conn := &nftables.Conn{}
		conn.DelTable(&nftables.Table{Family: nftables.TableFamilyIPv4, Name: name})
		if err := conn.Flush(); err != nil {
			t.Fatal(err)
		}
		select {
		case _, ok := <-audio:
			if ok {
				t.Fatal("audio remained active after protection was removed")
			}
		case <-ctx.Done():
			t.Fatal("stream did not stop after protection was removed")
		}
	}
	stop()
	service.Close()
	conn := &nftables.Conn{}
	tables, err := conn.ListTables()
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range tables {
		if table.Name == name {
			t.Fatalf("protection table %s was not removed", name)
		}
	}
}

func TestTLBHelperProcess(t *testing.T) {
	if os.Getenv("AMERIBOARD_TLB_HELPER") != "1" {
		t.Skip("only used by the isolated network test")
	}
	var port int
	var station string
	cmd := os.Args[len(os.Args)-1]
	if _, err := fmt.Sscanf(cmd, "connect -r -p %d 127.0.0.2 %s", &port, &station); err != nil {
		t.Fatal(err)
	}
	rtcp, err := net.ListenPacket("udp4", fmt.Sprintf("127.0.0.1:%d", port+1))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rtcp.WriteTo(rtcpSDES(), &net.UDPAddr{IP: net.IPv4(127, 0, 0, 2), Port: port + 1}); err != nil {
		t.Fatal(err)
	}
	rtcp.Close()
	frame, err := base64.StdEncoding.DecodeString("0jbsLaJQT3yAm0SdUAb45a05I6gCNg39ku3wQgO/ZLti")
	if err != nil {
		t.Fatal(err)
	}
	packet := append([]byte{0x80, 3, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0}, frame...)
	audio, err := net.ListenPacket("udp4", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := audio.WriteTo(packet, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 2), Port: port}); err != nil {
		t.Fatal(err)
	}
	audio.Close()
	fmt.Printf("Connecting to %q.\n", strings.TrimSpace(station))
	os.Exit(0)
}

func expectPacket(t *testing.T, conn net.PacketConn, want bool) {
	t.Helper()
	if err := conn.SetReadDeadline(time.Now().Add(300 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	var buf [32]byte
	_, _, err := conn.ReadFrom(buf[:])
	if want && err != nil {
		t.Fatalf("expected packet: %v", err)
	}
	if !want {
		if err == nil {
			t.Fatal("external packet passed the firewall")
		}
		if timeout, ok := err.(net.Error); !ok || !timeout.Timeout() {
			t.Fatalf("unexpected read error: %v", err)
		}
	}
}

func sendEthernetUDP(t *testing.T, src, dst *net.Interface, port int) {
	t.Helper()
	fd, err := unix.Socket(unix.AF_PACKET, unix.SOCK_RAW, int(htons(unix.ETH_P_IP)))
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(fd)
	packet := make([]byte, 14+20+8+4)
	copy(packet[0:6], dst.HardwareAddr)
	copy(packet[6:12], src.HardwareAddr)
	binary.BigEndian.PutUint16(packet[12:14], unix.ETH_P_IP)
	ip := packet[14:34]
	ip[0] = 0x45
	binary.BigEndian.PutUint16(ip[2:4], uint16(len(packet)-14))
	ip[8], ip[9] = 64, unix.IPPROTO_UDP
	copy(ip[12:16], net.IPv4(198, 18, 0, 1).To4())
	copy(ip[16:20], net.IPv4(198, 18, 0, 2).To4())
	var sum uint32
	for i := 0; i < len(ip); i += 2 {
		sum += uint32(binary.BigEndian.Uint16(ip[i:]))
	}
	for sum>>16 != 0 {
		sum = sum&0xffff + sum>>16
	}
	binary.BigEndian.PutUint16(ip[10:12], ^uint16(sum))
	udp := packet[34:]
	binary.BigEndian.PutUint16(udp[0:2], 40000)
	binary.BigEndian.PutUint16(udp[2:4], uint16(port))
	binary.BigEndian.PutUint16(udp[4:6], uint16(len(udp)))
	copy(udp[8:], "test")
	addr := &unix.SockaddrLinklayer{Ifindex: src.Index, Halen: 6}
	copy(addr.Addr[:], dst.HardwareAddr)
	if err := unix.Sendto(fd, packet, 0, addr); err != nil {
		t.Fatal(err)
	}
}

func htons(v uint16) uint16 { return v<<8 | v>>8 }
