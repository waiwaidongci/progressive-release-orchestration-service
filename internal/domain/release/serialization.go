package release

import (
	"encoding/json"
	"fmt"
	"time"
)

type ReleaseDocument struct {
	ID, ServiceID, VersionID, Environment string
	Strategy, Status                      string
	CurrentBatch                          int
	BatchPercentages                      []int
	CreatedAt                             string
}

func ToDocument(r Release) ReleaseDocument {
	d := ReleaseDocument{ID: r.ID, ServiceID: r.ServiceID, VersionID: r.VersionID, Environment: r.Environment, Strategy: string(r.Strategy), Status: string(r.Status), CurrentBatch: r.CurrentBatch}
	if r.BatchPercentages != nil {
		d.BatchPercentages = append([]int(nil), r.BatchPercentages...)
	}
	if r.CreatedAt != nil {
		d.CreatedAt = r.CreatedAt.Format(time.RFC3339)
	}
	return d
}
func FromDocument(d ReleaseDocument) (Release, error) {
	var t *time.Time
	if d.CreatedAt != "" {
		x, e := time.Parse(time.RFC3339, d.CreatedAt)
		if e != nil {
			return Release{}, e
		}
		t = &x
	}
	r := Release{ID: d.ID, ServiceID: d.ServiceID, VersionID: d.VersionID, Environment: d.Environment, Strategy: NormalizeStrategy(d.Strategy), Status: NormalizeStatus(d.Status), CurrentBatch: d.CurrentBatch, CreatedAt: t}
	if d.BatchPercentages != nil {
		r.BatchPercentages = append([]int(nil), d.BatchPercentages...)
	}
	if e := r.Validate(); e != nil {
		return Release{}, e
	}
	return r, nil
}
func MarshalRelease(r Release) ([]byte, error) { return json.Marshal(ToDocument(r)) }
func UnmarshalRelease(data []byte) (Release, error) {
	var d ReleaseDocument
	if e := json.Unmarshal(data, &d); e != nil {
		return Release{}, fmt.Errorf("decode release: %w", e)
	}
	return FromDocument(d)
}
func MarshalEvent(e Event) ([]byte, error) { return json.Marshal(e) }
