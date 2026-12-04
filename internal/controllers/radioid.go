package controllers

// Paquete que consulta radioid.net para obtener el nombre asociado a un
// indicativo o DMR ID y mantiene un catálogo local persistente, siguiendo el
// mismo patrón que el catálogo de nodos EchoLink. Adaptado del controlador
// GetRadioIDUser de serverutils.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	radioIDLookupURL      = "https://radioid.net/api/users"
	radioIDLookupTimeout  = 10 * time.Second
	radioIDLookupMaxBytes = 1 << 20
	radioIDRetryInterval  = 15 * time.Minute
)

// radioIDUser representa un usuario dentro del arreglo "results" de radioid.net.
type radioIDUser struct {
	Callsign string `json:"callsign"`
	Fname    string `json:"fname"`
	Surname  string `json:"surname"`
	Name     string `json:"name"`
}

// radioIDResponse es la estructura que devuelve el API de radioid.net.
type radioIDResponse struct {
	Count   int           `json:"count"`
	Results []radioIDUser `json:"results"`
}

// radioIDNameEntry es una entrada del catálogo local de nombres.
type radioIDNameEntry struct {
	Callsign string `json:"indicativo"`
	Name     string `json:"nombre"`
}

// radioIDDirectory mantiene en memoria y en disco los nombres conocidos por
// indicativo, consulta radioid.net para los desconocidos y evita repetir
// consultas fallidas durante radioIDRetryInterval.
type radioIDDirectory struct {
	path   string
	url    string
	client *http.Client

	mu       sync.Mutex
	byCall   map[string]string
	failed   map[string]time.Time
	inFlight map[string]struct{}
}

// newRadioIDDirectory carga el catálogo local de nombres desde el archivo
// indicado. Si el archivo no existe o es ilegible, devuelve un catálogo vacío.
func newRadioIDDirectory(path string) *radioIDDirectory {
	d := &radioIDDirectory{
		path:     path,
		byCall:   make(map[string]string),
		failed:   make(map[string]time.Time),
		inFlight: make(map[string]struct{}),
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("No se pudo leer el catálogo de nombres de radioid.net: %v", err)
		}
		return d
	}
	var entries []radioIDNameEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		log.Printf("No se pudo decodificar el catálogo de nombres de radioid.net: %v", err)
		return d
	}
	for _, entry := range entries {
		if key := normalizeRadioIDCallsign(entry.Callsign); key != "" && strings.TrimSpace(entry.Name) != "" {
			d.byCall[key] = strings.TrimSpace(entry.Name)
		}
	}
	return d
}

// normalizeRadioIDCallsign normaliza un indicativo para la búsqueda: mayúsculas,
// sin espacios y sin sufijos tras "/" o "-" (p. ej. HC1LNM-RPT → HC1LNM). Los
// identificadores numéricos (DMR ID) se conservan completos.
func normalizeRadioIDCallsign(callsign string) string {
	value := strings.ToUpper(strings.TrimSpace(callsign))
	if value == "" || value == "—" {
		return ""
	}
	value, _, _ = strings.Cut(value, "/")
	if strings.Trim(value, "0123456789") != "" {
		value, _, _ = strings.Cut(value, "-")
	}
	return strings.TrimSpace(value)
}

// name devuelve el nombre conocido para el indicativo dado o una cadena vacía.
func (d *radioIDDirectory) name(callsign string) string {
	key := normalizeRadioIDCallsign(callsign)
	if key == "" {
		return ""
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.byCall[key]
}

// ensure programa en segundo plano la consulta del nombre si aún no se conoce,
// no está en curso y no falló recientemente.
func (d *radioIDDirectory) ensure(callsign string) {
	key := normalizeRadioIDCallsign(callsign)
	if key == "" {
		return
	}
	d.mu.Lock()
	if _, known := d.byCall[key]; known {
		d.mu.Unlock()
		return
	}
	if last, failed := d.failed[key]; failed && time.Since(last) < radioIDRetryInterval {
		d.mu.Unlock()
		return
	}
	if _, running := d.inFlight[key]; running {
		d.mu.Unlock()
		return
	}
	d.inFlight[key] = struct{}{}
	d.mu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), radioIDLookupTimeout)
		defer cancel()
		d.lookupAndStore(ctx, key)
	}()
}

