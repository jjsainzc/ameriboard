package profiles

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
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
