package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEchoLinkSearchFallbackAction(t *testing.T) {
	requests := 0
	var query string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.UserAgent() != "Mozilla/5.0" {
			t.Errorf("unexpected user agent: %q", r.UserAgent())
		}
		switch r.Method {
		case http.MethodGet:
			fmt.Fprint(w, `<input name="actual_field" TYPE="TEXT">`)
		case http.MethodPost:
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			query = r.Form.Get("actual_field")
			call, node := "*test-net*", 12345
			if query == "OFFLINE-R" {
				call, node = "OFFLINE-R", 654321
			} else if query == "12345" {
				call = "W1AW"
			}
			fmt.Fprintf(w, `<table><tr><td>irrelevant</td><td>123</td></tr></table>
				<table><tr><th>Callsign</th><th>Node Number</th></tr>
				<tr><td><b>%s</b></td><td>%d</td></tr></table>`, call, node)
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	}))
	defer server.Close()
	for _, q := range []string{"*test&net*", "12345", "OFFLINE-R"} {
		path := filepath.Join(t.TempDir(), "nodes.json")
		directory := &echoLinkNodeDirectory{path: path, lookupURL: server.URL, lookupClient: server.Client(), byCall: map[string]echoLinkDirectoryEntry{
			"LOCAL": {Node: 123, Callsign: "LOCAL", Location: "Quito"},
		}}
		service := NewReflectorService(ReflectorConfig{})
		service.echoLinkNodes = directory
		before := requests
		output, err := service.ExecuteEchoLinkAction(context.Background(), EchoLinkActionRequest{Action: "node-search", Query: q})
		var result echoLinkNodeSearchResult
		if err != nil || json.Unmarshal([]byte(output), &result) != nil || len(result.Entries) != 1 {
			t.Fatalf("query %q: output=%s error=%v", q, output, err)
		}
		entry := result.Entries[0]
		wantCall, wantNode, wantType := "*TEST-NET*", 12345, "CONFERENCE"
		if q == "OFFLINE-R" {
			wantCall, wantNode, wantType = "OFFLINE-R", 654321, "REPEATER"
		} else if q == "12345" {
			wantCall, wantType = "W1AW", "USER"
		}
		if query != q || entry.Node != wantNode || entry.Callsign != wantCall || entry.Type != wantType || entry.Location != "" || entry.Status != "" {
			t.Fatalf("query %q: submitted=%q entry=%+v", q, query, entry)
		}
		reloaded, err := newEchoLinkNodeDirectory(path)
		if err != nil || reloaded.node(entry.Callsign) != fmt.Sprint(wantNode) || reloaded.node("LOCAL") != "123" {
			t.Fatalf("reloaded catalog lost callsign or node: %+v, %v", reloaded, err)
		}
		reloaded.lookupURL, reloaded.lookupClient = server.URL, server.Client()
		service.echoLinkNodes = reloaded
		if _, err := service.ExecuteEchoLinkAction(context.Background(), EchoLinkActionRequest{Action: "node-search", Query: entry.Callsign}); err != nil || requests != before+2 {
			t.Fatalf("reloaded match must stay local: %v, %d", err, requests)
		}
		_, err = service.ExecuteEchoLinkAction(context.Background(), EchoLinkActionRequest{Action: "node-search", Query: "quito"})
		if err != nil || requests != before+2 {
			t.Fatalf("local match must not query remotely: %v, %d", err, requests)
		}
		for _, invalid := range []string{" ", strings.Repeat("x", 121)} {
			if _, err := service.ExecuteEchoLinkAction(context.Background(), EchoLinkActionRequest{Action: "node-search", Query: invalid}); err == nil || requests != before+2 {
				t.Fatalf("invalid query %q: %v", invalid, err)
			}
		}
	}
}

func TestEchoLinkLookupNoMatchAndTypes(t *testing.T) {
	for _, tc := range []struct {
		body string
		want []echoLinkDirectoryEntry
	}{
		{`<p>We found no match in our system for TEST.</p>`, []echoLinkDirectoryEntry{}},
		{`<table><tr><th>Callsign</th><th>Node Number</th></tr>
		<tr><td>w1aw-r</td><td>123</td></tr><tr><td>K1ABC-L</td><td>456</td></tr>
		<tr><td>W1AW</td><td>789</td></tr></table>`, []echoLinkDirectoryEntry{
			{Node: 123, Callsign: "W1AW-R", Type: "REPEATER"},
			{Node: 456, Callsign: "K1ABC-L", Type: "LINK"},
			{Node: 789, Callsign: "W1AW", Type: "USER"},
		}},
	} {
		result, err := parseEchoLinkLookup(tc.body)
		if err != nil || result.Entries == nil || len(result.Entries) != len(tc.want) {
			t.Fatalf("result=%+v error=%v", result, err)
		}
		for i := range tc.want {
			if result.Entries[i] != tc.want[i] {
				t.Errorf("result=%+v want=%+v", result.Entries[i], tc.want[i])
			}
		}
	}
}

