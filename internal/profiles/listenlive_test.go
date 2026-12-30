package profiles

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ameriboard/internal/listenlive"
	"ameriboard/internal/monitoring"
	"ameriboard/internal/reflectorlive"

	"github.com/labstack/echo/v4"
)

func TestLocalPYSFLiveStatusIsIndependent(t *testing.T) {
	h := NewHandler(NewStore(t.TempDir()))
	h.SetYSFLive(reflectorlive.NewYSF("unused"))
	e := echo.New()
	h.Register(e.Group(""), "", func(c echo.Context) error { return c.NoContent(200) })
	check := func(path string, want int) {
		t.Helper()
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != want {
			t.Fatalf("%s returned %d, want %d", path, rec.Code, want)
		}
	}
	check("/api/ysf-listen-live/status", http.StatusOK)
	check("/api/pysf-listen-live/status", http.StatusServiceUnavailable)
	check("/api/pysf-listen-live", http.StatusServiceUnavailable)
	h.SetPYSFLive(reflectorlive.NewPYSF("unused", "unused"))
	check("/api/pysf-listen-live/status", http.StatusOK)
	h.mainSettings.Monitoring = &monitoring.Options{NXDN: true}
	check("/api/pysf-listen-live/status", http.StatusNotFound)
	check("/api/pysf-listen-live", http.StatusNotFound)
}

func TestOwnReflectorListenLiveStatusDoesNotRequireYSFMonitoring(t *testing.T) {
	h := NewHandler(NewStore(t.TempDir()))
	h.mainSettings.Monitoring = &monitoring.Options{}
	h.SetYSFReflectorsLive(reflectorlive.NewRelays(func(string) (<-chan []byte, func(), error) {
		return nil, func() {}, nil
	}))
	e := echo.New()
	h.Register(e.Group(""), "", func(c echo.Context) error { return c.NoContent(http.StatusOK) })

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/reflectors/0123456789ab/listen-live/status", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("own reflector status returned %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
}

func TestDVSwitchLiveProxyAndMonitoring(t *testing.T) {
	store := NewStore(t.TempDir())
	visible, err := store.save(Profile{Name: "Público", URL: "https://remote.example/ameriboard", Password: "test-password", Visible: true}, "")
	if err != nil {
		t.Fatal(err)
	}
	disabled, err := store.save(Profile{Name: "Sin DVSwitch", URL: "https://remote.example/ameriboard", Password: "test-password", Visible: true, Monitoring: &monitoring.Options{YSF: true}}, "")
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(store)
	requests := 0
	h.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		if !strings.HasPrefix(r.URL.String(), "https://remote.example/ameriboard/api/dvswitch-listen-live") {
			t.Errorf("unexpected request: %s", r.URL)
		}
		body := "pcm"
		if strings.HasSuffix(r.URL.Path, "/status") {
			body = `{"active":true}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	e := echo.New()
	h.Register(e.Group(""), "", func(c echo.Context) error { return c.NoContent(200) })
	for _, suffix := range []string{"", "/status"} {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest("GET", "/api/profiles/"+disabled.ID+"/dvswitch-listen-live"+suffix, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("disabled DVSwitch returned %d", rec.Code)
		}
	}
	if requests != 0 {
		t.Fatal("disabled profile contacted remote")
	}
	for suffix, want := range map[string]string{"": "pcm", "/status": `{"active":true}`} {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest("GET", "/api/profiles/"+visible.ID+"/dvswitch-listen-live"+suffix, nil))
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != want {
			t.Fatalf("DVSwitch proxy %s: %d %q", suffix, rec.Code, rec.Body.String())
		}
	}
}

func TestProfileOwnReflectorListenLiveStatusDoesNotRequireYSFMonitoring(t *testing.T) {
	store := NewStore(t.TempDir())
	profile, err := store.save(Profile{
		Name: "Reflector propio remoto", URL: "https://remote.example/ameriboard", Password: "test-password", Visible: true,
		Monitoring: &monitoring.Options{},
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(store)
	h.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		want := "https://remote.example/ameriboard/api/reflectors/0123456789ab/listen-live/status"
		if r.URL.String() != want {
			t.Errorf("unexpected remote request: %s", r.URL)
		}
		return &http.Response{
			StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"active":false}`)),
			Header: make(http.Header),
		}, nil
	})
	e := echo.New()
	h.Register(e.Group(""), "", func(c echo.Context) error { return c.NoContent(http.StatusOK) })

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet,
		"/api/profiles/"+profile.ID+"/reflectors/0123456789ab/listen-live/status", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("remote own reflector status returned %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
}

