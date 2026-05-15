package ssm

import (
	"errors"
	"testing"
)

func okGuard(e testEntity) error     { return nil }
func failGuard(e testEntity) error   { return errors.New("fail") }
func failWith(msg string) Guard[testEntity] {
	return func(e testEntity) error { return errors.New(msg) }
}

func TestAll(t *testing.T) {
	tests := []struct {
		name    string
		guards  []Guard[testEntity]
		wantErr bool
	}{
		{"all pass", []Guard[testEntity]{okGuard, okGuard}, false},
		{"first fails", []Guard[testEntity]{failGuard, okGuard}, true},
		{"second fails", []Guard[testEntity]{okGuard, failGuard}, true},
		{"no guards", []Guard[testEntity]{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := All(tt.guards...)(testEntity{})
			if (err != nil) != tt.wantErr {
				t.Errorf("All() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestAny(t *testing.T) {
	tests := []struct {
		name    string
		guards  []Guard[testEntity]
		wantErr bool
	}{
		{"one passes", []Guard[testEntity]{failGuard, okGuard}, false},
		{"all fail", []Guard[testEntity]{failWith("a"), failWith("b")}, true},
		{"no guards", []Guard[testEntity]{}, true},
		{"first passes", []Guard[testEntity]{okGuard, failGuard}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Any(tt.guards...)(testEntity{})
			if (err != nil) != tt.wantErr {
				t.Errorf("Any() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestNot(t *testing.T) {
	tests := []struct {
		name    string
		guard   Guard[testEntity]
		wantErr bool
	}{
		{"guard fails → Not passes", failGuard, false},
		{"guard passes → Not fails", okGuard, true},
		{"nil guard → always fails", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Not(tt.guard)(testEntity{})
			if (err != nil) != tt.wantErr {
				t.Errorf("Not() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}
