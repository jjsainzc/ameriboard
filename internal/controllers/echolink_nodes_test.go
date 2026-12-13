package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

func TestEchoLinkNodeSearch(t *testing.T) {
	directory := &echoLinkNodeDirectory{byCall: map[string]echoLinkDirectoryEntry{
		"W1AW":   {Node: 123, Callsign: "W1AW", Location: "Quito"},
		"W1AW-R": {Node: 1234, Callsign: "W1AW-R", Location: "Quito"},
		"K1ABC":  {Node: 99, Callsign: "K1ABC", Location: "Quito"},
	}}
	for _, test := range []struct {
		query string
		want  []string
	}{
		{"w1aw", []string{"W1AW", "W1AW-R"}},
		{"123", []string{"W1AW", "W1AW-R"}},
		{"quito", []string{"K1ABC", "W1AW", "W1AW-R"}},
		{"not-found", []string{}},
	} {
		result, err := directory.search(test.query)
		if err != nil || len(result.Entries) != len(test.want) {
			t.Fatalf("search %q: %+v, %v", test.query, result, err)
		}
		for i, entry := range result.Entries {
			if entry.Callsign != test.want[i] {
				t.Errorf("search %q: %+v", test.query, result)
			}
		}
	}
	for i := 0; i < 31; i++ {
		call := fmt.Sprintf("X%02d", i)
		directory.byCall[call] = echoLinkDirectoryEntry{Node: 1000 + i, Callsign: call}
	}
	result, err := directory.search("x")
	if err != nil || len(result.Entries) != 30 || !result.Truncated {
		t.Fatalf("truncated results: %+v, %v", result, err)
	}
	if _, err := directory.search(" "); err == nil {
		t.Fatal("empty search accepted")
	}
	if _, err := (&echoLinkNodeDirectory{}).search("w1aw"); err == nil {
		t.Fatal("unavailable catalog accepted")
	}
}

func TestEchoLinkNodeSearchAction(t *testing.T) {
	service := NewReflectorService(ReflectorConfig{})
	service.echoLinkNodes = &echoLinkNodeDirectory{byCall: map[string]echoLinkDirectoryEntry{
		"W1AW": {Node: 123, Callsign: "W1AW", Location: "Quito", Type: "USER"},
	}}
	output, err := service.ExecuteEchoLinkAction(context.Background(), EchoLinkActionRequest{Action: "node-search", Query: "w1"})
	var result echoLinkNodeSearchResult
	if err != nil || json.Unmarshal([]byte(output), &result) != nil || len(result.Entries) != 1 || result.Entries[0].Node != 123 {
		t.Fatalf("search action: output=%s error=%v", output, err)
	}
}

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

