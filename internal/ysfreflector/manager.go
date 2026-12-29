// Package ysfreflector implementa el reflector YSF propio de Ameriboard: varias
// instancias, cada una en su puerto UDP, con moderación y puentes entre ellas.
package ysfreflector

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	configFile = "ysf-reflectors.json"
	heardFile  = "ysf-reflectors-heard.json"

	maxInstances   = 20
	maxClients     = 500
	maxHeard       = 100
	maxRules       = 500
	maxKickMinutes = 24 * 60
)

var (
	ErrNotFound = errors.New("reflector no encontrado")
	ErrInvalid  = errors.New("datos inválidos")

	rulePattern  = regexp.MustCompile(`^[A-Z0-9][A-Z0-9/-]{1,15}$`)
	groupPattern = regexp.MustCompile(`^[A-Za-z0-9 _-]{0,24}$`)
)

type Config struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Number        int    `json:"number"`
	Port          int    `json:"port"`
	Enabled       bool   `json:"enabled"`
	BridgeGroup   string `json:"bridgeGroup"`
	TXTimeout     int    `json:"txTimeout"`
	CheckCallsign bool   `json:"checkCallsign"`
}

type Rules struct {
	Muted  []string `json:"muted"`
	Banned []string `json:"banned"`
}

type record struct {
	Config
	Rules
}

type Heard struct {
	Time     time.Time `json:"time"`
	Callsign string    `json:"callsign"`
	Gateway  string    `json:"gateway"`
	Duration float64   `json:"duration"`
	Via      string    `json:"via,omitempty"`
	Target   string    `json:"target,omitempty"`
	Loss     string    `json:"loss,omitempty"`
}

type Kick struct {
	Callsign string    `json:"callsign"`
	IP       string    `json:"ip"`
	Until    time.Time `json:"until"`
}

type View struct {
	Config
	Rules
	Kicked  []Kick `json:"kicked"`
	Running bool   `json:"running"`
	Error   string `json:"error,omitempty"`
}

type Station struct {
	Callsign     string `json:"callsign"`
	IP           string `json:"ip"`
	Address      string `json:"address"`
	Since        string `json:"since"`
	LastActivity string `json:"lastActivity,omitempty"`
	LastCallsign string `json:"lastCallsign,omitempty"`
	Type         string `json:"type"`
	Muted        bool   `json:"muted"`
}

type HeardStatus struct {
	Time     string `json:"time"`
	Callsign string `json:"callsign"`
	Gateway  string `json:"gateway"`
	Duration string `json:"duration"`
	Via      string `json:"via,omitempty"`
	Ago      string `json:"ago"`
	Target   string `json:"target"`
	Loss     string `json:"loss"`
	Muted    bool   `json:"muted"`
}

type Status struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	Description  string        `json:"description"`
	Number       string        `json:"number"`
	Port         int           `json:"port"`
	BridgeGroup  string        `json:"bridgeGroup,omitempty"`
	Running      bool          `json:"running"`
	Transmitting string        `json:"transmitting,omitempty"`
	Connected    []Station     `json:"connected"`
	LastHeard    []HeardStatus `json:"lastHeard"`
}

type Action struct {
	Action   string `json:"action"`
	Callsign string `json:"callsign,omitempty"`
	IP       string `json:"ip,omitempty"`
	Address  string `json:"address,omitempty"`
	Minutes  int    `json:"minutes,omitempty"`
}

// Manager serializa con un único candado todas las instancias, lo que hace
// seguro el paso de audio entre ellas. El tráfico YSF es de unos 10 paquetes/s.
type Manager struct {
	mu        sync.Mutex
	dir       string
	instances []*instance
	dirty     bool
	started   bool
	closed    bool
	stop      chan struct{}
	wg        sync.WaitGroup
	now       func() time.Time
}

func NewManager(dir string) (*Manager, error) {
	m := &Manager{dir: dir, stop: make(chan struct{}), now: time.Now}
	var records []record
	if err := readJSON(filepath.Join(dir, configFile), &records); err != nil {
		return nil, fmt.Errorf("leer reflectores YSF: %w", err)
	}
	heard := map[string][]Heard{}
	if err := readJSON(filepath.Join(dir, heardFile), &heard); err != nil {
		log.Printf("Reflector YSF: historial descartado: %v", err)
	}
	for _, rec := range records {
		in := newInstance(rec)
		in.heard = heard[rec.ID]
		m.instances = append(m.instances, in)
	}
	return m, nil
}

// Start abre los puertos de las instancias habilitadas.
func (m *Manager) Start() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.started || m.closed {
		return
	}
	m.started = true
	for _, in := range m.instances {
		if !in.rec.Enabled {
			continue
		}
		conn, err := listen(in.rec.Port)
		if err != nil {
			in.failure = err.Error()
			log.Printf("Reflector YSF %q: %v", in.rec.Name, err)
			continue
		}
		m.attach(in, conn)
	}
	m.wg.Add(1)
	go m.clock()
}

