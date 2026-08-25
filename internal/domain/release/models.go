package release

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrNotFound   = errors.New("release resource not found")
	ErrInvalid    = errors.New("invalid release data")
	ErrConflict   = errors.New("release state conflict")
	ErrGateFailed = errors.New("health gate failed")
)

type Strategy string

const (
	StrategyBlueGreen Strategy = "blue_green"
	StrategyRolling   Strategy = "rolling"
	StrategyCanary    Strategy = "canary"
)

func (s Strategy) Valid() bool {
	return s == StrategyBlueGreen || s == StrategyRolling || s == StrategyCanary
}
func (s Strategy) String() string { return string(s) }

type Status string

const (
	StatusDraft      Status = "draft"
	StatusRunning    Status = "running"
	StatusPaused     Status = "paused"
	StatusSucceeded  Status = "succeeded"
	StatusFailed     Status = "failed"
	StatusRolledBack Status = "rolled_back"
	StatusCancelled  Status = "cancelled"
)

func (s Status) Terminal() bool {
	return s == StatusSucceeded || s == StatusFailed || s == StatusRolledBack || s == StatusCancelled
}
func (s Status) Active() bool { return s == StatusRunning || s == StatusPaused }

type BatchStatus string

const (
	BatchPending   BatchStatus = "pending"
	BatchRunning   BatchStatus = "running"
	BatchSucceeded BatchStatus = "succeeded"
	BatchFailed    BatchStatus = "failed"
	BatchSkipped   BatchStatus = "skipped"
)

type Service struct {
	ID, Name, Description string
	CreatedAt, UpdatedAt  time.Time
}

func (s Service) Validate() error {
	if strings.TrimSpace(s.ID) == "" || strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("service id and name: %w", ErrInvalid)
	}
	return nil
}

type Version struct {
	ID, ServiceID, Version, Artifact string
	Metadata                         map[string]string
	CreatedAt                        time.Time
}

func (v Version) Validate() error {
	if v.ID == "" || v.ServiceID == "" || strings.TrimSpace(v.Version) == "" || strings.TrimSpace(v.Artifact) == "" {
		return fmt.Errorf("version fields: %w", ErrInvalid)
	}
	return nil
}

type Batch struct {
	ID, ReleaseID          string
	Sequence, Percentage   int
	Status                 BatchStatus
	StartedAt, CompletedAt *time.Time
}

func (b Batch) Validate() error {
	if b.ID == "" || b.ReleaseID == "" || b.Sequence < 1 || b.Percentage < 1 || b.Percentage > 100 {
		return fmt.Errorf("batch values: %w", ErrInvalid)
	}
	return nil
}

type HealthGate struct {
	ID, ReleaseID, Name, Metric, Operator string
	Threshold                             float64
	Required, Passed                      bool
	EvaluatedAt                           *time.Time
}

func (g HealthGate) Evaluate(value float64) bool {
	switch g.Operator {
	case ">":
		return value > g.Threshold
	case ">=":
		return value >= g.Threshold
	case "<":
		return value < g.Threshold
	case "<=":
		return value <= g.Threshold
	case "==":
		return value == g.Threshold
	default:
		return false
	}
}

type RollbackPolicy struct {
	ID, ReleaseID, PreviousVersionID string
	Automatic                        bool
	MaxFailures                      int
}

func (p RollbackPolicy) Validate() error {
	if p.MaxFailures < 0 {
		return fmt.Errorf("max failures: %w", ErrInvalid)
	}
	return nil
}

type Release struct {
	ID, ServiceID, VersionID, Environment string
	Strategy                              Strategy
	Status                                Status
	CurrentBatch                          int
	BatchPercentages                      []int
	CreatedAt, StartedAt, FinishedAt      *time.Time
	FailureReason                         string
}

func (r Release) Validate() error {
	if r.ID == "" || r.ServiceID == "" || r.VersionID == "" || strings.TrimSpace(r.Environment) == "" {
		return fmt.Errorf("release fields: %w", ErrInvalid)
	}
	if !r.Strategy.Valid() {
		return fmt.Errorf("strategy %q: %w", r.Strategy, ErrInvalid)
	}
	if len(r.BatchPercentages) == 0 {
		return fmt.Errorf("batch percentages required: %w", ErrInvalid)
	}
	prev := 0
	for _, p := range r.BatchPercentages {
		if p <= prev || p > 100 {
			return fmt.Errorf("batch percentage %d: %w", p, ErrInvalid)
		}
		prev = p
	}
	if prev != 100 {
		return fmt.Errorf("last batch must be 100: %w", ErrInvalid)
	}
	return nil
}
func (r *Release) Transition(next Status) error {
	if r.Status == next {
		return nil
	}
	allowed := map[Status][]Status{StatusDraft: {StatusRunning, StatusCancelled}, StatusRunning: {StatusPaused, StatusSucceeded, StatusFailed, StatusRolledBack}, StatusPaused: {StatusRunning, StatusRolledBack, StatusCancelled}, StatusFailed: {StatusRolledBack}, StatusSucceeded: {StatusRolledBack}}
	for _, candidate := range allowed[r.Status] {
		if candidate == next {
			r.Status = next
			return nil
		}
	}
	return fmt.Errorf("cannot transition %s to %s: %w", r.Status, next, ErrConflict)
}
func (r Release) IsComplete() bool { return r.CurrentBatch >= len(r.BatchPercentages) }
func (r Release) CurrentPercentage() int {
	if r.CurrentBatch <= 0 || r.CurrentBatch > len(r.BatchPercentages) {
		return 0
	}
	return r.BatchPercentages[r.CurrentBatch-1]
}

type Event struct {
	ID, ReleaseID, Type, Message string
	Payload                      map[string]any
	CreatedAt                    time.Time
}

func (e Event) Validate() error {
	if e.ID == "" || e.ReleaseID == "" || e.Type == "" {
		return fmt.Errorf("event fields: %w", ErrInvalid)
	}
	return nil
}

func NormalizeStrategy(s string) Strategy {
	return Strategy(strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "-", "_")))
}
func NormalizeStatus(s string) Status { return Status(strings.ToLower(strings.TrimSpace(s))) }
func DefaultBatches(strategy Strategy) []int {
	switch strategy {
	case StrategyBlueGreen:
		return []int{100}
	case StrategyRolling:
		return []int{25, 50, 75, 100}
	case StrategyCanary:
		return []int{10, 25, 50, 100}
	default:
		return []int{100}
	}
}
func CloneRelease(r Release) Release {
	out := r
	if r.BatchPercentages != nil {
		out.BatchPercentages = append([]int(nil), r.BatchPercentages...)
	}
	return out
}
