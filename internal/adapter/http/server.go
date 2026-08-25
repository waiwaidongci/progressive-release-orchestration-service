package httpadapter

import (
	"context"
	"fmt"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/adapter/idempotency"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/application"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/infrastructure/metrics"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Server struct {
	app     *application.Service
	metrics *metrics.Registry
	http    *http.Server
	timeout time.Duration
}

func New(app *application.Service, reg *metrics.Registry, address string) *Server {
	s := &Server{app: app, metrics: reg, timeout: 15 * time.Second}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/readyz", s.ready)
	mux.HandleFunc("/metrics", reg.Handler)
	mux.HandleFunc("/api/v1/services", s.services)
	mux.HandleFunc("/api/v1/services/", s.serviceSub)
	mux.HandleFunc("/api/v1/releases", s.releases)
	mux.HandleFunc("/api/v1/releases/", s.releaseSub)
	idempotent := idempotency.New(idempotency.NewMemoryStore())
	handler := http.Handler(mux)
	if idempotent != nil {
		handler = idempotent.Wrap(handler)
	}
	s.http = &http.Server{Addr: address, Handler: Chain(handler, 15*time.Second), ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	return s
}
func (s *Server) ListenAndServe() error              { return s.http.ListenAndServe() }
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
func (s *Server) ready(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ready"})
}

type serviceRequest struct{ Name, Description string }

func (s *Server) services(w http.ResponseWriter, r *http.Request) {
	s.metrics.IncRequest()
	switch r.Method {
	case http.MethodGet:
		out, e := s.app.ListServices(r.Context())
		if e != nil {
			s.metrics.IncError()
			writeError(w, 500, e)
			return
		}
		writeJSON(w, 200, map[string]any{"items": out})
	case http.MethodPost:
		var in serviceRequest
		if e := decode(r, &in); e != nil {
			s.metrics.IncError()
			writeError(w, 400, e)
			return
		}
		out, e := s.app.CreateService(r.Context(), in.Name, in.Description)
		if e != nil {
			s.metrics.IncError()
			writeError(w, 400, e)
			return
		}
		writeJSON(w, 201, out)
	default:
		w.Header().Set("allow", "GET, POST")
		writeError(w, 405, fmt.Errorf("method not allowed"))
	}
}
func (s *Server) serviceSub(w http.ResponseWriter, r *http.Request) {
	parts := splitPath(r.URL.Path)
	if len(parts) < 5 {
		writeError(w, 404, release.ErrNotFound)
		return
	}
	sid := parts[4]
	if len(parts) == 5 {
		if r.Method != "GET" {
			writeError(w, 405, fmt.Errorf("method not allowed"))
			return
		}
		out, e := s.app.GetService(r.Context(), sid)
		if e != nil {
			writeError(w, 404, e)
			return
		}
		writeJSON(w, 200, out)
		return
	}
	if parts[5] != "versions" {
		writeError(w, 404, release.ErrNotFound)
		return
	}
	if len(parts) == 6 && r.Method == "GET" {
		out, e := s.app.ListVersions(r.Context(), sid)
		if e != nil {
			writeError(w, 500, e)
			return
		}
		writeJSON(w, 200, map[string]any{"items": out})
		return
	}
	if len(parts) == 6 && r.Method == "POST" {
		var in struct {
			Version, Artifact string
			Metadata          map[string]string
		}
		if e := decode(r, &in); e != nil {
			writeError(w, 400, e)
			return
		}
		out, e := s.app.CreateVersion(r.Context(), sid, in.Version, in.Artifact, in.Metadata)
		if e != nil {
			writeError(w, 400, e)
			return
		}
		writeJSON(w, 201, out)
		return
	}
	writeError(w, 405, fmt.Errorf("method not allowed"))
}

type releaseRequest struct {
	ServiceID        string `json:"service_id"`
	VersionID        string `json:"version_id"`
	Environment      string `json:"environment"`
	Strategy         string `json:"strategy"`
	BatchPercentages []int  `json:"batch_percentages"`
}

func (s *Server) releases(w http.ResponseWriter, r *http.Request) {
	s.metrics.IncRequest()
	switch r.Method {
	case http.MethodGet:
		f := release.ParseFilter(map[string]string{"environment": r.URL.Query().Get("environment"), "status": r.URL.Query().Get("status"), "service_id": r.URL.Query().Get("service_id"), "strategy": r.URL.Query().Get("strategy")})
		out, e := s.app.ListReleases(r.Context(), f)
		if e != nil {
			writeError(w, 500, e)
			return
		}
		writeJSON(w, 200, map[string]any{"items": out})
	case http.MethodPost:
		var in releaseRequest
		if e := decode(r, &in); e != nil {
			writeError(w, 400, e)
			return
		}
		out, e := s.app.CreateRelease(r.Context(), in.ServiceID, in.VersionID, in.Environment, release.NormalizeStrategy(in.Strategy), in.BatchPercentages)
		if e != nil {
			writeError(w, 400, e)
			return
		}
		writeJSON(w, 201, out)
	default:
		writeError(w, 405, fmt.Errorf("method not allowed"))
	}
}
func (s *Server) releaseSub(w http.ResponseWriter, r *http.Request) {
	parts := splitPath(r.URL.Path)
	if len(parts) < 5 {
		writeError(w, 404, release.ErrNotFound)
		return
	}
	id := parts[4]
	if len(parts) == 5 && r.Method == "GET" {
		s.detail(w, r, id)
		return
	}
	if len(parts) != 6 || r.Method != "POST" {
		writeError(w, 405, fmt.Errorf("method not allowed"))
		return
	}
	var (
		out release.Release
		e   error
	)
	switch parts[5] {
	case "start":
		out, e = s.app.Start(r.Context(), id)
	case "pause":
		out, e = s.app.Pause(r.Context(), id)
	case "resume":
		out, e = s.app.Resume(r.Context(), id)
	case "advance":
		out, e = s.app.Advance(r.Context(), id)
	case "rollback":
		out, e = s.app.Rollback(r.Context(), id)
	case "cancel":
		out, e = s.app.Cancel(r.Context(), id)
	default:
		writeError(w, 404, release.ErrNotFound)
		return
	}
	if e != nil {
		status := 409
		if e == release.ErrNotFound {
			status = 404
		}
		writeError(w, status, e)
		return
	}
	writeJSON(w, 200, out)
}
func (s *Server) detail(w http.ResponseWriter, r *http.Request, id string) {
	x, e := s.app.GetRelease(r.Context(), id)
	if e != nil {
		writeError(w, 404, e)
		return
	}
	b, _ := s.app.Batches(r.Context(), id)
	g, _ := s.app.Gates(r.Context(), id)
	ev, _ := s.app.Events(r.Context(), id)
	writeJSON(w, 200, map[string]any{"release": x, "batches": b, "gates": g, "events": ev})
}
func splitPath(path string) []string {
	p := strings.Split(strings.Trim(path, "/"), "/")
	out := []string{""}
	out = append(out, p...)
	return out
}
func parseInt(v string, d int) int {
	x, e := strconv.Atoi(v)
	if e != nil {
		return d
	}
	return x
}
