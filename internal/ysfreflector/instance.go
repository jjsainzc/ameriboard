package ysfreflector

import (
	"bytes"
	"cmp"
	"fmt"
	"log"
	"net"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	packetSize    = 155
	clientTimeout = 60 * time.Second
	pollInterval  = 5 * time.Second
	streamTimeout = 1500 * time.Millisecond
	penaltyTime   = 30 * time.Second
	wildWindow    = 10 * time.Second
	wildCount     = 10
	timeLayout    = "2006-01-02 15:04:05"
)

var (
	pollReply       = []byte("YSFPREFLECTOR ")
	callsignPattern = regexp.MustCompile(`^\d?[A-Z]{1,2}\d{1,4}[A-Z]{1,3}$`)
)

type client struct {
	callsign     string
	since        time.Time
	seen         time.Time
	lastActivity time.Time
	lastCallsign string
	blocked      string
}

// stream es una transmisión; la comparten las instancias del mismo grupo de puente.
type stream struct {
	origin  *instance
	addr    netip.AddrPort
	source  string
	gateway string
	start   time.Time
	last    time.Time
	target  string
	// El contador de tramas (0-127) permite estimar la pérdida.
	frame    byte
	received int
	lost     int
}

type heardSource struct {
	origin *instance
	addr   netip.AddrPort
}

func (s *stream) count(frame byte) {
	// Un salto mayor que medio ciclo es una trama repetida o desordenada.
	if gap := (frame - s.frame - 1) & 127; s.received > 0 && gap < 64 {
		s.lost += int(gap)
	}
	s.frame = frame
	s.received++
}

func (s *stream) loss() string {
	return fmt.Sprintf("%.0f%%", 100*float64(s.lost)/float64(max(s.received+s.lost, 1)))
}

type instance struct {
	rec       record
	conn      *net.UDPConn
	failure   string
	clients   map[netip.AddrPort]*client
	current   *stream
	kicked    map[string]Kick
	penalties map[string]time.Time
	starts    map[string][]time.Time
	heard     []Heard
	pending   map[heardSource]Heard
	subs      map[chan []byte]struct{}
	polled    time.Time
}

func newInstance(rec record) *instance {
	return &instance{
		rec:       rec,
		clients:   map[netip.AddrPort]*client{},
		kicked:    map[string]Kick{},
		penalties: map[string]time.Time{},
		starts:    map[string][]time.Time{},
		pending:   map[heardSource]Heard{},
		subs:      map[chan []byte]struct{}{},
	}
}

func (m *Manager) attach(in *instance, conn *net.UDPConn) {
	in.conn, in.failure, in.polled = conn, "", m.now()
	m.wg.Add(1)
	go m.receive(in, conn)
	log.Printf("Reflector YSF %q escuchando en UDP %d", in.rec.Name, in.rec.Port)
}

func (m *Manager) shutdown(in *instance) {
	if in.conn == nil {
		return
	}
	m.release(in)
	for addr := range in.clients {
		m.disconnectClient(in, addr)
	}
	in.conn.Close()
	in.conn = nil
	for ch := range in.subs {
		close(ch)
		delete(in.subs, ch)
	}
}

func (m *Manager) receive(in *instance, conn *net.UDPConn) {
	defer m.wg.Done()
	var buf [2048]byte
	for {
		n, addr, err := conn.ReadFromUDPAddrPort(buf[:])
		m.mu.Lock()
		if in.conn != conn {
			m.mu.Unlock()
			return
		}
		if err != nil {
			in.failure = err.Error()
			log.Printf("Reflector YSF %q: error de recepción: %v", in.rec.Name, err)
			m.shutdown(in)
			m.mu.Unlock()
			return
		}
		m.handle(in, buf[:n], addr)
		m.mu.Unlock()
	}
}

func (m *Manager) handle(in *instance, packet []byte, addr netip.AddrPort) {
	if len(packet) < 4 {
		return
	}
	now := m.now()
	ip := addr.Addr().Unmap().String()
	switch string(packet[:4]) {
	case "YSFP":
		if len(packet) != 14 {
			return
		}
		callsign := field(packet[4:14])
		if callsign == "" || in.banned(callsign, ip) {
			return
		}
		if kick, ok := in.kicked[kickKey(callsign, ip)]; ok && now.Before(kick.Until) {
			return
		}
		station := in.clients[addr]
		if station == nil {
			if len(in.clients) >= maxClients {
				return
			}
			station = &client{since: now}
			in.clients[addr] = station
			log.Printf("Reflector YSF %q: conectado %s (%s)", in.rec.Name, callsign, addr)
		}
		station.callsign, station.seen = callsign, now
		in.send(pollReply, addr)
	case "YSFU":
		if station := in.clients[addr]; station != nil {
			log.Printf("Reflector YSF %q: desconectado %s (%s)", in.rec.Name, station.callsign, addr)
			m.disconnectClient(in, addr)
		}
	case "YSFS":
		in.send(in.statusReply(), addr)
	case "YSFD":
		if len(packet) == packetSize {
			if station := in.clients[addr]; station != nil {
				station.seen = now
				m.voice(in, station, bytes.Clone(packet), addr, now)
			}
		}
	}
}