func TestListenLiveStatus(t *testing.T) {
	store := NewStore(t.TempDir())
	hidden, err := store.save(Profile{Name: "Privado", URL: "https://remote.example/ameriboard", Password: "test-password", Visible: false}, "")
	if err != nil {
		t.Fatal(err)
	}
	visible, err := store.save(Profile{Name: "Público", URL: "https://remote.example/ameriboard", Password: "test-password", Visible: true}, "")
	if err != nil {
		t.Fatal(err)
	}
	disabled, err := store.save(Profile{Name: "Sin EchoLink", URL: "https://remote.example/ameriboard", Password: "test-password", Visible: true, Monitoring: &monitoring.Options{}}, "")
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(store)
	service, err := listenlive.New(34140, "true")
	if err != nil {
		t.Fatal(err)
	}
	h.SetListenLive(service)
	remoteBody := `{"active":true}`
	requests := 0
	h.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		if r.URL.String() != "https://remote.example/ameriboard/api/listen-live/status" {
			t.Errorf("unexpected request: %s", r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(remoteBody)), Header: make(http.Header)}, nil
	})
	e := echo.New()
	h.Register(e.Group(""), "", func(c echo.Context) error { return c.NoContent(200) })
	request := func(path string, cookie *http.Cookie) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		e.ServeHTTP(rec, req)
		return rec
	}
	local := request("/api/listen-live/status", nil)
	if local.Code != 200 || strings.TrimSpace(local.Body.String()) != `{"active":false}` || local.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("local status: %d %q", local.Code, local.Body.String())
	}
	for _, id := range []string{hidden.ID, disabled.ID} {
		if rec := request("/api/profiles/"+id+"/listen-live/status", nil); rec.Code != 404 {
			t.Fatalf("restricted status returned %d", rec.Code)
		}
	}
	if requests != 0 {
		t.Fatal("restricted profiles contacted remote")
	}
	rec := request("/api/profiles/"+visible.ID+"/listen-live/status", nil)
	var status listenLiveStatus
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &status) != nil || !status.Active || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("remote status: %d %q", rec.Code, rec.Body.String())
	}
	remoteBody = `{"active":false}`
	rec = request("/api/profiles/"+visible.ID+"/listen-live/status", nil)
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"active":false}` {
		t.Fatalf("inactive remote status: %d %q", rec.Code, rec.Body.String())
	}
	for _, body := range []string{`{}`, `{"active":null}`, `{"active":"true"}`, `{"active":true} garbage`, `not json`, strings.Repeat(" ", 4097)} {
		remoteBody = body
		if rec := request("/api/profiles/"+visible.ID+"/listen-live/status", nil); rec.Code != 502 {
			t.Fatalf("invalid response %q returned %d", body, rec.Code)
		}
	}
	if err := store.setupAdmin("12345678"); err != nil {
		t.Fatal(err)
	}
	hash, err := store.credential("admin")
	if err != nil {
		t.Fatal(err)
	}
	h.sessions["test-session"] = session{hash: string(hash), expires: time.Now().Add(time.Minute)}
	remoteBody = `{"active":true}`
	rec = request("/api/profiles/"+hidden.ID+"/listen-live/status", &http.Cookie{Name: "ameriboard_admin", Value: "test-session"})
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"active":true}` {
		t.Fatalf("authenticated hidden status: %d %q", rec.Code, rec.Body.String())
	}
}

