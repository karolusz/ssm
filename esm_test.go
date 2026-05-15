package ssm

import (
	"errors"
	"sort"
	"strings"
	"testing"
)

type testEvent string

const (
	eventGo   testEvent = "go"
	eventBack testEvent = "back"
	eventStay testEvent = "stay"
)

func TestNewWithEvents_NilGetState(t *testing.T) {
	_, err := NewWithEvents[testEntity, testEvent, testState](nil, nil)
	if err == nil {
		t.Fatal("expected error for nil getState")
	}
}

func TestEventStateMachine_Can(t *testing.T) {
	sm, err := NewWithEvents(
		getState,
		[]EventTransition[testEntity, testEvent, testState]{
			{On: eventGo, From: stateA, To: stateB},
			{On: eventBack, From: stateB, To: stateA},
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Valid transition
	result, err := sm.Can(testEntity{Status: stateA}, eventGo)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.From != stateA {
		t.Errorf("expected From=A, got %v", result.From)
	}
	if result.To != stateB {
		t.Errorf("expected To=B, got %v", result.To)
	}
	if result.Event != eventGo {
		t.Errorf("expected Event=go, got %v", result.Event)
	}
	if result.Reentry() {
		t.Error("expected Reentry()=false")
	}

	// Event not handled in current state
	_, err = sm.Can(testEntity{Status: stateA}, eventBack)
	if err == nil {
		t.Fatal("expected error for event not handled in state")
	}
	if !errors.Is(err, ErrTransitionDenied) {
		t.Errorf("expected ErrTransitionIllegal, got: %v", err)
	}

	// Unknown event
	_, err = sm.Can(testEntity{Status: stateA}, eventStay)
	if err == nil {
		t.Fatal("expected error for unknown event")
	}
	if !errors.Is(err, ErrTransitionDenied) {
		t.Errorf("expected ErrTransitionIllegal, got: %v", err)
	}
}

func TestEventStateMachine_Can_WithGuard(t *testing.T) {
	guardErr := errors.New("blocked")
	sm, err := NewWithEvents(
		getState,
		[]EventTransition[testEntity, testEvent, testState]{
			{
				On: eventGo, From: stateA, To: stateB,
				Guard: func(e testEntity) error {
					if !e.CanProceed {
						return guardErr
					}
					return nil
				},
			},
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Guard passes
	result, err := sm.Can(testEntity{Status: stateA, CanProceed: true}, eventGo)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.To != stateB {
		t.Errorf("expected To=B, got %v", result.To)
	}

	// Guard fails
	_, err = sm.Can(testEntity{Status: stateA, CanProceed: false}, eventGo)
	if err == nil {
		t.Fatal("expected error when guard fails")
	}
	if !errors.Is(err, ErrTransitionDenied) {
		t.Errorf("expected ErrTransitionIllegal, got: %v", err)
	}
	if !errors.Is(err, guardErr) {
		t.Errorf("expected wrapped guard error, got: %v", err)
	}
}

func TestEventStateMachine_Reentry(t *testing.T) {
	sm, err := NewWithEvents(
		getState,
		[]EventTransition[testEntity, testEvent, testState]{
			{On: eventStay, From: stateA, To: stateA},
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result, err := sm.Can(testEntity{Status: stateA}, eventStay)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Reentry() {
		t.Error("expected Reentry()=true")
	}
}

func TestEventStateMachine_DuplicateTransition(t *testing.T) {
	_, err := NewWithEvents(
		getState,
		[]EventTransition[testEntity, testEvent, testState]{
			{On: eventGo, From: stateA, To: stateB},
			{On: eventGo, From: stateA, To: stateC},
		},
	)
	if err == nil {
		t.Fatal("expected error for duplicate transition")
	}
}

func TestEventStateMachine_ErrEventNotPermitted(t *testing.T) {
	sm, err := NewWithEvents(
		getState,
		[]EventTransition[testEntity, testEvent, testState]{
			{On: eventGo, From: stateA, To: stateB},
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Unknown event
	_, err = sm.Can(testEntity{Status: stateA}, eventStay)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "event stay not permitted in state A") {
		t.Errorf("unexpected error message: %v", err)
	}

	// Known event, wrong state
	_, err = sm.Can(testEntity{Status: stateB}, eventGo)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "event go not permitted in state B") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestEventStateMachine_AvailableEvents(t *testing.T) {
	sm, err := NewWithEvents(
		getState,
		[]EventTransition[testEntity, testEvent, testState]{
			{On: eventGo, From: stateA, To: stateB},
			{On: eventStay, From: stateA, To: stateA},
			{On: eventBack, From: stateB, To: stateA},
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	events := sm.AvailableEvents(stateA)
	if len(events) != 2 {
		t.Fatalf("expected 2 events from A, got %d", len(events))
	}
	// Sort for deterministic comparison
	sorted := make([]string, len(events))
	for i, e := range events {
		sorted[i] = string(e)
	}
	sort.Strings(sorted)
	if sorted[0] != "go" || sorted[1] != "stay" {
		t.Errorf("expected [go, stay], got %v", sorted)
	}

	events = sm.AvailableEvents(stateB)
	if len(events) != 1 || events[0] != eventBack {
		t.Errorf("expected [back] from B, got %v", events)
	}

	events = sm.AvailableEvents(stateC)
	if len(events) != 0 {
		t.Errorf("expected no events from C, got %v", events)
	}
}
