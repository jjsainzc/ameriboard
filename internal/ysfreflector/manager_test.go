package ysfreflector

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"testing"
	"time"
)

func freePort(t *testing.T) int {
	t.Helper()
	conn, err := net.ListenUDP("udp", &net.UDPAddr{})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	return conn.LocalAddr().(*net.UDPAddr).Port
}

func newRoom(t *testing.T, m *Manager, name, group string) Config {
	t.Helper()
	view, err := m.Save(Config{Name: name, Port: freePort(t), Enabled: true, BridgeGroup: group, CheckCallsign: true})
	if err != nil {
		t.Fatal(err)
	}
	return view.Config
}

func startManager(t *testing.T, dir string) *Manager {
	t.Helper()
	m, err := NewManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	m.Start()
	t.Cleanup(m.Close)
	return m
}

func waitForHeard(t *testing.T, m *Manager, id string) Status {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		for _, status := range m.Statuses() {
			if status.ID == id && len(status.LastHeard) > 0 {
				return status
			}
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("no se registró la desconexión del reflector %q", id)
	return Status{}
}

type gateway struct {
	t    *testing.T
	conn *net.UDPConn
	call string
}

func dial(t *testing.T, room Config, call string) *gateway {
	t.Helper()
	conn, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: room.Port})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return &gateway{t: t, conn: conn, call: call}
}

func (g *gateway) write(data []byte) {
	g.t.Helper()
	if _, err := g.conn.Write(data); err != nil {
		g.t.Fatal(err)
	}
}

func (g *gateway) read(wait time.Duration) []byte {
	_ = g.conn.SetReadDeadline(time.Now().Add(wait))
	buf := make([]byte, 200)
	n, err := g.conn.Read(buf)
	if err != nil {
		return nil
	}
	return buf[:n]
}

func (g *gateway) poll() bool {
	for g.read(20*time.Millisecond) != nil {
	}
	g.write([]byte(fmt.Sprintf("YSFP%-10s", g.call)))
	return bytes.Equal(g.read(300*time.Millisecond), pollReply)
}

func (g *gateway) link() *gateway {
	g.t.Helper()
	if !g.poll() {
		g.t.Fatalf("%s no pudo conectar", g.call)
	}
	return g
}

func (g *gateway) talk(source string, end bool) {
	packet := make([]byte, packetSize)
	copy(packet, fmt.Sprintf("YSFD%-10s%-10s%-10s", g.call, source, "ALL"))
	if end {
		packet[34] = 1
	}
	g.write(packet)
}

func (g *gateway) leave() {
	g.write([]byte("YSFU"))
}

func (g *gateway) hears() bool {
	for {
		data := g.read(300 * time.Millisecond)
		if !bytes.Equal(data, pollReply) {
			return len(data) == packetSize
		}
	}
}

func TestRelayAllowsOneTransmitterAtATime(t *testing.T) {
	m := startManager(t, t.TempDir())
	room := newRoom(t, m, "SALA", "")
	other := newRoom(t, m, "OTRA", "")
	a := dial(t, room, "HC1AAA").link()
	b := dial(t, room, "HC1BBB").link()
	outside := dial(t, other, "HC1CCC").link()

	a.talk("HC1AAA", false)
	if !b.hears() || a.hears() || outside.hears() {
		t.Fatal("el audio debe llegar solo a las demás estaciones de la sala")
	}
	b.talk("HC1BBB", false)
	if a.hears() {
		t.Fatal("no se debe pisar la transmisión en curso")
	}
	a.talk("HC1AAA", true)
	b.hears()
	b.talk("HC1BBB", false)
	if !a.hears() {
		t.Fatal("el canal debe liberarse al terminar")
	}
	if heard := m.Statuses()[0].LastHeard; len(heard) != 0 {
		t.Fatalf("una transmisión terminada no debe pasar al historial antes de desconectarse: %+v", heard)
	}
	a.leave()
	heard := waitForHeard(t, m, room.ID).LastHeard
	if len(heard) != 1 || heard[0].Callsign != "HC1AAA" || heard[0].Target != "ALL" {
		t.Fatalf("últimos escuchados: %+v", heard)
	}
}

