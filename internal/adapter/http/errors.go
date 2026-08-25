package httpadapter

import (
	"errors"
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
	"net/http"
)

func statusFor(err error) int {
	switch {
	case errors.Is(err, release.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, release.ErrInvalid):
		return http.StatusBadRequest
	case errors.Is(err, release.ErrConflict), errors.Is(err, release.ErrGateFailed):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
func writeDomainError(w http.ResponseWriter, err error) { writeError(w, statusFor(err), err) }
func isClientError(err error) bool                      { c := statusFor(err); return c >= 400 && c < 500 }