func TestProfileListenLiveVisibilityAndMonitoring(t *testing.T) {
	store := NewStore(t.TempDir())
	hidden, err := store.save(Profile{Name: "Privado", URL: "https://remote.example/ameriboard", Password: "test-password", Visible: false}, "")
	if err != nil {
		t.Fatal(err)
	}

	visible, err := store.save(Profile{Name: "Público", URL: "https://remote.example/ameriboard", Password: "test-password", Visible: true}, "")
	if err != nil {
		t.Fatal(err)
	}
	disabled, err := store.save(Profile{Name: "Sin EchoLink", URL: "https://remote.example/ameriboard", Password: "test-password", Visible: true, Monitoring: &monitoring.Options{}}, "")
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(store)
	requests := 0
	h.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		if r.URL.String() != "https://remote.example/ameriboard/api/listen-live" {
			t.Errorf("unexpected request: %s", r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("pcm")), Header: make(http.Header)}, nil
	})
	e := echo.New()
	h.Register(e.Group(""), "", func(c echo.Context) error { return c.NoContent(200) })
	unavailable := httptest.NewRecorder()
	e.ServeHTTP(unavailable, httptest.NewRequest("GET", "/api/listen-live", nil))
	if unavailable.Code != http.StatusServiceUnavailable {
		t.Fatalf("disabled local stream returned %d", unavailable.Code)
	}
	for _, id := range []string{hidden.ID, disabled.ID} {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest("GET", "/api/profiles/"+id+"/listen-live", nil))
		if rec.Code != 404 {
			t.Fatalf("restricted profile returned %d", rec.Code)
		}
	}
	if requests != 0 {
		t.Fatal("restricted profiles contacted remote")
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest("GET", "/api/profiles/"+visible.ID+"/listen-live", nil))
	if rec.Code != 200 || rec.Body.String() != "pcm" || requests != 1 {
		t.Fatalf("public stream: %d %q requests=%d", rec.Code, rec.Body.String(), requests)
	}
}

func TestNXDNLiveProfileVisibilityAndProxy(t *testing.T) {
	store := NewStore(t.TempDir())
	hidden, err := store.save(Profile{Name: "Privado", URL: "https://remote.example/ameriboard", Password: "test-password", Visible: false}, "")
	if err != nil {
		t.Fatal(err)
	}
	disabled, err := store.save(Profile{Name: "Sin NXDN", URL: "https://remote.example/ameriboard", Password: "test-password", Visible: true, Monitoring: &monitoring.Options{EchoLink: true}}, "")
	if err != nil {
		t.Fatal(err)
	}
	visible, err := store.save(Profile{Name: "Público", URL: "https://remote.example/ameriboard", Password: "test-password", Visible: true}, "")
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(store)
	requests := 0
	h.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		if !strings.HasPrefix(r.URL.String(), "https://remote.example/ameriboard/api/nxdn-listen-live") {
			t.Errorf("unexpected request: %s", r.URL)
		}
		body := "pcm"
		if strings.HasSuffix(r.URL.Path, "/status") {
			body = `{"active":true}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	e := echo.New()
	h.Register(e.Group(""), "", func(c echo.Context) error { return c.NoContent(200) })
	for _, profile := range []Profile{hidden, disabled} {
		for _, suffix := range []string{"", "/status"} {
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest("GET", "/api/profiles/"+profile.ID+"/nxdn-listen-live"+suffix, nil))
			if rec.Code != http.StatusNotFound {
				t.Fatalf("restricted NXDN request returned %d", rec.Code)
			}
		}
	}
	if requests != 0 {
		t.Fatal("restricted profiles contacted remote")
	}
	for suffix, want := range map[string]string{"": "pcm", "/status": `{"active":true}`} {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest("GET", "/api/profiles/"+visible.ID+"/nxdn-listen-live"+suffix, nil))
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != want {
			t.Fatalf("NXDN proxy %s: %d %q", suffix, rec.Code, rec.Body.String())
		}
	}
}

func TestPYSFLiveProfileVisibilityAndProxy(t *testing.T) {
	store := NewStore(t.TempDir())
	hidden, err := store.save(Profile{Name: "Privado", URL: "https://remote.example/ameriboard", Password: "test-password"}, "")
	if err != nil {
		t.Fatal(err)
	}
	disabled, err := store.save(Profile{Name: "Sin YSF", URL: "https://remote.example/ameriboard", Password: "test-password", Visible: true, Monitoring: &monitoring.Options{NXDN: true}}, "")
	if err != nil {
		t.Fatal(err)
	}
	visible, err := store.save(Profile{Name: "Público", URL: "https://remote.example/ameriboard", Password: "test-password", Visible: true}, "")
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(store)
	requests := 0
	h.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		if !strings.HasPrefix(r.URL.String(), "https://remote.example/ameriboard/api/pysf-listen-live") {
			t.Errorf("unexpected request: %s", r.URL)
		}
		body := "pcm"
		if strings.HasSuffix(r.URL.Path, "/status") {
			body = `{"active":true,"unsupportedMode":true}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	e := echo.New()
	h.Register(e.Group(""), "", func(c echo.Context) error { return c.NoContent(200) })
	for _, profile := range []Profile{hidden, disabled} {
		for _, suffix := range []string{"", "/status"} {
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest("GET", "/api/profiles/"+profile.ID+"/pysf-listen-live"+suffix, nil))
			if rec.Code != http.StatusNotFound {
				t.Fatalf("restricted pYSF request returned %d", rec.Code)
			}
		}
	}
	if requests != 0 {
		t.Fatal("restricted profiles contacted remote")
	}
	for suffix, want := range map[string]string{"": "pcm", "/status": `{"active":true,"unsupportedMode":true}`} {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest("GET", "/api/profiles/"+visible.ID+"/pysf-listen-live"+suffix, nil))
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != want {
			t.Fatalf("pYSF proxy %s: %d %q", suffix, rec.Code, rec.Body.String())
		}
	}
}

