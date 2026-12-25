// Package api exposes the gateway's state over HTTP: /healthz and /latest.
package api

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/gokulramalingam/modbus-mqtt-gateway/internal/gateway"
)

// Store keeps the most recent reading. It is safe for concurrent use,
// because the poll loop writes while HTTP handlers read.
type Store struct {
	mu     sync.RWMutex
	latest gateway.Reading
	has    bool
}

// Set records a new reading.
func (s *Store) Set(r gateway.Reading) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.latest, s.has = r, true
}

// Get returns the latest reading and whether one exists yet.
func (s *Store) Get() (gateway.Reading, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.latest, s.has
}

// Handler serves GET /healthz and GET /latest.
func Handler(s *Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /latest", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		r, ok := s.Get()
		if !ok {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"no reading yet"}`))
			return
		}
		_ = json.NewEncoder(w).Encode(r)
	})
	return mux
}
