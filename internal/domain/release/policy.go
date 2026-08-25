package release

import (
	"fmt"
	"sort"
	"time"
)

type PromotionPolicy struct {
	Strategy          Strategy
	Observation       time.Duration
	RequireGate       bool
	AutomaticRollback bool
	MaxUnavailable    int
}

func DefaultPolicy(s Strategy) PromotionPolicy {
	return PromotionPolicy{Strategy: s, Observation: time.Second, RequireGate: true, AutomaticRollback: true, MaxUnavailable: 1}
}
func (p PromotionPolicy) Validate() error {
	if !p.Strategy.Valid() {
		return fmt.Errorf("policy strategy: %w", ErrInvalid)
	}
	if p.Observation < 0 {
		return fmt.Errorf("observation: %w", ErrInvalid)
	}
	if p.MaxUnavailable < 0 {
		return fmt.Errorf("max unavailable: %w", ErrInvalid)
	}
	return nil
}
func (p PromotionPolicy) Allows(percent int) bool {
	if percent < 1 || percent > 100 {
		return false
	}
	if p.Strategy == StrategyBlueGreen {
		return percent == 100
	}
	return true
}

type BatchPlan struct {
	Percentages []int
	Observation time.Duration
}

func NewBatchPlan(strategy Strategy, custom []int) BatchPlan {
	p := custom
	if len(p) == 0 {
		p = DefaultBatches(strategy)
	}
	p = append([]int(nil), p...)
	return BatchPlan{Percentages: p, Observation: time.Second}
}
func (p BatchPlan) Validate() error {
	prev := 0
	for _, x := range p.Percentages {
		if x <= prev || x > 100 {
			return ErrInvalid
		}
		prev = x
	}
	if prev != 100 {
		return ErrInvalid
	}
	return nil
}
func (p BatchPlan) Sorted() []int {
	out := append([]int(nil), p.Percentages...)
	sort.Ints(out)
	return out
}

type Window struct{ Start, End time.Time }

func (w Window) Contains(t time.Time) bool { return !t.Before(w.Start) && t.Before(w.End) }
func (w Window) Duration() time.Duration   { return w.End.Sub(w.Start) }
func (w Window) Valid() bool               { return !w.End.Before(w.Start) && w.Duration() > 0 }

type FailureBudget struct {
	MaxFailures int
	Observed    int
}

func (b FailureBudget) Exceeded() bool  { return b.MaxFailures >= 0 && b.Observed > b.MaxFailures }
func (b *FailureBudget) RecordFailure() { b.Observed++ }
func (b FailureBudget) Remaining() int {
	if b.MaxFailures < 0 {
		return -1
	}
	return b.MaxFailures - b.Observed
}

type DeploymentTarget struct {
	Environment, Cluster, Namespace string
	Labels                          map[string]string
}

func (t DeploymentTarget) Matches(labels map[string]string) bool {
	for k, v := range labels {
		if t.Labels[k] != v {
			return false
		}
	}
	return true
}
