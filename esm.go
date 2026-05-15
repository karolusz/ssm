package ssm

import "errors"

// EventTransition represents a legal state transition triggered by an event.
type EventTransition[Entity any, Event, State comparable] struct {
	On    Event
	From  State
	To    State
	Guard Guard[Entity]
}

// EventResult describes the resolved transition for an event.
type EventResult[Event, State comparable] struct {
	From  State
	To    State
	Event Event
}

// Reentry returns true when the transition is a self-transition (From == To).
func (r EventResult[Event, State]) Reentry() bool { return r.From == r.To }

// EventStateMachine is an event-driven state machine.
// Immutable after construction, safe for concurrent use.
type EventStateMachine[Entity any, Event, State comparable] struct {
	getState    func(e Entity) State
	transitions map[Event]map[State]eventTarget[Entity, State]
}

type eventTarget[Entity any, State comparable] struct {
	guard Guard[Entity]
	to    State
}

// NewWithEvents constructs an event-driven state machine.
func NewWithEvents[Entity any, Event, State comparable](
	getState func(e Entity) State,
	transitions []EventTransition[Entity, Event, State],
) (*EventStateMachine[Entity, Event, State], error) {
	if getState == nil {
		return nil, errors.New("getState function is required")
	}
	sm := &EventStateMachine[Entity, Event, State]{
		getState:    getState,
		transitions: make(map[Event]map[State]eventTarget[Entity, State]),
	}
	for _, t := range transitions {
		err := sm.addTransition(t)
		if err != nil {
			return sm, err
		}
	}
	return sm, nil
}

func (s *EventStateMachine[Entity, Event, State]) addTransition(t EventTransition[Entity, Event, State]) error {
	if s.transitions[t.On] == nil {
		s.transitions[t.On] = make(map[State]eventTarget[Entity, State])
	}
	if _, exists := s.transitions[t.On][t.From]; exists {
		return ErrTransitionExists[State]{From: t.From, To: t.To}
	}
	s.transitions[t.On][t.From] = eventTarget[Entity, State]{guard: t.Guard, to: t.To}
	return nil
}

// Can checks if the event can be handled for the entity's current state.
// Returns an EventResult describing the resolved transition, or an error.
func (s *EventStateMachine[Entity, Event, State]) Can(
	e Entity,
	ev Event,
) (EventResult[Event, State], error) {
	from := s.getState(e)

	inner, ok := s.transitions[ev]
	if !ok {
		return EventResult[Event, State]{}, wrapInErrDenied(
			ErrEventNotPermitted[Event, State]{Event: ev, State: from},
		)
	}

	target, ok := inner[from]
	if !ok {
		return EventResult[Event, State]{}, wrapInErrDenied(
			ErrEventNotPermitted[Event, State]{Event: ev, State: from},
		)
	}

	if target.guard != nil {
		if errGuard := target.guard(e); errGuard != nil {
			return EventResult[Event, State]{}, wrapInErrDenied(errGuard)
		}
	}
	return EventResult[Event, State]{From: from, To: target.to, Event: ev}, nil
}

// AvailableEvents returns the events that can be handled from the given state.
func (s *EventStateMachine[Entity, Event, State]) AvailableEvents(from State) []Event {
	var events []Event
	for ev, inner := range s.transitions {
		if _, ok := inner[from]; ok {
			events = append(events, ev)
		}
	}
	return events
}
