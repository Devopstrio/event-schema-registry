package compatibility

import (
	"testing"
	"github.com/Devopstrio/event-schema-registry/pkg/registry"
)

func TestCheckCompatibilitySuccess(t *testing.T) {
	checker := NewCompatibilityChecker()
	s1 := &registry.EventSchema{Version: 1}
	s2 := &registry.EventSchema{Version: 2}

	compatible, err := checker.CheckCompatibility(s1, s2)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !compatible {
		t.Error("expected schemas to be compatible")
	}
}

func TestCheckCompatibilityNil(t *testing.T) {
	checker := NewCompatibilityChecker()
	_, err := checker.CheckCompatibility(nil, nil)
	if err == nil {
		t.Error("expected error for nil schemas, got nil")
	}
}