func (m *Manager) voice(in *instance, station *client, packet []byte, addr netip.AddrPort, now time.Time) {
	for i := 4; i < 34; i++ {
		if packet[i] < 32 || packet[i] > 126 {
			packet[i] = ' '
		}
	}
	source := field(packet[14:24])
	end := packet[34]&1 != 0
	current := in.current
	if current != nil && (current.origin != in || current.addr != addr) {
		return
	}
	identified := cmp.Or(source, station.callsign)
	if current != nil && source != "" && current.source != source {
		// El indicativo puede llegar después del inicio; se vuelve a comprobar.
		if reason := in.blockReason(source, station.callsign, now); reason != "" {
			in.logBlocked(station, source, reason)
			m.finish(current)
			return
		}
		current.source = source
	}
	if current == nil {
		if end {
			return
		}
		reason := in.blockReason(identified, station.callsign, now)
		if reason == "" && in.wildPTT(identified, now) {
			reason = "PTT repetitivo"
		}
		if reason != "" {
			in.logBlocked(station, identified, reason)
			return
		}
		current = &stream{origin: in, addr: addr, source: identified, gateway: station.callsign, start: now}
		in.current = current
		for _, peer := range m.peers(in) {
			if peer.current == nil {
				peer.current = current
			}
		}
		station.blocked = ""
		log.Printf("Reflector YSF %q: transmite %s por %s", in.rec.Name, identified, station.callsign)
	}
	if limit := time.Duration(in.rec.TXTimeout) * time.Second; limit > 0 && now.Sub(current.start) > limit {
		in.penalties[current.source] = now.Add(penaltyTime)
		log.Printf("Reflector YSF %q: %s superó el tiempo máximo de transmisión", in.rec.Name, current.source)
		m.finish(current)
		return
	}
	current.last = now
	current.target = cmp.Or(field(packet[24:34]), current.target)
	current.count(packet[34] >> 1)
	station.lastActivity, station.lastCallsign = now, current.source

	for _, target := range append([]*instance{in}, m.peers(in)...) {
		if target.current != current || target != in && !target.allows(current) {
			continue
		}
		for address := range target.clients {
			if target != in || address != addr {
				target.send(packet, address)
			}
		}
		for ch := range target.subs {
			select {
			case ch <- packet:
			default:
			}
		}
	}
	if end {
		m.finish(current)
	}
}

// peers son las otras instancias activas del mismo grupo de puente.
func (m *Manager) peers(in *instance) []*instance {
	if in.rec.BridgeGroup == "" {
		return nil
	}
	var result []*instance
	for _, other := range m.instances {
		if other != in && other.conn != nil && strings.EqualFold(other.rec.BridgeGroup, in.rec.BridgeGroup) {
			result = append(result, other)
		}
	}
	return result
}

func (m *Manager) finish(current *stream) {
	duration := current.last.Sub(current.start).Seconds()
	for _, in := range m.instances {
		if in.current != current {
			continue
		}
		in.current = nil
		if in != current.origin && !in.allows(current) {
			continue
		}
		entry := Heard{Time: current.start, Callsign: current.source, Gateway: current.gateway, Duration: max(duration, 0),
			Target: current.target, Loss: current.loss()}
		if in != current.origin {
			entry.Via = current.origin.rec.Name
		}
		in.pending[heardSource{origin: current.origin, addr: current.addr}] = entry
	}
}

func (m *Manager) finishHeard(origin *instance, addr netip.AddrPort) {
	key := heardSource{origin: origin, addr: addr}
	for _, in := range m.instances {
		entry, ok := in.pending[key]
		if !ok {
			continue
		}
		in.heard = append([]Heard{entry}, in.heard...)
		if len(in.heard) > maxHeard {
			in.heard = in.heard[:maxHeard]
		}
		delete(in.pending, key)
		m.dirty = true
	}
}

func (m *Manager) disconnectClient(in *instance, addr netip.AddrPort) {
	if in.clients[addr] == nil {
		return
	}
	if current := in.current; current != nil && current.origin == in && current.addr == addr {
		m.finish(current)
	}
	m.finishHeard(in, addr)
	delete(in.clients, addr)
}