func TestLastHeardWaitsForCompleteGatewayDisconnect(t *testing.T) {
	m := startManager(t, t.TempDir())
	room := newRoom(t, m, "SALA", "")
	a := dial(t, room, "HC1AAA").link()
	b := dial(t, room, "HC1BBB").link()

	a.talk("HC1AAA", false)
	b.hears()
	a.talk("HC1AAA", true)
	b.hears()
	if heard := m.Statuses()[0].LastHeard; len(heard) != 0 {
		t.Fatalf("la primera transmisión terminó antes de desconectarse: %+v", heard)
	}

	a.talk("HC1BBB", false)
	b.hears()
	a.talk("HC1BBB", true)
	b.hears()
	if heard := m.Statuses()[0].LastHeard; len(heard) != 0 {
		t.Fatalf("la segunda transmisión terminó antes de desconectarse: %+v", heard)
	}

	a.leave()
	heard := waitForHeard(t, m, room.ID).LastHeard
	if len(heard) != 1 || heard[0].Callsign != "HC1BBB" {
		t.Fatalf("al desconectarse debe guardarse una sola entrada con la última transmisión: %+v", heard)
	}
}

func TestLastHeardMovesToHistoryAfterConnectionTimeout(t *testing.T) {
	m := startManager(t, t.TempDir())
	room := newRoom(t, m, "SALA", "")
	a := dial(t, room, "HC1AAA").link()
	b := dial(t, room, "HC1BBB").link()

	a.talk("HC1AAA", false)
	b.hears()
	a.talk("HC1AAA", true)
	b.hears()
	if heard := m.Statuses()[0].LastHeard; len(heard) != 0 {
		t.Fatalf("la transmisión terminó, pero el gateway sigue conectado: %+v", heard)
	}

	m.mu.Lock()
	in := m.find(room.ID)
	for _, station := range in.clients {
		station.seen = m.now().Add(-clientTimeout - time.Second)
	}
	m.tick()
	m.mu.Unlock()

	heard := m.Statuses()[0].LastHeard
	if len(heard) != 1 || heard[0].Callsign != "HC1AAA" {
		t.Fatalf("el historial debe actualizarse al expirar la conexión: %+v", heard)
	}
}

func TestStreamLoss(t *testing.T) {
	s := &stream{}
	// Se pierden las tramas 127 y 1; la repetida no cuenta como pérdida.
	for _, frame := range []byte{126, 0, 0, 2} {
		s.count(frame)
	}
	if got := s.loss(); got != "33%" {
		t.Fatalf("pérdida: %s", got)
	}
}

func TestModeration(t *testing.T) {
	dir := t.TempDir()
	m := startManager(t, dir)
	room := newRoom(t, m, "SALA", "")
	a := dial(t, room, "HC1AAA-ND").link()
	b := dial(t, room, "HC1BBB").link()
	moderate := func(action Action) {
		t.Helper()
		if _, err := m.Moderate(room.ID, action); err != nil {
			t.Fatal(err)
		}
	}

	moderate(Action{Action: "mute", Callsign: "hc1aaa"})
	a.talk("HC1ZZZ", false)
	if b.hears() {
		t.Fatal("el gateway silenciado no debe transmitir")
	}
	b.talk("HC1BBB", false)
	if !a.hears() {
		t.Fatal("el silenciado debe seguir escuchando")
	}
	b.talk("HC1BBB", true)
	a.hears()
	moderate(Action{Action: "unmute", Callsign: "HC1AAA-ND"})
	moderate(Action{Action: "mute", Callsign: "HC1ZZZ"})
	a.talk("HC1ZZZ", false)
	if b.hears() {
		t.Fatal("el operador silenciado no debe transmitir por ningún gateway")
	}

	var address string
	for _, station := range m.Statuses()[0].Connected {
		if station.Callsign == "HC1AAA-ND" {
			address = station.Address
		}
	}
	moderate(Action{Action: "disconnect", Address: address, Minutes: 5})
	if a.poll() {
		t.Fatal("la estación expulsada no debe reconectar durante el bloqueo")
	}
	moderate(Action{Action: "allow", Callsign: "HC1AAA-ND", IP: "127.0.0.1"})
	a.link()

	moderate(Action{Action: "ban", Callsign: "HC1AAA"})
	if a.poll() || len(m.Statuses()[0].Connected) != 1 {
		t.Fatal("la estación baneada debe quedar fuera")
	}

	m.Close()
	reloaded := startManager(t, dir)
	if a.poll() {
		t.Fatal("el baneo debe persistir")
	}
	if _, err := reloaded.Moderate(room.ID, Action{Action: "unban", Callsign: "HC1AAA"}); err != nil {
		t.Fatal(err)
	}
	a.link()
}

