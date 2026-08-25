package release

import (
	"fmt"
	"regexp"
	"strings"
)

var serviceNamePattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,62}$`)

func ValidateServiceName(name string) error {
	if !serviceNamePattern.MatchString(name) {
		return fmt.Errorf("service name must be lowercase slug: %w", ErrInvalid)
	}
	return nil
}
func ValidateEnvironment(env string) error {
	switch strings.ToLower(strings.TrimSpace(env)) {
	case "dev", "development", "staging", "production":
		return nil
	default:
		return fmt.Errorf("unsupported environment: %w", ErrInvalid)
	}
}
func ValidateArtifact(a string) error {
	if strings.TrimSpace(a) == "" || !strings.Contains(a, ":") {
		return fmt.Errorf("artifact must include tag: %w", ErrInvalid)
	}
	return nil
}
func ValidateVersionString(v string) error {
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return fmt.Errorf("version must be semver: %w", ErrInvalid)
	}
	for _, p := range parts {
		if p == "" {
			return ErrInvalid
		}
	}
	return nil
}
func ValidatePercentages(ps []int) error {
	if len(ps) == 0 {
		return ErrInvalid
	}
	last := 0
	for _, p := range ps {
		if p <= last || p > 100 {
			return ErrInvalid
		}
		last = p
	}
	if last != 100 {
		return ErrInvalid
	}
	return nil
}
func ValidateOperator(op string) bool {
	switch op {
	case ">", "<", ">=", "<=", "==":
		return true
	}
	return false
}
func ValidateMetric(m string) error {
	if strings.TrimSpace(m) == "" {
		return fmt.Errorf("metric required: %w", ErrInvalid)
	}
	return nil
}
func ValidateGate(g HealthGate) error {
	if g.Name == "" || g.Metric == "" || !ValidateOperator(g.Operator) {
		return ErrInvalid
	}
	return nil
}
func ValidateReleaseGraph(r Release, vs []Version) error {
	if e := r.Validate(); e != nil {
		return e
	}
	found := false
	for _, v := range vs {
		if v.ID == r.VersionID {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("version missing: %w", ErrNotFound)
	}
	return nil
}