func TestYSFLiveProfileVisibilityAndProxy(t *testing.T) {
	store := NewStore(t.TempDir())
	hidden, err := store.save(Profile{Name: "Privado", URL: "https://remote.example/ameriboard", Password: "test-password"}, "")
	if err != nil {
		t.Fatal(err)
	}
	disabled, err := store.save(Profile{Name: "Sin YSF", URL: "https://remote.example/ameriboard", Password: "test-password", Visible: true, Monitoring: &monitoring.Options{NXDN: true}}, "")
	if err != nil {
		t.Fatal(err)
	}
	visible, err := store.save(Profile{Name: "Público", URL: "https://remote.example/ameriboard", Password: "test-password", Visible: true}, "")
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(store)
	requests := 0
	h.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		if !strings.HasPrefix(r.URL.String(), "https://remote.example/ameriboard/api/ysf-listen-live") {
			t.Errorf("unexpected request: %s", r.URL)
		}
		body := "pcm"
		if strings.HasSuffix(r.URL.Path, "/status") {
			body = `{"active":true,"unsupportedMode":true}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	e := echo.New()
	h.Register(e.Group(""), "", func(c echo.Context) error { return c.NoContent(200) })
	for _, profile := range []Profile{hidden, disabled} {
		for _, suffix := range []string{"", "/status"} {
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest("GET", "/api/profiles/"+profile.ID+"/ysf-listen-live"+suffix, nil))
			if rec.Code != http.StatusNotFound {
				t.Fatalf("restricted YSF request returned %d", rec.Code)
			}
		}
	}
	if requests != 0 {
		t.Fatal("restricted profiles contacted remote")
	}
	for suffix, want := range map[string]string{"": "pcm", "/status": `{"active":true,"unsupportedMode":true}`} {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest("GET", "/api/profiles/"+visible.ID+"/ysf-listen-live"+suffix, nil))
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != want {
			t.Fatalf("YSF proxy %s: %d %q", suffix, rec.Code, rec.Body.String())
		}
	}
}
