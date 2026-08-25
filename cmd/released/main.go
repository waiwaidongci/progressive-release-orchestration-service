package main

import (
	"context"
	"errors"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/adapter/http"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/application"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/application/preflight"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/infrastructure/clock"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/infrastructure/config"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/infrastructure/deploy"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/infrastructure/eventbus"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/infrastructure/memory"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/infrastructure/metrics"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()
	store := memory.NewStore()
	ids := memory.NewIDs()
	services := memory.ServiceRepo{S: store}
	versions := memory.VersionRepo{S: store}
	bus := eventbus.New()
	checker := preflight.New(application.RepositoryPreflightProvider{Services: services, Versions: versions})
	app, e := application.New(application.Dependencies{Services: services, Versions: versions, Releases: memory.ReleaseRepo{S: store}, Batches: memory.BatchRepo{S: store}, Gates: memory.GateRepo{S: store}, Events: memory.EventRepo{S: store}, Publisher: bus, Preflight: application.PreflightAdapter{Checker: checker}, Executor: deploy.NewSimulator(), Clock: clock.Real{}, IDs: ids})
	if e != nil {
		log.Fatal(e)
	}
	srv := httpadapter.New(app, metrics.New(), cfg.Address)
	go func() {
		if e := srv.ListenAndServe(); e != nil && !errors.Is(e, context.Canceled) {
			log.Printf("server stopped: %v", e)
		}
	}()
	log.Printf("release orchestrator listening on %s", cfg.Address)
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if e := srv.Shutdown(ctx); e != nil {
		log.Printf("shutdown: %v", e)
	}
	_ = bus.Close()
	time.Sleep(20 * time.Millisecond)
}
