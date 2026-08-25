package httpadapter

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/application"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/infrastructure/clock"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/infrastructure/deploy"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/infrastructure/memory"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/infrastructure/metrics"
)

func TestWrappedNotFoundStatusFor(t *testing.T) {
	if got := statusFor(fmt.Errorf("lookup: %w", release.ErrNotFound)); got != http.StatusNotFound {
		t.Fatalf("status = %d", got)
	}
}
func TestMissingReleaseActionReturnsNotFound(t *testing.T) {
	store := memory.NewStore()
	app, err := application.New(application.Dependencies{Services: memory.ServiceRepo{S: store}, Versions: memory.VersionRepo{S: store}, Releases: memory.ReleaseRepo{S: store}, Batches: memory.BatchRepo{S: store}, Gates: memory.GateRepo{S: store}, Events: memory.EventRepo{S: store}, Executor: deploy.NewSimulator(), Clock: clock.Real{}, IDs: memory.NewIDs()})
	if err != nil {
		t.Fatal(err)
	}
	s := New(app, metrics.New(), ":0")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/releases/missing/start", nil).WithContext(context.Background())
	w := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d body=%s", w.Code, w.Body.String())
	}
}
