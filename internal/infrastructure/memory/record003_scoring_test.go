package memory

import (
	"context"
	"errors"
	"testing"

	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
)

func TestServiceRepoPreservesNotFound(t *testing.T) {
	_, err := (ServiceRepo{S: NewStore()}).Get(context.Background(), "missing")
	if !errors.Is(err, release.ErrNotFound) {
		t.Fatalf("error chain = %v", err)
	}
}
func TestVersionRepoPreservesNotFound(t *testing.T) {
	_, err := (VersionRepo{S: NewStore()}).Get(context.Background(), "missing")
	if !errors.Is(err, release.ErrNotFound) {
		t.Fatalf("error chain = %v", err)
	}
}
func TestReleaseRepoPreservesNotFound(t *testing.T) {
	_, err := (ReleaseRepo{S: NewStore()}).Get(context.Background(), "missing")
	if !errors.Is(err, release.ErrNotFound) {
		t.Fatalf("error chain = %v", err)
	}
}
