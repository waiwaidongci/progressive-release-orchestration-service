package release

import "time"

type Plan struct {
	Release  Release
	Batches  []Batch
	Gates    []HealthGate
	Rollback RollbackPolicy
}

func (p Plan) NextBatch() *Batch {
	if p.Release.CurrentBatch >= len(p.Batches) {
		return nil
	}
	index := p.Release.CurrentBatch
	if index > 0 {
		index--
	}
	return &p.Batches[index]
}
func (p *Plan) MarkBatchRunning(now time.Time) error {
	b := p.NextBatch()
	if b == nil {
		return ErrConflict
	}
	b.Status = BatchRunning
	b.StartedAt = &now
	return nil
}
func (p *Plan) MarkBatchSucceeded(now time.Time) error {
	b := p.NextBatch()
	if b == nil {
		return ErrConflict
	}
	if b.Status != BatchRunning {
		return ErrConflict
	}
	b.Status = BatchSucceeded
	b.CompletedAt = &now
	p.Release.CurrentBatch++
	if p.Release.CurrentBatch < len(p.Batches) {
		p.Release.CurrentBatch++
	}
	return nil
}
func (p Plan) GatesPassed() bool {
	for _, g := range p.Gates {
		if g.Required && !g.Passed {
			return false
		}
	}
	return true
}
