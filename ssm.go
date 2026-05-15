// Package ssm implements a Simple State Machine
package ssm

import "errors"

// Transition represents a legal state transition.
type Transition[Entity any, State comparable] struct {
	From  State
	To    State
	Guard Guard[Entity]
}

// StateMachine is a simple state machine.
// Immutable after construction, safe for concurrent use.
type StateMachine[Entity any, State comparable] struct {
	getState    func(e Entity) State
	transitions map[State]map[State]Guard[Entity]
}

// New constructs a simple state machine.
func New[Entity any, State comparable](
	getState func(e Entity) State,
	transitions []Transition[Entity, State],
) (*StateMachine[Entity, State], error) {
	if getState == nil {
		return nil, errors.New("getState function is required")
	}
	sm := &StateMachine[Entity, State]{
		getState:    getState,
		transitions: make(map[State]map[State]Guard[Entity]),
	}
	for _, t := range transitions {
		err := sm.addTransition(t)
		if err != nil {
			return sm, err
		}
	}
	return sm, nil
}

func (s *StateMachine[Entity, State]) addTransition(t Transition[Entity, State]) error {
	if s.transitions[t.From] == nil {
		s.transitions[t.From] = make(map[State]Guard[Entity])
	}
	if _, exists := s.transitions[t.From][t.To]; exists {
		return ErrTransitionExists[State]{From: t.From, To: t.To}
	}
	s.transitions[t.From][t.To] = t.Guard
	return nil
}

// Transitions returns all states reachable from the given state.
func (s *StateMachine[Entity, State]) Transitions(from State) []State {
	inner, ok := s.transitions[from]
	if !ok {
		return nil
	}
	states := make([]State, 0, len(inner))
	for to := range inner {
		states = append(states, to)
	}
	return states
}

// Can checks if a transition is possible.
// Returns an error if the transition is not possible.
func (s *StateMachine[Entity, State]) Can(
	e Entity,
	to State,
) error {
	from := s.getState(e)
	inner, ok := s.transitions[from]
	if !ok {
		return wrapInErrDenied(
			ErrTransitionNotFound[State]{From: from, To: to},
		)
	}

	guardFn, ok := inner[to]
	if !ok {
		return wrapInErrDenied(
			ErrTransitionNotFound[State]{From: from, To: to},
		)
	}

	if guardFn != nil {
		if errGuard := guardFn(e); errGuard != nil {
			return wrapInErrDenied(errGuard)
		}
	}
	return nil
}
