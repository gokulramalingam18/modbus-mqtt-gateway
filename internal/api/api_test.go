package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gokulramalingam/modbus-mqtt-gateway/internal/gateway"
)

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestHealthz(t *testing.T) {
	rec := get(t, Handler(&Store{}), "/healthz")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestLatestBeforeAnyReading(t *testing.T) {
	rec := get(t, Handler(&Store{}), "/latest")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

func TestLatestReturnsLastReading(t *testing.T) {
	s := &Store{}
	s.Set(gateway.Reading{Timestamp: time.Unix(0, 0).UTC(), TemperatureC: 20})
	s.Set(gateway.Reading{Timestamp: time.Unix(10, 0).UTC(), TemperatureC: 21.5})
	rec := get(t, Handler(s), "/latest")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var got gateway.Reading
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.TemperatureC != 21.5 {
		t.Errorf("temperature = %v, want 21.5", got.TemperatureC)
	}
}

func TestUnknownPathIs404(t *testing.T) {
	if rec := get(t, Handler(&Store{}), "/nope"); rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}
