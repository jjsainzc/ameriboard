package controllers

// Paquete que maneja el directorio de nodos EchoLink y la búsqueda de nodos.
// Permite cargar el catálogo de nodos, buscar nodos por indicativo y mantener un índice rápido por indicativo.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"ameriboard/internal/monitoring"

	"golang.org/x/net/html"
)

const echoLinkDirectoryURL = "https://www.echolink.org/logins.jsp"
const echoLinkDirectoryInterval = 15 * time.Minute
const echoLinkNodeSearchLimit = 30

var errEchoLinkDirectoryUnavailable = errors.New("el catálogo de nodos EchoLink aún no está disponible")

// echoLinkDirectoryEntry representa una entrada en el catálogo de nodos EchoLink.
// Contiene información sobre el nodo, su indicativo, tipo, ubicación, estado y hora UTC.
type echoLinkDirectoryEntry struct {
	Node     int    `json:"nodo"`
	Callsign string `json:"indicativo"`
	Type     string `json:"tipo"`
	Location string `json:"ubicacion"`
	Status   string `json:"estado"`
	UTCTime  string `json:"hora_utc"`
}

// echoLinkNodeDirectory representa un directorio de nodos EchoLink en memoria.
// Permite buscar nodos por indicativo y mantener un índice rápido por indicativo.
type echoLinkNodeDirectory struct {
	path         string
	mu           sync.RWMutex
	byCall       map[string]echoLinkDirectoryEntry
	lookupURL    string
	lookupClient *http.Client
}

// newEchoLinkNodeDirectory crea un nuevo directorio de nodos EchoLink a partir del archivo especificado.
// Si el archivo no existe, se devuelve un directorio vacío.
func newEchoLinkNodeDirectory(path string) (*echoLinkNodeDirectory, error) {
	d := &echoLinkNodeDirectory{path: path, byCall: make(map[string]echoLinkDirectoryEntry)}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return d, nil
	}
	if err != nil {
		return nil, fmt.Errorf("leer catálogo de nodos EchoLink: %w", err)
	}
	var entries []echoLinkDirectoryEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("decodificar catálogo de nodos EchoLink: %w", err)
	}
	for _, entry := range entries {
		if key := normalizeEchoLinkCallsign(entry.Callsign); key != "" && entry.Node > 0 {
			d.byCall[key] = entry
		}
	}
	return d, nil
}

// node devuelve el número de nodo correspondiente al indicativo dado.
// Si no se encuentra el indicativo, devuelve una cadena vacía.
func (d *echoLinkNodeDirectory) node(callsign string) string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if entry, ok := d.byCall[normalizeEchoLinkCallsign(callsign)]; ok {
		return strconv.Itoa(entry.Node)
	}
	return ""
}

// echoLinkNodeSearchResult representa el resultado de una búsqueda de nodos EchoLink.
// Contiene las entradas encontradas y un indicador de si los resultados fueron truncados.
type echoLinkNodeSearchResult struct {
	Entries   []echoLinkDirectoryEntry `json:"entries"`
	Truncated bool                     `json:"truncated"`
}

// search realiza una búsqueda de nodos EchoLink que coincidan con la consulta dada.
// Devuelve los resultados encontrados y un error si ocurre algún problema.
func (d *echoLinkNodeDirectory) search(query string) (echoLinkNodeSearchResult, error) {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" || len(query) > 120 {
		return echoLinkNodeSearchResult{}, errors.New("escribe una búsqueda de hasta 120 bytes")
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if len(d.byCall) == 0 {
		return echoLinkNodeSearchResult{}, errEchoLinkDirectoryUnavailable
	}
	entries := make([]echoLinkDirectoryEntry, 0)
	for _, entry := range d.byCall {
		if strings.Contains(strings.ToLower(entry.Callsign), query) ||
			strings.Contains(strconv.Itoa(entry.Node), query) ||
			strings.Contains(strings.ToLower(entry.Location), query) {
			entries = append(entries, entry)
		}
	}
	rank := func(entry echoLinkDirectoryEntry) int {
		call := strings.ToLower(entry.Callsign)
		node := strconv.Itoa(entry.Node)
		switch {
		case call == query || node == query:
			return 0
		case strings.HasPrefix(call, query) || strings.HasPrefix(node, query):
			return 1
		default:
			return 2
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		if a, b := rank(entries[i]), rank(entries[j]); a != b {
			return a < b
		}
		if entries[i].Callsign == entries[j].Callsign {
			return entries[i].Node < entries[j].Node
		}
		return entries[i].Callsign < entries[j].Callsign
	})
	result := echoLinkNodeSearchResult{Entries: entries, Truncated: len(entries) > echoLinkNodeSearchLimit}
	if result.Truncated {
		result.Entries = entries[:echoLinkNodeSearchLimit]
	}
	return result, nil
}