func TestBridgeGroup(t *testing.T) {
	m := startManager(t, t.TempDir())
	one := newRoom(t, m, "UNO", "enlace")
	two := newRoom(t, m, "DOS", "Enlace")
	alone := newRoom(t, m, "SOLA", "")
	a := dial(t, one, "HC1AAA").link()
	b := dial(t, two, "HC1BBB").link()
	c := dial(t, alone, "HC1CCC").link()

	a.talk("HC1AAA", false)
	if !b.hears() || c.hears() {
		t.Fatal("el audio debe pasar solo dentro del grupo")
	}
	b.talk("HC1BBB", false)
	if a.hears() {
		t.Fatal("el grupo comparte un único canal")
	}
	a.talk("HC1AAA", true)
	b.hears()
	if heard := m.Statuses()[1].LastHeard; len(heard) != 0 {
		t.Fatalf("el historial puenteado no debe actualizarse al terminar la transmisión: %+v", heard)
	}
	a.leave()
	if heard := waitForHeard(t, m, two.ID).LastHeard; len(heard) != 1 || heard[0].Via != "UNO" {
		t.Fatalf("historial puenteado tras la desconexión: %+v", heard)
	}

	if _, err := m.Moderate(two.ID, Action{Action: "mute", Callsign: "HC1AAA"}); err != nil {
		t.Fatal(err)
	}
	a.talk("HC1AAA", false)
	if b.hears() {
		t.Fatal("la sala destino debe respetar sus reglas")
	}
}

func TestProtectionsAndValidation(t *testing.T) {
	m := startManager(t, t.TempDir())
	room := newRoom(t, m, "SALA", "")
	for name, cfg := range map[string]Config{
		"puerto repetido": {Name: "B", Port: room.Port},
		"nombre largo":    {Name: "NOMBRE DEMASIADO LARGO", Port: 42999},
		"puerto bajo":     {Name: "B", Port: 80},
	} {
		if _, err := m.Save(cfg); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	busy, err := net.ListenUDP("udp", &net.UDPAddr{})
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	if _, err := m.Save(Config{Name: "B", Port: busy.LocalAddr().(*net.UDPAddr).Port, Enabled: true}); !errors.Is(err, ErrInvalid) {
		t.Errorf("puerto ocupado: %v", err)
	}

	a := dial(t, room, "HC1AAA")
	a.write([]byte("YSFS"))
	if reply := a.read(300 * time.Millisecond); len(reply) != 42 || !bytes.Contains(reply, []byte("SALA")) {
		t.Fatalf("respuesta de estado %q", reply)
	}
	a.link()

	m.mu.Lock()
	defer m.mu.Unlock()
	in := m.instances[0]
	now := time.Now()
	for range wildCount - 1 {
		if in.wildPTT("HC1AAA", now) {
			t.Fatal("bloqueo prematuro")
		}
	}
	if !in.wildPTT("HC1AAA", now) || in.blockReason("HC1AAA", "GW", now) == "" {
		t.Fatal("PTT repetitivo no bloqueado")
	}
	if in.blockReason("NOCALL", "GW", now) == "" || in.blockReason("HI3ACS", "GW", now) != "" {
		t.Fatal("validación de indicativos incorrecta")
	}
	m.now = func() time.Time { return time.Now().Add(clientTimeout + time.Second) }
	m.tick()
	if len(in.clients) != 0 {
		t.Fatal("las estaciones sin respuesta deben expirar")
	}
}
