package profiles

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ameriboard/internal/monitoring"

	"github.com/labstack/echo/v4"
)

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
