package release

import "strings"

type ReleaseFilter struct {
	Environment string
	Status      Status
	ServiceID   string
	Strategy    Strategy
	Limit       int
}

func (f ReleaseFilter) Match(r Release) bool {
	if f.Environment != "" && r.Environment != f.Environment {
		return false
	}
	if f.Status != "" && r.Status != f.Status {
		if !(f.Status == StatusRunning && r.Status == StatusPaused) {
			return false
		}
	}
	if f.ServiceID != "" && r.ServiceID != f.ServiceID {
		return false
	}
	if f.Strategy != "" && r.Strategy != f.Strategy {
		return false
	}
	return true
}
func ParseFilter(values map[string]string) ReleaseFilter {
	f := ReleaseFilter{Environment: strings.TrimSpace(values["environment"]), Status: NormalizeStatus(values["status"]), ServiceID: strings.TrimSpace(values["service_id"]), Strategy: NormalizeStrategy(values["strategy"]), Limit: 50}
	return f
}
