package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

func TestEchoLinkDirectoryRefreshPreservesHistory(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "echolink_nodes.json")
	directory, err := newEchoLinkNodeDirectory(path)
	if err != nil {
		t.Fatal(err)
	}
	body := `<table><tr><th>Call</th><th>Location</th><th>Status</th><th>Time</th><th>Node</th></tr>
	<tr><td>W1AW-R</td><td>Test &amp; city</td><td>ON</td><td>12:00</td><td>123</td></tr></table>`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()
	if err := directory.refresh(context.Background(), server.Client(), server.URL); err != nil {
		t.Fatal(err)
	}
	body = `<table><tr><th>Call</th><th>Location</th><th>Status</th><th>Time</th><th>Node</th></tr>
	<tr><td>K1ABC</td><td>Elsewhere</td><td>ON</td><td>12:15</td><td>456</td></tr></table>`
	if err := directory.refresh(context.Background(), server.Client(), server.URL); err != nil {
		t.Fatal(err)
	}
	restarted, err := newEchoLinkNodeDirectory(path)
	if err != nil {
		t.Fatal(err)
	}
	if restarted.node("w1aw-r") != "123" || restarted.node("K1ABC") != "456" {
		t.Fatalf("historical nodes not retained: %+v", restarted.byCall)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body = `<html><title>Current Logins</title><p>Temporary error</p></html>`
	if err := directory.refresh(context.Background(), server.Client(), server.URL); err == nil {
		t.Fatal("expected invalid directory response to fail")
	}
	after, err := os.ReadFile(path)
	if err != nil || string(before) != string(after) {
		t.Fatalf("failed refresh changed the catalog: %v", err)
	}
}

func TestEchoLinkNodeNumbersInStatusAndHistory(t *testing.T) {
	dir := t.TempDir()
	command := filepath.Join(dir, "tlbcmd")
	script := "#!/bin/sh\nif [ \"$1\" = users ]; then printf '0\\n1. W1AW T\\n'; else printf 'Uptime: 1 day\\n'; fi\n"
	if err := os.WriteFile(command, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	service := NewReflectorService(ReflectorConfig{
		YSFLogDir: dir, DMRLogDir: dir, EchoLinkCommand: command,
		EchoLinkHistoryFile: filepath.Join(dir, "history.json"),
	})
	service.echoLinkNodes = &echoLinkNodeDirectory{byCall: map[string]echoLinkDirectoryEntry{
		"W1AW": {Node: 123, Callsign: "W1AW"},
	}}
	e := echo.New()
	rec := httptest.NewRecorder()
	if err := service.GetStatus(e.NewContext(httptest.NewRequest("GET", "/", nil), rec)); err != nil {
		t.Fatal(err)
	}
	var response DashboardStatusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.EchoLinkConnectedList) != 1 || response.EchoLinkConnectedList[0].Node != "123" {
		t.Fatalf("connected stations: %+v", response.EchoLinkConnectedList)
	}
	if _, err := service.echoLinkHistory.Observe(nil, time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	rows, err := newEchoLinkHistoryStore(filepath.Join(dir, "history.json")).Read()
	if err != nil || len(rows) != 1 || rows[0].Node != "123" {
		t.Fatalf("saved history: %+v, %v", rows, err)
	}
}

func TestEchoLinkHistoryKeepsAndBackfillsNodes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	store := newEchoLinkHistoryStore(path)
	now := time.Now()
	if _, err := store.Observe([]EchoLinkStation{{User: "W1AW", Node: "123"}, {User: "K1ABC"}}, now); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Observe(nil, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	rows, err := store.BackfillNodes(func(call string) string {
		if strings.EqualFold(call, "K1ABC") {
			return "456"
		}
		return "999"
	})
	if err != nil || len(rows) != 2 || rows[0].Node != "456" || rows[1].Node != "123" {
		t.Fatalf("backfilled history = %+v, error = %v", rows, err)
	}
	rows, err = newEchoLinkHistoryStore(path).Read()
	if err != nil || len(rows) != 2 || rows[0].Node != "456" || rows[1].Node != "123" {
		t.Fatalf("reloaded history = %+v, error = %v", rows, err)
	}
}
