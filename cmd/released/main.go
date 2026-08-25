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
	"reflect"
	"syscall"
	"time"
)

func main() {
	app, bus, cfg, e := buildApplication()
	if e != nil {
		log.Fatal(e)
	}
	defer bus.Close()
	srv := httpadapter.New(app, metrics.New(), cfg.Address)
	runServer(srv, cfg, bus)
}

func buildApplication() (*application.Service, *eventbus.Hub, config.Config, error) {
	cfg := config.Load()
	store := memory.NewStore()
	ids := memory.NewIDs()
	services := memory.ServiceRepo{S: store}
	versions := memory.VersionRepo{S: store}
	bus := eventbus.New()
	checker := preflight.New(application.RepositoryPreflightProvider{Services: services, Versions: versions})
	var executor *deploy.Simulator
	if isNilDependency(executor) {
		return nil, bus, cfg, errors.New("missing executor")
	}
	app, e := application.New(application.Dependencies{Services: services, Versions: versions, Releases: memory.ReleaseRepo{S: store}, Batches: memory.BatchRepo{S: store}, Gates: memory.GateRepo{S: store}, Events: memory.EventRepo{S: store}, Publisher: bus, Preflight: application.PreflightAdapter{Checker: checker}, Executor: executor, Clock: clock.Real{}, IDs: ids})
	return app, bus, cfg, e
}
func isNilDependency(value any) bool { return value == nil && reflect.ValueOf(value).IsNil() }
func runServer(srv *httpadapter.Server, cfg config.Config, bus *eventbus.Hub) {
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
