package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Bz-Lxt/tsvault/config"
	"github.com/Bz-Lxt/tsvault/engine"
	"github.com/Bz-Lxt/tsvault/types"
)

func newServer(t *testing.T) (*Server, *engine.Vault) {
	t.Helper()
	v, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0", Web: ""})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return New(v, ":0", ""), v
}

func writePoints(t *testing.T, s *Server, series string, start int64, n int) {
	t.Helper()
	pts := make([]types.Point, 0, n)
	for i := 0; i < n; i++ {
		pts = append(pts, types.Point{Ts: start + int64(i), Value: float64(i) + 1})
	}
	body, _ := json.Marshal(map[string]any{"series": series, "points": pts})
	req := httptest.NewRequest(http.MethodPost, "/v1/write", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rr, req)
	if rr.Code != 201 {
		t.Fatalf("write status %d %s", rr.Code, rr.Body.String())
	}
}

func TestHealthReturns200(t *testing.T) {
	s, v := newServer(t)
	defer v.Close()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("health %d", rr.Code)
	}
	var h engine.HealthSummary
	if err := json.Unmarshal(rr.Body.Bytes(), &h); err != nil {
		t.Fatal(err)
	}
	if h.Status != "ok" {
		t.Fatalf("status %q", h.Status)
	}
}

func TestIndexServesEmbeddedPage(t *testing.T) {
	s, v := newServer(t)
	defer v.Close()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("index %d", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "tsvault") {
		t.Fatalf("index body: %q", rr.Body.String()[:40])
	}
	if !strings.Contains(rr.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("content-type: %q", rr.Header().Get("Content-Type"))
	}
}

func TestWriteAndQueryRoundTrip(t *testing.T) {
	s, v := newServer(t)
	defer v.Close()
	writePoints(t, s, "cpu", 1000, 6)
	req := httptest.NewRequest(http.MethodGet, "/v1/series/cpu/query?start=1000&end=1010&step=3&reducer=avg", nil)
	rr := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("query %d %s", rr.Code, rr.Body.String())
	}
	var sum types.Summary
	if err := json.Unmarshal(rr.Body.Bytes(), &sum); err != nil {
		t.Fatal(err)
	}
	if sum.Sampled != 6 {
		t.Fatalf("sampled %d", sum.Sampled)
	}
	if len(sum.Buckets) < 2 {
		t.Fatalf("buckets %d", len(sum.Buckets))
	}
}

func TestSeriesListAndCreate(t *testing.T) {
	s, v := newServer(t)
	defer v.Close()
	writePoints(t, s, "alpha", 100, 1)
	body := bytes.NewBufferString(`{"name":"beta","step_sec":30,"unit":"pct"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/series", body)
	rr := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rr, req)
	if rr.Code != 201 {
		t.Fatalf("create %d %s", rr.Code, rr.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/v1/series", nil)
	rr = httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("list %d", rr.Code)
	}
	var resp struct {
		Series []map[string]any `json:"series"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Series) != 2 {
		t.Fatalf("series list %d", len(resp.Series))
	}
}

func TestSeriesDetail(t *testing.T) {
	s, v := newServer(t)
	defer v.Close()
	writePoints(t, s, "cpu", 100, 1)
	req := httptest.NewRequest(http.MethodGet, "/v1/series/cpu", nil)
	rr := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("detail %d %s", rr.Code, rr.Body.String())
	}
}

func TestRollupEndpoint(t *testing.T) {
	s, v := newServer(t)
	defer v.Close()
	writePoints(t, s, "mem", 5000, 20)
	req := httptest.NewRequest(http.MethodPost, "/v1/rollup?series=mem&window=10", nil)
	rr := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("rollup %d %s", rr.Code, rr.Body.String())
	}
	var ack types.RollupAck
	if err := json.Unmarshal(rr.Body.Bytes(), &ack); err != nil {
		t.Fatal(err)
	}
	if ack.Blocks == 0 {
		t.Fatalf("rollup blocks 0")
	}
}

func TestRecentAndErrors(t *testing.T) {
	s, v := newServer(t)
	defer v.Close()
	writePoints(t, s, "r", 100, 3)
	req := httptest.NewRequest(http.MethodGet, "/v1/recent?n=10", nil)
	rr := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("recent %d", rr.Code)
	}
	req = httptest.NewRequest(http.MethodGet, "/v1/errors?n=10", nil)
	rr = httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("errors %d", rr.Code)
	}
}

func TestWriteRejectsBadSeries(t *testing.T) {
	s, v := newServer(t)
	defer v.Close()
	body := bytes.NewBufferString(`{"series":"bad name","points":[{"ts":1,"value":1}]}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/write", body)
	rr := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rr, req)
	if rr.Code != 400 {
		t.Fatalf("want 400 got %d", rr.Code)
	}
}

func TestCancelContextPropagates(t *testing.T) {
	s, v := newServer(t)
	defer v.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	body := bytes.NewBufferString(`{"series":"cpu","points":[{"ts":1,"value":1}]}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/write", body).WithContext(ctx)
	rr := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rr, req)
	// Canceled context yields an error from the engine.
	if rr.Code == 201 {
		t.Fatalf("write should not succeed on canceled ctx")
	}
}

func TestListenAndProbeHealth(t *testing.T) {
	s, v := newServer(t)
	defer v.Close()
	ts := httptest.NewUnstartedServer(s.http.Handler)
	ts.Start()
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("probe %d", resp.StatusCode)
	}
}
