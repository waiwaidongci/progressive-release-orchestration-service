package preflight

import (
	"errors"
	"fmt"

	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
)

var ErrPolicyConflict = errors.New("release policy conflict")

type Request struct {
	ServiceID   string
	VersionID   string
	Environment string
	Strategy    release.Strategy
}

type RuleSet struct{}

func (RuleSet) Evaluate(target Target, request Request) error {
	if target.Service.ID == "" || target.Version.ID == "" {
		return fmt.Errorf("preflight target: %w", release.ErrNotFound)
	}
	if target.Version.ServiceID != target.Service.ID || target.Service.ID != request.ServiceID {
		return fmt.Errorf("preflight ownership: %w", release.ErrInvalid)
	}
	if target.Version.ID != request.VersionID {
		return fmt.Errorf("preflight version: %w", release.ErrNotFound)
	}
	if request.Environment == "production" && request.Strategy == release.StrategyBlueGreen {
		return fmt.Errorf("production all-at-once: %w", ErrPolicyConflict)
	}
	return nil
}