// parseEchoLinkDirectory analiza el contenido HTML del directorio EchoLink y devuelve las entradas encontradas.
// Devuelve un error si no se pueden encontrar nodos válidos en el directorio.
func parseEchoLinkDirectory(r io.Reader) ([]echoLinkDirectoryEntry, error) {
	tokenizer := html.NewTokenizer(r)
	var entries []echoLinkDirectoryEntry
	var cells []string
	var text strings.Builder
	inCell, header, validTable := false, false, false
	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			if err := tokenizer.Err(); err != io.EOF {
				return nil, err
			}
			if len(entries) == 0 {
				return nil, errors.New("el directorio EchoLink no contiene nodos válidos")
			}
			return entries, nil
		case html.StartTagToken:
			token := tokenizer.Token()
			switch token.Data {
			case "table":
				validTable = false
			case "tr":
				cells, header = nil, false
			case "td", "th":
				inCell = true
				header = header || token.Data == "th"
				text.Reset()
			}
		case html.TextToken:
			if inCell {
				text.Write(tokenizer.Text())
			}
		case html.EndTagToken:
			token := tokenizer.Token()
			switch token.Data {
			case "td", "th":
				if inCell {
					cells = append(cells, strings.TrimSpace(text.String()))
					inCell = false
				}
			case "tr":
				if header && len(cells) >= 5 && strings.EqualFold(cells[0], "Call") &&
					strings.EqualFold(cells[4], "Node") {
					validTable = true
				} else if validTable && !header && len(cells) == 5 {
					node, err := strconv.Atoi(cells[4])
					if err != nil || node <= 0 || strings.TrimSpace(cells[0]) == "" {
						continue
					}
					call := normalizeEchoLinkCallsign(cells[0])
					entries = append(entries, echoLinkDirectoryEntry{node, call, echoLinkCallsignType(call), cells[1], cells[2], cells[3]})
				}
			}
		}
	}
}

// refresh descarga y actualiza el directorio EchoLink desde la URL especificada.
// Utiliza el cliente HTTP proporcionado y actualiza el directorio en memoria.
// Devuelve un error si ocurre algún problema durante la descarga o el procesamiento.
func (d *echoLinkNodeDirectory) refresh(ctx context.Context, client *http.Client, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("descargar directorio EchoLink: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("descargar directorio EchoLink: HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, (10<<20)+1))
	if err != nil {
		return fmt.Errorf("leer directorio EchoLink: %w", err)
	}
	if len(data) > 10<<20 {
		return errors.New("el directorio EchoLink supera el tamaño permitido")
	}
	entries, err := parseEchoLinkDirectory(strings.NewReader(string(data)))
	if err != nil {
		return fmt.Errorf("procesar directorio EchoLink: %w", err)
	}
	return d.merge(entries, true)
}

// merge combina las entradas proporcionadas con el directorio existente.
// Si overwrite es verdadero, las entradas existentes se sobrescriben.
// Devuelve un error si no está configurado el archivo del catálogo EchoLink.
func (d *echoLinkNodeDirectory) merge(entries []echoLinkDirectoryEntry, overwrite bool) error {
	if d.path == "" {
		return errors.New("no está configurado el archivo del catálogo EchoLink")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	merged := make(map[string]echoLinkDirectoryEntry, len(d.byCall)+len(entries))
	for key, entry := range d.byCall {
		merged[key] = entry
	}
	for _, entry := range entries {
		key := normalizeEchoLinkCallsign(entry.Callsign)
		if _, exists := merged[key]; overwrite || !exists {
			merged[key] = entry
		}
	}
	all := make([]echoLinkDirectoryEntry, 0, len(merged))
	for _, entry := range merged {
		all = append(all, entry)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Callsign < all[j].Callsign })
	data, err := json.Marshal(all)
	if err != nil {
		return fmt.Errorf("codificar catálogo EchoLink: %w", err)
	}
	dir := filepath.Dir(d.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("crear directorio del catálogo EchoLink: %w", err)
	}
	file, err := os.CreateTemp(dir, ".echolink-nodes-*")
	if err != nil {
		return fmt.Errorf("crear catálogo temporal EchoLink: %w", err)
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(data); err != nil {
		file.Close()
		return fmt.Errorf("escribir catálogo EchoLink: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("cerrar catálogo EchoLink: %w", err)
	}
	if err := os.Rename(file.Name(), d.path); err != nil {
		return fmt.Errorf("guardar catálogo EchoLink: %w", err)
	}
	d.byCall = merged
	return nil
}

// refreshEchoLinkNodes actualiza el directorio EchoLink y completa el historial si está habilitado.
// Devuelve un error si ocurre algún problema durante la actualización.
func (s *ReflectorService) refreshEchoLinkNodes(ctx context.Context, client *http.Client, url string) error {
	if err := s.echoLinkNodes.refresh(ctx, client, url); err != nil {
		return err
	}
	if s.echoLinkHistory != nil {
		if _, err := s.echoLinkHistory.BackfillNodes(s.echoLinkNodes.node); err != nil {
			return fmt.Errorf("completar números del historial EchoLink: %w", err)
		}
	}
	return nil
}

// StartEchoLinkNodeRefresh carga el catálogo existente y lo actualiza hasta que ctx sea cancelado.
// Devuelve un canal que se cierra cuando se detiene la actualización y un error si ocurre algún problema al iniciar.
func (s *ReflectorService) StartEchoLinkNodeRefresh(ctx context.Context) (<-chan struct{}, error) {
	d, err := newEchoLinkNodeDirectory(s.cfg.EchoLinkNodesFile)
	if err != nil {
		return nil, err
	}
	s.echoLinkNodes = d
	done := make(chan struct{})
	go func() {
		defer close(done)
		client := &http.Client{Timeout: 30 * time.Second}
		ticker := time.NewTicker(echoLinkDirectoryInterval)
		defer ticker.Stop()
		for {
			s.mu.RLock()
			enabled := monitoring.Resolve(s.cfg.Monitoring).EchoLink
			s.mu.RUnlock()
			if enabled {
				if err := s.refreshEchoLinkNodes(ctx, client, echoLinkDirectoryURL); err != nil && ctx.Err() == nil {
					log.Printf("No se pudo completar la actualización de nodos EchoLink: %v", err)
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return done, nil
}