func TestEchoLinkDirectoryRefreshBackfillsSavedHistoryWithoutStatusRequests(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")
	service := NewReflectorService(ReflectorConfig{EchoLinkHistoryFile: path})
	directory, err := newEchoLinkNodeDirectory(filepath.Join(dir, "echolink_nodes.json"))
	if err != nil {
		t.Fatal(err)
	}
	service.echoLinkNodes = directory
	now := time.Now().UTC().Truncate(time.Second)
	stations := []EchoLinkStation{{User: "w1aw-r"}, {User: "K1ABC"}, {User: "KNOWN", Node: "777"}}
	if _, err := service.echoLinkHistory.Observe(stations, now); err != nil {
		t.Fatal(err)
	}
	if _, err := service.echoLinkHistory.Observe(nil, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()
	for _, step := range []struct {
		rows string
		want map[string]string
	}{
		{
			`<tr><td>W1AW-R</td><td>Quito</td><td>ON</td><td>12:00</td><td>123</td></tr>
			<tr><td>KNOWN</td><td>Elsewhere</td><td>ON</td><td>12:00</td><td>999</td></tr>`,
			map[string]string{"w1aw-r": "123", "K1ABC": "", "KNOWN": "777"},
		},
		{
			`<tr><td>K1ABC</td><td>Lima</td><td>ON</td><td>12:15</td><td>456</td></tr>`,
			map[string]string{"w1aw-r": "123", "K1ABC": "456", "KNOWN": "777"},
		},
	} {
		body = `<table><tr><th>Call</th><th>Location</th><th>Status</th><th>Time</th><th>Node</th></tr>` + step.rows + `</table>`
		if err := service.refreshEchoLinkNodes(context.Background(), server.Client(), server.URL); err != nil {
			t.Fatal(err)
		}
		rows, err := newEchoLinkHistoryStore(path).Read()
		if err != nil || len(rows) != len(step.want) {
			t.Fatalf("reloaded history: %+v, %v", rows, err)
		}
		for _, row := range rows {
			if row.Node != step.want[row.Callsign] || !row.DisconnectedAt.Equal(now.Add(time.Minute)) || row.Duration != "1m 0s" {
				t.Fatalf("history changed or node not persisted: %+v", row)
			}
		}
	}
}

func TestEchoLinkDirectoryRefreshReportsHistoryBackfillErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")
	if err := os.WriteFile(path, []byte("invalid-history"), 0o600); err != nil {
		t.Fatal(err)
	}
	service := NewReflectorService(ReflectorConfig{EchoLinkHistoryFile: path})
	directory, err := newEchoLinkNodeDirectory(filepath.Join(dir, "echolink_nodes.json"))
	if err != nil {
		t.Fatal(err)
	}
	service.echoLinkNodes = directory
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<table><tr><th>Call</th><th>Location</th><th>Status</th><th>Time</th><th>Node</th></tr>
		<tr><td>W1AW</td><td>Quito</td><td>ON</td><td>12:00</td><td>123</td></tr></table>`))
	}))
	defer server.Close()
	if err := service.refreshEchoLinkNodes(context.Background(), server.Client(), server.URL); err == nil ||
		!strings.Contains(err.Error(), "historial EchoLink") {
		t.Fatalf("history backfill error not reported: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "invalid-history" {
		t.Fatalf("failed backfill overwrote history: %q, %v", data, err)
	}
}

func TestEchoLinkNodeNumbersInStatusAndHistory(t *testing.T) {
	dir := t.TempDir()
	command := filepath.Join(dir, "tlbcmd")
	script := "#!/bin/sh\nif [ \"$1\" = 'users -T' ]; then printf '0\\n1. W1AW T\\n'; else printf 'Uptime: 1 day\\n'; fi\n"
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

func TestStatusHidesOnlyActiveListenLiveStation(t *testing.T) {
	dir := t.TempDir()
	command := filepath.Join(dir, "tlbcmd")
	script := "#!/bin/sh\nif [ \"$1\" = 'users -T' ]; then printf '1. W1AW T\\n2. AMBL0123ABCD P1\\n3. AMBL0123ABCE P1\\n'; else printf 'Uptime: 1 day\\n'; fi\n"
	if err := os.WriteFile(command, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	service := NewReflectorService(ReflectorConfig{
		YSFLogDir: dir, DMRLogDir: dir, EchoLinkCommand: command,
		EchoLinkHistoryFile: filepath.Join(dir, "history.json"),
	})
	active := "ambl0123abcd"
	service.SetListenLiveStation(func() string { return active })
	request := func() DashboardStatusResponse {
		t.Helper()
		e := echo.New()
		rec := httptest.NewRecorder()
		if err := service.GetStatus(e.NewContext(httptest.NewRequest("GET", "/", nil), rec)); err != nil {
			t.Fatal(err)
		}
		var response DashboardStatusResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		return response
	}
	got := request().EchoLinkConnectedList
	if len(got) != 2 || got[0].User != "W1AW" || got[1].User != "AMBL0123ABCE" || got[1].Number != "2" {
		t.Fatalf("unexpected visible stations: %+v", got)
	}
	calls := 0
	service.SetListenLiveStation(func() string {
		calls++
		if calls == 1 {
			return active
		}
		return ""
	})
	if got = request().EchoLinkConnectedList; len(got) != 2 || got[1].User != "AMBL0123ABCE" {
		t.Fatalf("station became visible during cleanup: %+v", got)
	}
	state, err := service.echoLinkHistory.read()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := state.Active["AMBL0123ABCD"]; ok {
		t.Fatal("listen live station was added to active history")
	}
	if _, ok := state.LastHeard["AMBL0123ABCD"]; ok {
		t.Fatal("listen live station was added to last-heard history")
	}
	active = ""
	service.SetListenLiveStation(func() string { return active })
	if got = request().EchoLinkConnectedList; len(got) != 3 || got[1].User != "AMBL0123ABCD" {
		t.Fatalf("inactive station should not be hidden: %+v", got)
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
