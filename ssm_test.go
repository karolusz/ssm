package ssm

import (
	"errors"
	"testing"
)

type testEntity struct {
	Status     testState
	CanProceed bool
}

type testState string

const (
	stateA testState = "A"
	stateB testState = "B"
	stateC testState = "C"
)

func getState(e testEntity) testState { return e.Status }

func TestNew_NilGetState(t *testing.T) {
	_, err := New[testEntity, testState](nil, nil)
	if err == nil {
		t.Fatal("expected error for nil getState")
	}
}

func TestNew_DuplicateTransition(t *testing.T) {
	_, err := New(getState, []Transition[testEntity, testState]{
		{From: stateA, To: stateB},
		{From: stateA, To: stateB},
	})
	if err == nil {
		t.Fatal("expected error for duplicate transition")
	}
}

func TestNew_EmptyTransitions(t *testing.T) {
	sm, err := New(getState, []Transition[testEntity, testState]{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	err = sm.Can(testEntity{Status: stateA}, stateB)
	if err == nil {
		t.Fatal("expected error for undefined transition")
	}
}

func TestCan(t *testing.T) {
	guardErr := errors.New("cannot proceed")
	sm, err := New(getState, []Transition[testEntity, testState]{
		{
			From: stateA,
			To:   stateB,
			Guard: func(e testEntity) error {
				if !e.CanProceed {
					return guardErr
				}
				return nil
			},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Allowed
	if err := sm.Can(testEntity{Status: stateA, CanProceed: true}, stateB); err != nil {
		t.Errorf("expected no error, got: %v", err)
	}

	// Guard fails
	err = sm.Can(testEntity{Status: stateA, CanProceed: false}, stateB)
	if err == nil {
		t.Fatal("expected error when guard fails")
	}
	if !errors.Is(err, ErrTransitionDenied) {
		t.Errorf("expected ErrTransitionIllegal, got: %v", err)
	}
	if !errors.Is(err, guardErr) {
		t.Errorf("expected wrapped guard error, got: %v", err)
	}

	// Unknown from state
	if err := sm.Can(testEntity{Status: stateC}, stateB); err == nil {
		t.Error("expected error for unknown from state")
	}

	// Unknown to state
	if err := sm.Can(testEntity{Status: stateA}, stateC); err == nil {
		t.Error("expected error for unknown to state")
	}
}

func TestCan_NilGuard(t *testing.T) {
	sm, err := New(getState, []Transition[testEntity, testState]{
		{From: stateA, To: stateB},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := sm.Can(testEntity{Status: stateA}, stateB); err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

func TestCan_SelfTransition(t *testing.T) {
	sm, err := New(getState, []Transition[testEntity, testState]{
		{From: stateA, To: stateA},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := sm.Can(testEntity{Status: stateA}, stateA); err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

func TestTransitions(t *testing.T) {
	sm, err := New(getState, []Transition[testEntity, testState]{
		{From: stateA, To: stateB},
		{From: stateA, To: stateC},
		{From: stateB, To: stateC},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	reachable := sm.Transitions(stateA)
	if len(reachable) != 2 {
		t.Errorf("expected 2 reachable states from A, got %d", len(reachable))
	}

	reachable = sm.Transitions(stateB)
	if len(reachable) != 1 {
		t.Errorf("expected 1 reachable state from B, got %d", len(reachable))
	}

	reachable = sm.Transitions(stateC)
	if len(reachable) != 0 {
		t.Errorf("expected 0 reachable states from C, got %d", len(reachable))
	}
}
