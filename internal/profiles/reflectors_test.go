package profiles

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"ameriboard/internal/ysfreflector"

	"github.com/labstack/echo/v4"
)

func TestOwnReflectorAdministrationAndProxy(t *testing.T) {
	store := NewStore(t.TempDir())
	password, err := store.GenerateCredential("admin")
	if err != nil {
		t.Fatal(err)
	}
	remote, err := store.save(Profile{Name: "Remoto", URL: "https://remote.example/ameriboard", Password: "remote-password", Visible: true}, "")
	if err != nil {
		t.Fatal(err)
	}
	manager, err := ysfreflector.NewManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(manager.Close)
	h := NewHandler(store)
	h.SetYSFReflectors(manager)
	h.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		_, sent, _ := r.BasicAuth()
		if r.URL.String() != "https://remote.example/ameriboard/api/admin/reflectors/0123456789ab/action" || sent != "remote-password" {
			t.Errorf("unexpected remote request: %s", r.URL)
		}
		return &http.Response{StatusCode: 401, Body: io.NopCloser(strings.NewReader(`{}`)), Header: make(http.Header)}, nil
	})
	e := echo.New()
	h.Register(e.Group(""), "", func(c echo.Context) error { return c.NoContent(200) })
	request := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "https://local.example"+path, strings.NewReader(body))
		req.Header.Set("Origin", "https://local.example")
		req.Header.Set("X-Ameriboard-Request", "1")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec
	}
	probe, err := net.ListenUDP("udp", &net.UDPAddr{})
	if err != nil {
		t.Fatal(err)
	}
	port := probe.LocalAddr().(*net.UDPAddr).Port
	probe.Close()
	config := `{"name":"SALA","port":` + strconv.Itoa(port) + `,"enabled":true}`

	for _, path := range []string{"/api/admin/reflectors", "/api/admin/reflectors/0123456789ab/action", "/api/profiles/" + remote.ID + "/reflectors/0123456789ab/action"} {
		if rec := request("POST", path, config, nil); rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s sin sesión: %d", path, rec.Code)
		}
	}

	login := request("POST", "/api/admin/login", `{"password":"`+password+`"}`, nil)
	cookie := login.Result().Cookies()[0]
	created := request("POST", "/api/admin/reflectors", config, cookie)
	var view ysfreflector.View
	if created.Code != 200 || json.Unmarshal(created.Body.Bytes(), &view) != nil || view.ID == "" {
		t.Fatalf("alta: %d %s", created.Code, created.Body)
	}
	if rec := request("POST", "/api/admin/reflectors", config, cookie); rec.Code != 400 || !strings.Contains(rec.Body.String(), "puerto") {
		t.Fatalf("puerto repetido: %d %s", rec.Code, rec.Body)
	}
	// Así llega el GET de un navegador: con la cookie, pero sin Origin.
	browserList := httptest.NewRequest(http.MethodGet, "https://local.example/api/admin/reflectors", nil)
	browserList.AddCookie(cookie)
	listed := httptest.NewRecorder()
	e.ServeHTTP(listed, browserList)
	if listed.Code != http.StatusOK {
		t.Fatalf("lista sin Origin: %d", listed.Code)
	}
	banned := request("POST", "/api/admin/reflectors/"+view.ID+"/action", `{"action":"ban","callsign":"hc1aaa"}`, cookie)
	if banned.Code != 200 || !strings.Contains(banned.Body.String(), "HC1AAA") {
		t.Fatalf("baneo: %d %s", banned.Code, banned.Body)
	}
	proxied := request("POST", "/api/profiles/"+remote.ID+"/reflectors/0123456789ab/action", `{"action":"rules"}`, cookie)
	if proxied.Code != http.StatusBadGateway {
		t.Fatalf("un 401 remoto debe convertirse en 502: %d", proxied.Code)
	}
	if rec := request("DELETE", "/api/admin/reflectors/"+view.ID, "", cookie); rec.Code != http.StatusNoContent {
		t.Fatalf("borrado: %d", rec.Code)
	}
}

