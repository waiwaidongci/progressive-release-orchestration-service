package deploy

import (
	"github.com/waiwaidongci/progressive-release-orchestration-service/internal/domain/release"
	"sync/atomic"
)

type Counters struct{ Prepared, Promoted, Failed, Reverted uint64 }

func (c *Counters) RecordPrepared() { atomic.AddUint64(&c.Prepared, 1) }
func (c *Counters) RecordPromoted() { atomic.AddUint64(&c.Promoted, 1) }
func (c *Counters) RecordFailed()   { atomic.AddUint64(&c.Failed, 1) }
func (c *Counters) RecordReverted() { atomic.AddUint64(&c.Reverted, 1) }
func (c *Counters) Snapshot() map[string]uint64 {
	return map[string]uint64{"prepared": atomic.LoadUint64(&c.Prepared), "promoted": atomic.LoadUint64(&c.Promoted), "failed": atomic.LoadUint64(&c.Failed), "reverted": atomic.LoadUint64(&c.Reverted)}
}
func StrategyLabel(s release.Strategy) string { return string(s) }