// release retira la instancia de la transmisión en curso.
func (m *Manager) release(in *instance) {
	if in.current == nil {
		return
	}
	if in.current.origin == in {
		m.finish(in.current)
	} else {
		in.current = nil
	}
}

// dropCurrent corta la transmisión en curso si la moderación ya no la permite.
func (m *Manager) dropCurrent(in *instance) {
	current := in.current
	if current == nil || current.origin != in {
		return
	}
	if in.clients[current.addr] == nil || !in.allows(current) {
		m.finish(current)
	}
}

func (m *Manager) clock() {
	defer m.wg.Done()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	saved := time.Now()
	for {
		select {
		case <-m.stop:
			return
		case <-ticker.C:
			m.mu.Lock()
			if !m.closed {
				m.tick()
				if time.Since(saved) >= pollInterval {
					m.saveHeard()
					saved = time.Now()
				}
			}
			m.mu.Unlock()
		}
	}
}

func (m *Manager) tick() {
	now := m.now()
	for _, in := range m.instances {
		if in.current != nil && in.current.origin == in && now.Sub(in.current.last) > streamTimeout {
			m.finish(in.current)
		}
		poll := now.Sub(in.polled) >= pollInterval
		for addr, station := range in.clients {
			if now.Sub(station.seen) > clientTimeout {
				log.Printf("Reflector YSF %q: sin respuesta %s (%s)", in.rec.Name, station.callsign, addr)
				m.disconnectClient(in, addr)
			} else if poll {
				in.send(pollReply, addr)
			}
		}
		if poll {
			in.polled = now
		}
		for key, kick := range in.kicked {
			if !now.Before(kick.Until) {
				delete(in.kicked, key)
			}
		}
		for key, until := range in.penalties {
			if !now.Before(until) {
				delete(in.penalties, key)
			}
		}
		for key, starts := range in.starts {
			if len(starts) == 0 || now.Sub(starts[len(starts)-1]) > wildWindow {
				delete(in.starts, key)
			}
		}
	}
}

func (in *instance) send(packet []byte, addr netip.AddrPort) {
	if _, err := in.conn.WriteToUDPAddrPort(packet, addr); err != nil {
		log.Printf("Reflector YSF %q: no se pudo enviar a %s: %v", in.rec.Name, addr, err)
	}
}

func (m *Manager) disconnect(in *instance, address netip.AddrPort, block time.Duration, now time.Time) bool {
	for addr, station := range in.clients {
		if addr.Addr().Unmap() != address.Addr().Unmap() || addr.Port() != address.Port() {
			continue
		}
		ip := addr.Addr().Unmap().String()
		if block > 0 {
			in.kicked[kickKey(station.callsign, ip)] = Kick{Callsign: station.callsign, IP: ip, Until: now.Add(block)}
		}
		m.disconnectClient(in, addr)
		log.Printf("Reflector YSF %q: %s expulsado por el administrador", in.rec.Name, station.callsign)
		return true
	}
	return false
}

// enforce expulsa a las estaciones conectadas que quedaron baneadas.
func (m *Manager) enforce(in *instance) {
	for addr, station := range in.clients {
		if in.banned(station.callsign, addr.Addr().Unmap().String()) {
			m.disconnectClient(in, addr)
		}
	}
}

func (in *instance) banned(callsign, ip string) bool {
	return slices.ContainsFunc(in.rec.Banned, func(rule string) bool { return rule == ip || matches(rule, callsign) })
}

func (in *instance) muted(callsign string) bool {
	return slices.ContainsFunc(in.rec.Muted, func(rule string) bool { return matches(rule, callsign) })
}

// allows indica si las reglas de esta instancia permiten oír la transmisión.
func (in *instance) allows(current *stream) bool {
	return !in.muted(current.source) && !in.muted(current.gateway) &&
		!in.banned(current.source, "") && !in.banned(current.gateway, current.addr.Addr().Unmap().String())
}

func (in *instance) blockReason(source, gateway string, now time.Time) string {
	switch {
	case in.muted(source) || in.muted(gateway):
		return "silenciado"
	case in.banned(source, ""):
		return "baneado"
	case now.Before(in.penalties[source]):
		return "bloqueo temporal"
	case in.rec.CheckCallsign && (len(base(source)) > 8 || !callsignPattern.MatchString(base(source))):
		return "indicativo no válido"
	}
	return ""
}

func (in *instance) wildPTT(source string, now time.Time) bool {
	recent := slices.DeleteFunc(in.starts[source], func(start time.Time) bool { return now.Sub(start) > wildWindow })
	recent = append(recent, now)
	in.starts[source] = recent
	if len(recent) < wildCount {
		return false
	}
	in.penalties[source] = now.Add(penaltyTime)
	return true
}

