package ssm

import (
	"errors"
	"fmt"
)

// ErrTransitionExists indicates a duplicate transition was registered.
type ErrTransitionExists[State any] struct {
	From State
	To   State
}

func (e ErrTransitionExists[State]) Error() string {
	return fmt.Sprintf("transition already exists: %v -> %v", e.From, e.To)
}

// ErrTransitionNotFound indicates no transition exists between the given states.
type ErrTransitionNotFound[State any] struct {
	From State
	To   State
}

func (e ErrTransitionNotFound[State]) Error() string {
	return fmt.Sprintf("transition not found: %v -> %v", e.From, e.To)
}

// ErrTransitionDenied is a sentinel wrapping all transition failures.
// Use errors.Is(err, ErrTransitionDenied) for generic error handling.
var ErrTransitionDenied = errors.New("transition denied")

// ErrEventNotPermitted indicates the event cannot be handled in the current state.
type ErrEventNotPermitted[Event, State any] struct {
	Event Event
	State State
}

func (e ErrEventNotPermitted[Event, State]) Error() string {
	return fmt.Sprintf("event %v not permitted in state %v", e.Event, e.State)
}

func wrapInErrDenied(err error) error {
	return fmt.Errorf("%w: %w", ErrTransitionDenied, err)
}
