package controllers

// Paquete que maneja el historial de conexiones de EchoLink.
// Permite observar cambios en las estaciones activas, leer el historial y completar información de nodos.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// EchoLinkLastHeard representa la información de la última vez que se escuchó un nodo EchoLink.
// Incluye el indicativo, el número de nodo, la hora de desconexión y la duración de la sesión.
type EchoLinkLastHeard struct {
	Callsign       string    `json:"callsign"`
	Node           string    `json:"node,omitempty"`
	DisconnectedAt time.Time `json:"disconnectedAt"`
	Duration       string    `json:"duration"`
}

// echoLinkHistoryFile representa la estructura del archivo de historial de EchoLink.
// Contiene las sesiones activas y la información de la última vez que se escuchó cada nodo.
type echoLinkHistoryFile struct {
	Active    map[string]echoLinkActiveSession `json:"active"`
	LastHeard map[string]EchoLinkLastHeard     `json:"lastHeard"`
}

// echoLinkActiveSession representa una sesión activa de EchoLink.
// Incluye el indicativo, el número de nodo y la hora de conexión.
type echoLinkActiveSession struct {
	Callsign    string    `json:"callsign"`
	Node        string    `json:"node,omitempty"`
	ConnectedAt time.Time `json:"connectedAt"`
}

// echoLinkHistoryStore maneja la lectura y escritura del historial de EchoLink en un archivo.
// Proporciona métodos para observar cambios, leer el historial y completar información de nodos.
type echoLinkHistoryStore struct {
	path string
	mu   sync.Mutex
}

// newEchoLinkHistoryStore crea una nueva instancia de echoLinkHistoryStore con la ruta de archivo proporcionada.
func newEchoLinkHistoryStore(path string) *echoLinkHistoryStore {
	return &echoLinkHistoryStore{path: path}
}

// Observe actualiza el historial de EchoLink con las estaciones actuales y devuelve los cambios en la última vez que se escuchó cada nodo.
func (s *echoLinkHistoryStore) Observe(stations []EchoLinkStation, now time.Time) ([]EchoLinkLastHeard, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, err := s.read()
	if err != nil {
		return nil, err
	}

	current := make(map[string]EchoLinkStation, len(stations))
	for _, station := range stations {
		key := normalizeEchoLinkCallsign(station.User)
		if key != "" {
			current[key] = station
		}
	}

	changed := false
	for key, station := range current {
		if active, exists := state.Active[key]; !exists {
			state.Active[key] = echoLinkActiveSession{
				Callsign: station.User, Node: station.Node, ConnectedAt: now,
			}
			changed = true
		} else if station.Node != "" && active.Node != station.Node {
			active.Node = station.Node
			state.Active[key] = active
			changed = true
		}
	}
	for key, active := range state.Active {
		if _, stillConnected := current[key]; stillConnected {
			continue
		}
		duration := now.Sub(active.ConnectedAt)
		if duration < 0 {
			duration = 0
		}
		state.LastHeard[key] = EchoLinkLastHeard{
			Callsign: active.Callsign, Node: active.Node, DisconnectedAt: now,
			Duration: formatEchoLinkDuration(duration),
		}
		delete(state.Active, key)
		changed = true
	}

	if changed {
		if err := s.write(state); err != nil {
			return echoLinkHistoryRows(state.LastHeard), err
		}
	}
	return echoLinkHistoryRows(state.LastHeard), nil
}

// Read devuelve el historial de EchoLink con la información de la última vez que se escuchó cada nodo.
func (s *echoLinkHistoryStore) Read() ([]EchoLinkLastHeard, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, err := s.read()
	if err != nil {
		return nil, err
	}
	return echoLinkHistoryRows(state.LastHeard), nil
}

// BackfillNodes completa la información de los nodos faltantes utilizando la función de búsqueda proporcionada.
// Devuelve el historial actualizado y un error si ocurre algún problema.
func (s *echoLinkHistoryStore) BackfillNodes(lookup func(string) string) ([]EchoLinkLastHeard, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.read()
	if err != nil {
		return nil, err
	}
	changed := false
	for key, entry := range state.LastHeard {
		if entry.Node == "" {
			if node := lookup(entry.Callsign); node != "" {
				entry.Node = node
				state.LastHeard[key] = entry
				changed = true
			}
		}
	}
	if changed {
		if err := s.write(state); err != nil {
			return echoLinkHistoryRows(state.LastHeard), err
		}
	}
	return echoLinkHistoryRows(state.LastHeard), nil
}

// read lee el archivo de historial de EchoLink y lo decodifica en una estructura de datos.
// Si el archivo no existe, devuelve una estructura vacía.
func (s *echoLinkHistoryStore) read() (echoLinkHistoryFile, error) {
	state := echoLinkHistoryFile{
		Active:    make(map[string]echoLinkActiveSession),
		LastHeard: make(map[string]EchoLinkLastHeard),
	}
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return state, nil
	}
	if err != nil {
		return state, fmt.Errorf("leer historial de EchoLink: %w", err)
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return state, fmt.Errorf("decodificar historial de EchoLink: %w", err)
	}
	if state.Active == nil {
		state.Active = make(map[string]echoLinkActiveSession)
	}
	if state.LastHeard == nil {
		state.LastHeard = make(map[string]EchoLinkLastHeard)
	}
	return state, nil
}

// write escribe el estado actual del historial de EchoLink en el archivo.
// Crea un archivo temporal y lo renombra para garantizar la atomicidad de la operación.
func (s *echoLinkHistoryStore) write(state echoLinkHistoryFile) error {
	directory := filepath.Dir(s.path)
	if err := os.MkdirAll(directory, 0700); err != nil {
		return fmt.Errorf("crear directorio del historial de EchoLink: %w", err)
	}
	data, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("codificar historial de EchoLink: %w", err)
	}
	file, err := os.CreateTemp(directory, ".echolink-history-*")
	if err != nil {
		return fmt.Errorf("crear archivo temporal del historial de EchoLink: %w", err)
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(data); err != nil {
		file.Close()
		return fmt.Errorf("escribir historial de EchoLink: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("sincronizar historial de EchoLink: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("cerrar historial de EchoLink: %w", err)
	}
	if err := os.Rename(file.Name(), s.path); err != nil {
		return fmt.Errorf("guardar historial de EchoLink: %w", err)
	}
	return nil
}

// echoLinkHistoryRows convierte el mapa de historial de EchoLink en una slice ordenada de EchoLinkLastHeard.
// La slice se ordena por tiempo de desconexión (más reciente primero) y luego por indicativo.
func echoLinkHistoryRows(history map[string]EchoLinkLastHeard) []EchoLinkLastHeard {
	rows := make([]EchoLinkLastHeard, 0, len(history))
	for _, entry := range history {
		rows = append(rows, entry)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].DisconnectedAt.Equal(rows[j].DisconnectedAt) {
			return rows[i].Callsign < rows[j].Callsign
		}
		return rows[i].DisconnectedAt.After(rows[j].DisconnectedAt)
	})
	return rows
}

func normalizeEchoLinkCallsign(callsign string) string {
	return strings.ToUpper(strings.TrimSpace(callsign))
}

func formatEchoLinkDuration(duration time.Duration) string {
	totalSeconds := int(duration.Seconds())
	hours := totalSeconds / 3600
	minutes := totalSeconds % 3600 / 60
	seconds := totalSeconds % 60
	if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	}
	if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}
