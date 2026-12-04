package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

func TestRadioIDLookupStoresAndReloadsNames(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Header.Get("Accept") != "application/json" {
			t.Errorf("unexpected Accept header: %q", r.Header.Get("Accept"))
		}
		query := r.URL.Query()
		switch {
		case query.Get("callsign") == "WB4TWQ":
			fmt.Fprint(w, `{"count":1,"results":[{"callsign":"WB4TWQ","fname":"Francisco","surname":"X","name":"X"}]}`)
		case query.Get("id") == "9999":
			fmt.Fprint(w, `{"count":0,"results":[]}`)
		default:
			t.Errorf("unexpected query: %v", query)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	path := filepath.Join(t.TempDir(), "radioid_names.json")
	directory := newRadioIDDirectory(path)
	directory.url, directory.client = server.URL, server.Client()

	// El sufijo tras "-" se elimina para la consulta y la caché.
	directory.lookupAndStore(context.Background(), "WB4TWQ-RPT")
	if got := directory.name("WB4TWQ-RPT"); got != "Francisco" {
		t.Fatalf("name = %q, want Francisco", got)
	}
	if got := directory.name("WB4TWQ"); got != "Francisco" {
		t.Fatalf("base callsign name = %q, want Francisco", got)
	}

	// Los identificadores numéricos se consultan por id; sin resultados se
	// anota el fallo y no se repite la consulta de inmediato.
	directory.lookupAndStore(context.Background(), "9999")
	if got := directory.name("9999"); got != "" {
		t.Fatalf("numeric name = %q, want empty", got)
	}
	before := requests
	directory.ensure("9999")
	time.Sleep(50 * time.Millisecond)
	if requests != before {
		t.Fatalf("failed lookup was retried: %d requests, want %d", requests, before)
	}
	if requests != 2 {
		t.Fatalf("requests = %d, want 2", requests)
	}

	reloaded := newRadioIDDirectory(path)
	if got := reloaded.name("WB4TWQ"); got != "Francisco" {
		t.Fatalf("reloaded catalog lost the name: %q", got)
	}
}

func TestDVSwitchRowsIncludeRadioIDNames(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	dir := t.TempDir()
	namesFile := filepath.Join(dir, "radioid_names.json")
	if err := os.WriteFile(namesFile, []byte(`[{"indicativo":"WB4LA","nombre":"Leonardo"}]`), 0600); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	stamp := func(d time.Duration) string { return now.Add(d).Format("2006-01-02 15:04:05.000") }
	log := fmt.Sprintf(
		"M: %s D-Star, received network header from WB4LA   /     to CQCQCQ   via XLX173 C\n"+
			"M: %s D-Star, received network end of transmission, 8.7 seconds, 0%% packet loss, BER: 0.0%%\n",
		stamp(-20*time.Second), stamp(-8*time.Second),
	)
	if err := os.WriteFile(filepath.Join(dir, "MMDVM_Bridge-"+now.Format("2006-01-02")+".log"), []byte(log), 0600); err != nil {
		t.Fatal(err)
	}

	service := NewReflectorService(ReflectorConfig{
		DMRLogDir: dir, EchoLinkCommand: "/nonexistent/tlbcmd",
		RadioIDNamesFile: namesFile, RadioIDURL: server.URL,
	})
	e := echo.New()
	rec := httptest.NewRecorder()
	if err := service.GetStatus(e.NewContext(httptest.NewRequest("GET", "/", nil), rec)); err != nil {
		t.Fatal(err)
	}
	var response DashboardStatusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.DVSwitchLastTX) != 1 || response.DVSwitchLastTX[0].Name != "Leonardo" {
		t.Fatalf("DVSwitch rows = %+v, want WB4LA with name Leonardo", response.DVSwitchLastTX)
	}
}