// lookupAndStore consulta radioid.net y guarda el resultado en el catálogo.
// Las consultas sin resultado o con error se anotan para no repetirlas de
// inmediato.
func (d *radioIDDirectory) lookupAndStore(ctx context.Context, callsign string) {
	key := normalizeRadioIDCallsign(callsign)
	if key == "" {
		return
	}
	name, err := d.lookup(ctx, key)
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.inFlight, key)
	if err != nil || name == "" {
		if err != nil && ctx.Err() == nil {
			log.Printf("No se pudo consultar radioid.net para %s: %v", key, err)
		}
		d.failed[key] = time.Now()
		return
	}
	delete(d.failed, key)
	d.byCall[key] = name
	if err := d.persistLocked(); err != nil {
		log.Printf("No se pudo guardar el catálogo de nombres de radioid.net: %v", err)
	}
}

// lookup consulta el API de radioid.net por indicativo o por DMR ID y devuelve
// el nombre del primer resultado coincidente.
func (d *radioIDDirectory) lookup(ctx context.Context, key string) (string, error) {
	address := d.url
	if address == "" {
		address = radioIDLookupURL
	}
	// Construir el query de forma segura para evitar inyección.
	query := url.Values{}
	if strings.Trim(key, "0123456789") == "" {
		query.Set("id", key)
	} else {
		query.Set("callsign", key)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"?"+query.Encode(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")
	client := d.client
	if client == nil {
		client = &http.Client{Timeout: radioIDLookupTimeout}
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("consultar radioid.net: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("consultar radioid.net: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, radioIDLookupMaxBytes+1))
	if err != nil {
		return "", fmt.Errorf("leer respuesta de radioid.net: %w", err)
	}
	if len(body) > radioIDLookupMaxBytes {
		return "", errors.New("la respuesta de radioid.net supera el tamaño permitido")
	}
	var decoded radioIDResponse
	if err := json.Unmarshal(body, &decoded); err != nil {
		return "", fmt.Errorf("interpretar respuesta de radioid.net: %w", err)
	}
	if decoded.Count == 0 || len(decoded.Results) == 0 {
		return "", nil
	}
	selected := decoded.Results[0]
	for _, result := range decoded.Results {
		if strings.EqualFold(strings.TrimSpace(result.Callsign), key) {
			selected = result
			break
		}
	}
	name := strings.TrimSpace(selected.Fname)
	if name == "" {
		name = strings.TrimSpace(selected.Name)
	}
	return name, nil
}

// persistLocked guarda el catálogo en disco de forma atómica. Debe llamarse
// con el mutex tomado.
func (d *radioIDDirectory) persistLocked() error {
	if d.path == "" {
		return errors.New("no está configurado el archivo del catálogo de radioid.net")
	}
	entries := make([]radioIDNameEntry, 0, len(d.byCall))
	for callsign, name := range d.byCall {
		entries = append(entries, radioIDNameEntry{Callsign: callsign, Name: name})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Callsign < entries[j].Callsign })
	data, err := json.Marshal(entries)
	if err != nil {
		return fmt.Errorf("codificar catálogo de radioid.net: %w", err)
	}
	dir := filepath.Dir(d.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("crear directorio del catálogo de radioid.net: %w", err)
	}
	file, err := os.CreateTemp(dir, ".radioid-names-*")
	if err != nil {
		return fmt.Errorf("crear catálogo temporal de radioid.net: %w", err)
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(data); err != nil {
		file.Close()
		return fmt.Errorf("escribir catálogo de radioid.net: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("cerrar catálogo de radioid.net: %w", err)
	}
	if err := os.Rename(file.Name(), d.path); err != nil {
		return fmt.Errorf("guardar catálogo de radioid.net: %w", err)
	}
	return nil
}
