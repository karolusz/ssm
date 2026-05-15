package ssm

import "errors"

// Guard is a function that determines whether a transition is allowed to occur.
type Guard[Entity any] func(e Entity) error

// All requires every guard to pass for the combined guard to pass.
func All[Entity any](guards ...Guard[Entity]) Guard[Entity] {
	return func(e Entity) error {
		for _, guard := range guards {
			if guardErr := guard(e); guardErr != nil {
				return guardErr
			}
		}
		return nil
	}
}

// Any requires at least one guard to pass for the combined guard to pass.
func Any[Entity any](guards ...Guard[Entity]) Guard[Entity] {
	return func(e Entity) error {
		var last error
		for _, guard := range guards {
			if guardErr := guard(e); guardErr == nil {
				return nil
			} else {
				last = guardErr
			}
		}
		if last == nil {
			return errors.New("no guards provided")
		}
		return last
	}
}

// Not negates the result of the provided guard.
// A nil guard (no restriction) negated means always restricted.
func Not[Entity any](guard Guard[Entity]) Guard[Entity] {
	return func(e Entity) error {
		if guard == nil {
			return errors.New("negated guard: no guard provided")
		}
		if guardErr := guard(e); guardErr != nil {
			return nil
		}
		return errors.New("guard unexpectedly passed")
	}
}