func (m *Manager) Close() {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true
	close(m.stop)
	for _, in := range m.instances {
		m.shutdown(in)
	}
	m.saveHeard()
	m.mu.Unlock()
	m.wg.Wait()
}

func listen(port int) (*net.UDPConn, error) {
	conn, err := net.ListenUDP("udp", &net.UDPAddr{Port: port})
	if err != nil {
		return nil, fmt.Errorf("no se puede abrir el puerto UDP %d: %w", port, err)
	}
	return conn, nil
}

func (m *Manager) find(id string) *instance {
	for _, in := range m.instances {
		if in.rec.ID == id {
			return in
		}
	}
	return nil
}

func validate(cfg *Config) error {
	cfg.Name = strings.TrimSpace(cfg.Name)
	cfg.Description = strings.TrimSpace(cfg.Description)
	cfg.BridgeGroup = strings.TrimSpace(cfg.BridgeGroup)
	switch {
	case cfg.Name == "" || len(cfg.Name) > 16 || !printable(cfg.Name):
		return fmt.Errorf("%w: el nombre es obligatorio, hasta 16 caracteres sin acentos", ErrInvalid)
	case len(cfg.Description) > 14 || !printable(cfg.Description):
		return fmt.Errorf("%w: la descripción admite hasta 14 caracteres sin acentos", ErrInvalid)
	case cfg.Port < 1024 || cfg.Port > 65535:
		return fmt.Errorf("%w: el puerto debe estar entre 1024 y 65535", ErrInvalid)
	case cfg.Number < 0 || cfg.Number > 99999:
		return fmt.Errorf("%w: el número del reflector admite hasta 5 dígitos", ErrInvalid)
	case cfg.TXTimeout < 0 || cfg.TXTimeout > 3600:
		return fmt.Errorf("%w: el tiempo máximo de transmisión va de 0 a 3600 segundos", ErrInvalid)
	case !groupPattern.MatchString(cfg.BridgeGroup):
		return fmt.Errorf("%w: el grupo de puente admite hasta 24 letras, números, espacios, _ o -", ErrInvalid)
	}
	return nil
}

func printable(value string) bool {
	return strings.IndexFunc(value, func(r rune) bool { return r < 32 || r > 126 }) < 0
}