func TestRemoteReflectorCRUDProxy(t *testing.T) {
	store := NewStore(t.TempDir())
	password, err := store.GenerateCredential("admin")
	if err != nil {
		t.Fatal(err)
	}
	const remotePassword = "remote-admin-password"
	profile, err := store.save(Profile{
		Name: "Remoto", URL: "https://remote.example/ameriboard", Password: remotePassword, Visible: true,
	}, "")
	if err != nil {
		t.Fatal(err)
	}

	var methods []string
	h := NewHandler(store)
	h.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://remote.example/ameriboard/api/admin/reflectors" &&
			r.URL.String() != "https://remote.example/ameriboard/api/admin/reflectors/0123456789ab" {
			t.Errorf("unexpected remote URL: %s", r.URL)
		}
		if _, sent, ok := r.BasicAuth(); !ok || sent != remotePassword {
			t.Errorf("remote authorization = %q, present=%v", sent, ok)
		}
		methods = append(methods, r.Method)
		switch r.Method {
		case http.MethodGet:
			return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`[]`))}, nil
		case http.MethodPost, http.MethodPut:
			var cfg ysfreflector.Config
			if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil || cfg.Name != "GO-SALA" {
				t.Errorf("remote reflector config = %+v, %v", cfg, err)
			}
			if r.Method == http.MethodPut && cfg.ID != "0123456789ab" {
				t.Errorf("remote update ID = %q", cfg.ID)
			}
			body := `{"id":"0123456789ab","name":"GO-SALA"}`
			return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
		case http.MethodDelete:
			return &http.Response{StatusCode: http.StatusNoContent, Header: make(http.Header), Body: http.NoBody}, nil
		default:
			t.Errorf("unexpected method %s", r.Method)
			return nil, fmt.Errorf("unexpected method %s", r.Method)
		}
	})

	e := echo.New()
	h.Register(e.Group(""), "", func(c echo.Context) error { return c.NoContent(http.StatusOK) })
	request := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "https://local.example"+path, strings.NewReader(body))
		if method != http.MethodGet {
			req.Header.Set("Origin", "https://local.example")
		}
		req.Header.Set("X-Ameriboard-Request", "1")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec
	}
	base := "/api/profiles/" + profile.ID + "/reflectors"
	if got := request(http.MethodGet, base, "", nil); got.Code != http.StatusUnauthorized || len(methods) != 0 {
		t.Fatalf("remote reflector list without admin login: status=%d calls=%v", got.Code, methods)
	}
	login := request(http.MethodPost, "/api/admin/login", `{"password":"`+password+`"}`, nil)
	if login.Code != http.StatusNoContent || len(login.Result().Cookies()) == 0 {
		t.Fatalf("admin login: %d %s", login.Code, login.Body)
	}
	cookie := login.Result().Cookies()[0]

	if got := request(http.MethodGet, base, "", cookie); got.Code != http.StatusOK || !strings.Contains(got.Body.String(), "[]") {
		t.Fatalf("remote reflector list: %d %s", got.Code, got.Body)
	}
	config := `{"name":"GO-SALA","port":42002,"enabled":true}`
	if got := request(http.MethodPost, base, config, cookie); got.Code != http.StatusOK {
		t.Fatalf("remote reflector create: %d %s", got.Code, got.Body)
	}
	if got := request(http.MethodPut, base+"/0123456789ab", config, cookie); got.Code != http.StatusOK {
		t.Fatalf("remote reflector update: %d %s", got.Code, got.Body)
	}
	if got := request(http.MethodDelete, base+"/0123456789ab", "", cookie); got.Code != http.StatusNoContent {
		t.Fatalf("remote reflector delete: %d %s", got.Code, got.Body)
	}
	if !slices.Equal(methods, []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete}) {
		t.Fatalf("remote request methods: %v", methods)
	}
}
