package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Bz-Lxt/tsvault/engine"
	"github.com/Bz-Lxt/tsvault/web"
)

// Server exposes the vault over HTTP. The operations page is served from the
// embedded web.FS so the binary is self-contained.
type Server struct {
	vault *engine.Vault
	addr  string
	webDir string
	http  *http.Server
}

// New builds the server and registers routes. webDir, when non-empty and
// present on disk, overrides the embedded page for local development.
func New(v *engine.Vault, addr, webDir string) *Server {
	if addr == "" {
		addr = ":8080"
	}
	s := &Server{vault: v, addr: addr, webDir: webDir}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/v1/series", s.handleSeries)
	mux.HandleFunc("/v1/series/", s.handleSeriesPrefix)
	mux.HandleFunc("/v1/write", s.handleWrite)
	mux.HandleFunc("/v1/rollup", s.handleRollup)
	mux.HandleFunc("/v1/recent", s.handleRecent)
	mux.HandleFunc("/v1/errors", s.handleErrors)
	mux.HandleFunc("/", s.handleIndex)
	s.http = &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	return s
}

// ListenAndServe starts the HTTP server.
func (s *Server) ListenAndServe() error { return s.http.ListenAndServe() }

// Shutdown stops the server gracefully.
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }

// Addr returns the configured listen address.
func (s *Server) Addr() string { return s.addr }

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// indexBytes serves the operations page, preferring an on-disk override when
// present so operators can hot-swap the page in development.
func (s *Server) indexBytes() ([]byte, error) {
	return web.IndexHTML()
}
