package release

import "fmt"

type StateMachine struct{}

func NewStateMachine() StateMachine { return StateMachine{} }
func (StateMachine) CanTransition(from, to Status) bool {
	r := Release{Status: from}
	return r.Transition(to) == nil
}
func (sm StateMachine) Start(r *Release) error {
	if r.Status != StatusDraft {
		return fmt.Errorf("start requires draft: %w", ErrConflict)
	}
	return r.Transition(StatusRunning)
}
func (sm StateMachine) Pause(r *Release) error {
	if r.Status != StatusRunning {
		return fmt.Errorf("pause requires running: %w", ErrConflict)
	}
	return r.Transition(StatusPaused)
}
func (sm StateMachine) Resume(r *Release) error {
	if r.Status != StatusPaused {
		return fmt.Errorf("resume requires paused: %w", ErrConflict)
	}
	return r.Transition(StatusRunning)
}
func (sm StateMachine) Fail(r *Release, reason string) error {
	if err := r.Transition(StatusFailed); err != nil {
		return err
	}
	r.FailureReason = reason
	return nil
}
func (sm StateMachine) Rollback(r *Release) error { return r.Transition(StatusRolledBack) }
func (sm StateMachine) Complete(r *Release) error { return r.Transition(StatusSucceeded) }
func (sm StateMachine) Cancel(r *Release) error   { return r.Transition(StatusCancelled) }
