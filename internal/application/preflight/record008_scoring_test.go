package preflight

import (
	"context"
	"errors"
	"testing"

	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
)

func validTarget() Target {
	return Target{
		Service: release.Service{ID: "svc"},
		Version: release.Version{ID: "ver", ServiceID: "svc"},
	}
}

func validRequest() Request {
	return Request{ServiceID: "svc", VersionID: "ver", Environment: "staging", Strategy: release.StrategyCanary}
}

func TestMissingTargetPreservesNotFound(t *testing.T) {
	err := (RuleSet{}).Evaluate(Target{}, validRequest())
	if !errors.Is(err, release.ErrNotFound) {
		t.Fatalf("missing target error = %v", err)
	}
}

func TestConflictPreservesSentinel(t *testing.T) {
	request := validRequest()
	request.Environment = "production"
	request.Strategy = release.StrategyBlueGreen
	err := (RuleSet{}).Evaluate(validTarget(), request)
	if !errors.Is(err, ErrPolicyConflict) {
		t.Fatalf("policy conflict error = %v", err)
	}
}

func TestProviderFailureIsNotEligibilityDenial(t *testing.T) {
	backendErr := errors.New("provider temporarily unavailable")
	provider := ProviderFunc(func(context.Context, string, string) (Target, error) {
		return Target{}, backendErr
	})
	_, err := provider.Load(context.Background(), "svc", "ver")
	if !errors.Is(err, backendErr) {
		t.Fatalf("provider error chain = %v", err)
	}
	if errors.Is(err, ErrPolicyConflict) {
		t.Fatalf("provider failure classified as policy conflict: %v", err)
	}
}

func TestCombinedPreflightKeepsErrorChain(t *testing.T) {
	backendErr := errors.New("repository timeout")
	provider := staticFailureProvider{err: backendErr}
	err := New(provider).Check(context.Background(), validRequest())
	if !errors.Is(err, backendErr) {
		t.Fatalf("checker error chain = %v", err)
	}
}

type staticFailureProvider struct{ err error }

func (p staticFailureProvider) Load(context.Context, string, string) (Target, error) {
	return Target{}, p.err
}
