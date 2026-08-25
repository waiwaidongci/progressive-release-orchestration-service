package config

import (
	"context"
	"fmt"
)

type Reloader struct {
	source   Source
	snapshot *Snapshot
}

func NewReloader(source Source, initial Config) *Reloader {
	return &Reloader{source: source, snapshot: NewSnapshot(initial)}
}

func (r *Reloader) Current() Config { return r.snapshot.Load() }

func (r *Reloader) Reload(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	parsed, err := readSource(r.source)
	if err != nil {
		return fmt.Errorf("read configuration: %w", err)
	}
	next := merge(Default(), parsed)
	next = ApplyEnv(next)
	r.snapshot.Commit(next)
	if next.Address == "" || next.ShutdownTimeout <= 0 || next.ReadTimeout <= 0 || next.WriteTimeout <= 0 {
		return fmt.Errorf("invalid configuration snapshot")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return nil
}