// Save crea la instancia (ID vacío) o modifica la existente.
func (m *Manager) Save(cfg Config) (View, error) {
	if err := validate(&cfg); err != nil {
		return View{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var in *instance
	if cfg.ID != "" {
		if in = m.find(cfg.ID); in == nil {
			return View{}, ErrNotFound
		}
	} else if len(m.instances) >= maxInstances {
		return View{}, fmt.Errorf("%w: máximo %d reflectores", ErrInvalid, maxInstances)
	}
	for _, other := range m.instances {
		if other != in && other.rec.Port == cfg.Port {
			return View{}, fmt.Errorf("%w: el puerto %d ya lo usa %q", ErrInvalid, cfg.Port, other.rec.Name)
		}
	}
	created := in == nil
	if created {
		var id [6]byte
		if _, err := rand.Read(id[:]); err != nil {
			return View{}, err
		}
		cfg.ID = hex.EncodeToString(id[:])
		in = newInstance(record{})
	}

	// El puerto nuevo se abre antes de guardar para rechazar uno ocupado.
	var conn *net.UDPConn
	if m.started && cfg.Enabled && (in.conn == nil || in.rec.Port != cfg.Port) {
		var err error
		if conn, err = listen(cfg.Port); err != nil {
			return View{}, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
	}
	previous := in.rec
	in.rec.Config = cfg
	if created {
		m.instances = append(m.instances, in)
	}
	if err := m.saveConfig(); err != nil {
		in.rec = previous
		if created {
			m.instances = m.instances[:len(m.instances)-1]
		}
		if conn != nil {
			conn.Close()
		}
		return View{}, err
	}
	if previous.BridgeGroup != cfg.BridgeGroup {
		m.release(in)
	}
	if !cfg.Enabled {
		m.shutdown(in)
		in.failure = ""
	} else if conn != nil {
		m.shutdown(in)
		m.attach(in, conn)
	}
	return in.view(m.now()), nil
}

func (m *Manager) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	index := slices.IndexFunc(m.instances, func(in *instance) bool { return in.rec.ID == id })
	if index < 0 {
		return ErrNotFound
	}
	in := m.instances[index]
	previous := slices.Clone(m.instances)
	m.instances = slices.Delete(m.instances, index, index+1)
	if err := m.saveConfig(); err != nil {
		m.instances = previous
		return err
	}
	m.shutdown(in)
	m.dirty = true
	return nil
}

// Port devuelve el puerto UDP de una instancia en ejecución.
func (m *Manager) Port(id string) (int, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	in := m.find(id)
	if in == nil || in.conn == nil {
		return 0, false
	}
	return in.rec.Port, true
}

func (m *Manager) List() []View {
	m.mu.Lock()
	defer m.mu.Unlock()
	views := make([]View, 0, len(m.instances))
	for _, in := range m.instances {
		views = append(views, in.view(m.now()))
	}
	return views
}

// Statuses devuelve las instancias habilitadas para el dashboard.
func (m *Manager) Statuses() []Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	var result []Status
	for _, in := range m.instances {
		if in.rec.Enabled {
			result = append(result, in.status())
		}
	}
	return result
}

// Moderate aplica una acción de administrador y devuelve las reglas resultantes.
func (m *Manager) Moderate(id string, action Action) (View, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	in := m.find(id)
	if in == nil {
		return View{}, ErrNotFound
	}
	now := m.now()
	callsign := normalize(action.Callsign)
	ip := strings.TrimSpace(action.IP)
	if ip != "" {
		addr, err := netip.ParseAddr(ip)
		if err != nil {
			return View{}, fmt.Errorf("%w: dirección IP inválida", ErrInvalid)
		}
		ip = addr.Unmap().String()
	}
	if callsign != "" && !rulePattern.MatchString(callsign) {
		return View{}, fmt.Errorf("%w: indicativo inválido", ErrInvalid)
	}

	previous := in.rec.Rules
	rules := Rules{Muted: slices.Clone(previous.Muted), Banned: slices.Clone(previous.Banned)}
	add := func(list []string, value string) []string {
		if value == "" || slices.Contains(list, value) {
			return list
		}
		return append(list, value)
	}
	remove := func(list []string, value string) []string {
		return slices.DeleteFunc(list, func(item string) bool { return item == value })
	}

	switch action.Action {
	case "rules":
	case "mute", "unmute":
		if callsign == "" {
			return View{}, fmt.Errorf("%w: falta el indicativo", ErrInvalid)
		}
		if action.Action == "mute" {
			rules.Muted = add(rules.Muted, callsign)
		} else {
			// También se quitan las reglas que alcanzan al indicativo, como su base.
			rules.Muted = slices.DeleteFunc(rules.Muted, func(rule string) bool { return matches(rule, callsign) })
		}
	case "ban", "unban":
		if callsign == "" && ip == "" {
			return View{}, fmt.Errorf("%w: indica un indicativo o una IP", ErrInvalid)
		}
		if action.Action == "ban" {
			rules.Banned = add(add(rules.Banned, callsign), ip)
		} else {
			rules.Banned = remove(remove(rules.Banned, callsign), ip)
		}
	case "disconnect":
		address, err := netip.ParseAddrPort(action.Address)
		if err != nil || action.Minutes < 0 || action.Minutes > maxKickMinutes {
			return View{}, fmt.Errorf("%w: estación o minutos inválidos", ErrInvalid)
		}
		if !m.disconnect(in, address, time.Duration(action.Minutes)*time.Minute, now) {
			return View{}, fmt.Errorf("%w: la estación ya no está conectada", ErrInvalid)
		}
		m.dropCurrent(in)
	case "allow":
		delete(in.kicked, kickKey(callsign, ip))
	default:
		return View{}, fmt.Errorf("%w: acción desconocida", ErrInvalid)
	}

	if !slices.Equal(rules.Muted, previous.Muted) || !slices.Equal(rules.Banned, previous.Banned) {
		if len(rules.Muted)+len(rules.Banned) > maxRules {
			return View{}, fmt.Errorf("%w: demasiadas reglas", ErrInvalid)
		}
		in.rec.Rules = rules
		if err := m.saveConfig(); err != nil {
			in.rec.Rules = previous
			return View{}, err
		}
		m.enforce(in)
		m.dropCurrent(in)
	}
	return in.view(now), nil
}

// Subscribe entrega una copia del tráfico que se oye en la instancia.
func (m *Manager) Subscribe(id string) (<-chan []byte, func(), error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	in := m.find(id)
	if in == nil || in.conn == nil {
		return nil, nil, ErrNotFound
	}
	ch := make(chan []byte, 32)
	in.subs[ch] = struct{}{}
	return ch, func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if _, ok := in.subs[ch]; ok {
			delete(in.subs, ch)
			close(ch)
		}
	}, nil
}

func (m *Manager) saveConfig() error {
	records := make([]record, 0, len(m.instances))
	for _, in := range m.instances {
		records = append(records, in.rec)
	}
	return writeJSON(m.dir, configFile, records)
}

func (m *Manager) saveHeard() {
	if !m.dirty {
		return
	}
	heard := map[string][]Heard{}
	for _, in := range m.instances {
		heard[in.rec.ID] = in.heard
	}
	if err := writeJSON(m.dir, heardFile, heard); err != nil {
		log.Printf("Reflector YSF: no se pudo guardar el historial: %v", err)
		return
	}
	m.dirty = false
}

func readJSON(path string, target any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

func writeJSON(dir, name string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".ysf-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), filepath.Join(dir, name))
}
