package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Bz-Lxt/tsvault/store"
	"github.com/Bz-Lxt/tsvault/types"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	h := s.vault.Health()
	if !s.vault.Readiness() {
		writeJSON(w, 503, map[string]string{"status": "not ready"})
		return
	}
	writeJSON(w, 200, h)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		// Allow the embedded page to be served at exactly "/".
		http.NotFound(w, r)
		return
	}
	if s.webDir != "" {
		p := filepath.Join(s.webDir, "index.html")
		if _, err := os.Stat(p); err == nil {
			http.ServeFile(w, r, p)
			return
		}
	}
	body, err := s.indexBytes()
	if err != nil {
		http.Error(w, "page unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(body)
}

func (s *Server) handleSeries(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		series, err := s.vault.ListSeriesPublic(r.Context())
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		stats, _ := s.vault.SeriesStats(r.Context())
		statByName := map[string]store.SeriesStat{}
		for _, st := range stats {
			statByName[st.Name] = st
		}
		out := make([]map[string]any, 0, len(series))
		for _, ser := range series {
			st := statByName[ser.Name]
			out = append(out, map[string]any{
				"name": ser.Name, "unit": ser.Unit,
				"step_sec": ser.StepSec, "retention_sec": ser.RetentionSec,
				"points": st.Points, "blocks": st.Blocks,
				"updated": ser.Updated,
			})
		}
		writeJSON(w, 200, map[string]any{"series": out})
	case http.MethodPost:
		var ser types.Series
		if err := json.NewDecoder(r.Body).Decode(&ser); err != nil && err != io.EOF {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		got, err := s.vault.CreateSeries(r.Context(), ser)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 201, got)
	default:
		writeJSON(w, 405, map[string]string{"error": "method"})
	}
}

func (s *Server) handleSeriesPrefix(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/series/")
	// Expected shapes: {name}  or  {name}/query
	idx := strings.IndexByte(rest, '/')
	if idx < 0 {
		// detail: GET /v1/series/{name}
		got, err := s.vault.GetSeries(r.Context(), rest)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, got)
		return
	}
	name := rest[:idx]
	tail := rest[idx+1:]
	if tail == "query" {
		s.handleQuery(w, r, name)
		return
	}
	if tail == "latest" {
		s.handleLatest(w, r, name)
		return
	}
	http.NotFound(w, r)
}

func (s *Server) handleLatest(w http.ResponseWriter, r *http.Request, name string) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	p, err := s.vault.Latest(r.Context(), name)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, p)
}

func (s *Server) handleQuery(w http.ResponseWriter, r *http.Request, name string) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	q := r.URL.Query()
	start, _ := strconv.Atoi(q.Get("start"))
	end, _ := strconv.Atoi(q.Get("end"))
	step, _ := strconv.Atoi(q.Get("step"))
	if step <= 0 {
		step = 60
	}
	reducer := q.Get("reducer")
	if reducer == "" {
		reducer = types.ReducerLast
	}
	summary, err := s.vault.Query(r.Context(), name, start, end, step, reducer)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, summary)
}

func (s *Server) handleWrite(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	var req struct {
		Series string        `json:"series"`
		Points []types.Point `json:"points"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	ack, err := s.vault.Write(r.Context(), req.Series, req.Points)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, ack)
}

func (s *Server) handleRollup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	q := r.URL.Query()
	series := q.Get("series")
	window, _ := strconv.Atoi(q.Get("window"))
	if window <= 0 {
		window = 300
	}
	ack, err := s.vault.Rollup(r.Context(), series, window)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, ack)
}

func (s *Server) handleRecent(w http.ResponseWriter, r *http.Request) {
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	rows, err := s.vault.RecentPoints(r.Context(), n)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"rows": rows})
}

func (s *Server) handleErrors(w http.ResponseWriter, r *http.Request) {
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	rows, err := s.vault.RecentErrors(r.Context(), n)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"rows": rows})
}

func statusOf(err error) int {
	switch err {
	case types.ErrInvalid:
		return 400
	case types.ErrNotFound:
		return 404
	case types.ErrQuota, types.ErrConflict:
		return 409
	case types.ErrCanceled:
		return 499
	case types.ErrEmpty:
		return 400
	case types.ErrRange:
		return 416
	default:
		return 500
	}
}