// logBlocked registra el bloqueo una sola vez por motivo para no llenar el registro.
func (in *instance) logBlocked(station *client, source, reason string) {
	key := source + "/" + reason
	if station.blocked != key {
		station.blocked = key
		log.Printf("Reflector YSF %q: audio de %s por %s bloqueado: %s", in.rec.Name, source, station.callsign, reason)
	}
}

func (in *instance) number() int {
	if in.rec.Number > 0 {
		return in.rec.Number
	}
	// Mismo número derivado del nombre que usan YSFReflector y pYSFReflector.
	var hash uint32
	for _, c := range []byte(fmt.Sprintf("%-16s", in.rec.Name)) {
		hash += uint32(c)
		hash += hash << 10
		hash ^= hash >> 6
	}
	hash += hash << 3
	hash ^= hash >> 11
	hash += hash << 15
	return int(hash % 100000)
}

func (in *instance) statusReply() []byte {
	return fmt.Appendf(nil, "YSFS%05d%-16.16s%-14.14s%03d",
		in.number(), in.rec.Name, in.rec.Description, min(len(in.clients), 999))
}

func (in *instance) view(now time.Time) View {
	view := View{Config: in.rec.Config, Running: in.conn != nil, Error: in.failure, Kicked: []Kick{},
		Rules: Rules{Muted: append([]string{}, in.rec.Muted...), Banned: append([]string{}, in.rec.Banned...)}}
	for _, kick := range in.kicked {
		if now.Before(kick.Until) {
			view.Kicked = append(view.Kicked, kick)
		}
	}
	slices.SortFunc(view.Kicked, func(a, b Kick) int { return a.Until.Compare(b.Until) })
	return view
}

func (in *instance) status() Status {
	status := Status{
		ID: in.rec.ID, Name: in.rec.Name, Description: in.rec.Description,
		Number: fmt.Sprintf("%05d", in.number()), Port: in.rec.Port, BridgeGroup: in.rec.BridgeGroup,
		Running: in.conn != nil, Connected: []Station{}, LastHeard: []HeardStatus{},
	}
	if in.current != nil {
		status.Transmitting = in.current.source
	}
	for addr, station := range in.clients {
		entry := Station{
			Callsign: station.callsign, IP: addr.Addr().Unmap().String(),
			Address: netip.AddrPortFrom(addr.Addr().Unmap(), addr.Port()).String(),
			Since:   station.since.Format(timeLayout), LastCallsign: station.lastCallsign,
			Muted: in.muted(station.callsign), Type: "Estación",
		}
		if addr.Addr().Unmap().IsLoopback() {
			entry.Type = "Puente"
		}
		if !station.lastActivity.IsZero() {
			entry.LastActivity = station.lastActivity.Format(timeLayout)
		}
		status.Connected = append(status.Connected, entry)
	}
	slices.SortFunc(status.Connected, func(a, b Station) int {
		return cmp.Or(cmp.Compare(b.LastActivity, a.LastActivity), cmp.Compare(a.Callsign, b.Callsign), cmp.Compare(a.Address, b.Address))
	})
	for _, heard := range in.heard {
		status.LastHeard = append(status.LastHeard, HeardStatus{
			Time: heard.Time.Format(timeLayout), Callsign: heard.Callsign, Gateway: heard.Gateway,
			Duration: fmt.Sprintf("%.0fs", heard.Duration), Via: heard.Via, Muted: in.muted(heard.Callsign),
			Ago: ago(time.Since(heard.Time)), Target: cmp.Or(heard.Target, "—"), Loss: cmp.Or(heard.Loss, "—"),
		})
	}
	return status
}

func ago(d time.Duration) string {
	switch d = max(d, 0); {
	case d < time.Minute:
		return fmt.Sprintf("hace %ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("hace %dm", int(d.Minutes()))
	}
	return fmt.Sprintf("hace %dh", int(d.Hours()))
}

func field(data []byte) string {
	return normalize(strings.Map(func(r rune) rune {
		if r < 32 || r > 126 {
			return ' '
		}
		return r
	}, string(data)))
}

func normalize(callsign string) string { return strings.ToUpper(strings.TrimSpace(callsign)) }

// base quita el sufijo del indicativo (HC1LNM-ND, HC1LNM/P).
func base(callsign string) string {
	if i := strings.IndexAny(callsign, "-/ "); i > 0 {
		return callsign[:i]
	}
	return callsign
}

func matches(rule, callsign string) bool {
	return callsign != "" && (rule == callsign || rule == base(callsign))
}

func kickKey(callsign, ip string) string { return callsign + "@" + ip }