func TestEchoLinkLookupInvalidAndTruncated(t *testing.T) {
	for _, body := range []string{
		`<html>temporary failure</html>`,
		`<table><tr><th>Callsign</th><th>Node Number</th></tr></table>`,
		`<table><tr><th>Callsign</th><th>Node Number</th></tr><tr><td>W1AW</td><td>unknown</td></tr></table>`,
		`<table><tr><th>Callsign</th><th>Node Number</th></tr><tr><td>W1AW</td><td>+123</td></tr></table>`,
		`<table><tr><th>Callsign</th><th>Node Number</th></tr><tr><td>W1AW</td><td>9007199254740992</td></tr></table>`,
	} {
		if _, err := parseEchoLinkLookup(body); err == nil {
			t.Fatalf("invalid response accepted: %s", body)
		}
	}
	var body strings.Builder
	body.WriteString(`<table><tr><th>Callsign</th><th>Node Number</th></tr>`)
	for i := 1; i <= 31; i++ {
		fmt.Fprintf(&body, `<tr><td>W%d</td><td>%d</td></tr>`, i, i)
	}
	body.WriteString(`</table>`)
	result, err := parseEchoLinkLookup(body.String())
	if err != nil || len(result.Entries) != 30 || !result.Truncated {
		t.Fatalf("result=%+v error=%v", result, err)
	}
}

func TestEchoLinkLookupFailures(t *testing.T) {
	for _, tc := range []struct {
		name, get, post string
		status          int
	}{
		{"get error", "", "", http.StatusBadGateway},
		{"post error", `<input type=text name=call>`, "", http.StatusBadGateway},
		{"get too large", strings.Repeat("x", echoLinkLookupMaxBytes+1), "", 0},
		{"post too large", `<input type=text name=call>`, strings.Repeat("x", echoLinkLookupMaxBytes+1), 0},
		{"invalid post", `<input type=text name=call>`, "unavailable", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.status != 0 && ((r.Method == http.MethodGet && tc.get == "") || r.Method == http.MethodPost) {
					w.WriteHeader(tc.status)
					return
				}
				if r.Method == http.MethodGet {
					fmt.Fprint(w, tc.get)
				} else {
					fmt.Fprint(w, tc.post)
				}
			}))
			defer server.Close()
			d := &echoLinkNodeDirectory{lookupURL: server.URL, lookupClient: server.Client()}
			if _, err := d.searchWithFallback(context.Background(), "W1AW"); err == nil || !strings.Contains(err.Error(), "respaldo") {
				t.Fatalf("expected fallback error, got %v", err)
			}
		})
	}
}

func TestEchoLinkLookupDefaultFieldAndCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			fmt.Fprint(w, `<html>no text field</html>`)
			return
		}
		if err := r.ParseForm(); err != nil || r.Form.Get("sel") != "W1AW" {
			t.Errorf("fallback field: %v, %v", r.Form, err)
		}
		fmt.Fprint(w, `<p>We found no match in our system for W1AW.</p>`)
	}))
	defer server.Close()
	d := &echoLinkNodeDirectory{lookupURL: server.URL, lookupClient: server.Client()}
	result, err := d.searchWithFallback(context.Background(), "W1AW")
	if err != nil || result.Entries == nil || len(result.Entries) != 0 {
		t.Fatalf("result=%+v error=%v", result, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	<-ctx.Done()
	if _, err := d.searchWithFallback(ctx, "W1AW"); err == nil || !strings.Contains(err.Error(), "deadline exceeded") {
		t.Fatalf("deadline not propagated: %v", err)
	}
}

func TestEchoLinkLookupCancelsSlowPost(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			fmt.Fprint(w, `<input type=text name=call>`)
			return
		}
		_, _ = io.Copy(io.Discard, r.Body)
		<-r.Context().Done()
	}))
	defer server.Close()
	d := &echoLinkNodeDirectory{lookupURL: server.URL, lookupClient: server.Client()}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := d.searchWithFallback(ctx, "W1AW"); err == nil || !strings.Contains(err.Error(), "deadline exceeded") {
		t.Fatalf("slow lookup should time out: %v", err)
	}
}

func TestEchoLinkLookupReportsPersistenceFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			fmt.Fprint(w, `<input type=text name=call>`)
		} else {
			fmt.Fprint(w, `<table><tr><th>Callsign</th><th>Node Number</th></tr><tr><td>W1AW</td><td>123</td></tr></table>`)
		}
	}))
	defer server.Close()
	d := &echoLinkNodeDirectory{lookupURL: server.URL, lookupClient: server.Client()}
	if _, err := d.searchWithFallback(context.Background(), "W1AW"); err == nil || !strings.Contains(err.Error(), "guardar resultados") {
		t.Fatalf("persistence failure not reported: %v", err)
	}
	if d.node("W1AW") != "" {
		t.Fatal("failed save changed the catalog")
	}
}

func TestEchoLinkLookupMergeKeepsExistingEntry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nodes.json")
	original := echoLinkDirectoryEntry{Node: 123, Callsign: "W1AW", Location: "Quito", Status: "ON"}
	d := &echoLinkNodeDirectory{path: path, byCall: map[string]echoLinkDirectoryEntry{"W1AW": original}}
	if err := d.merge([]echoLinkDirectoryEntry{{Node: 456, Callsign: "W1AW", Type: "USER"}}, false); err != nil {
		t.Fatal(err)
	}
	reloaded, err := newEchoLinkNodeDirectory(path)
	if err != nil || reloaded.byCall["W1AW"] != original {
		t.Fatalf("existing entry changed: %+v, %v", reloaded, err)
	}
}
