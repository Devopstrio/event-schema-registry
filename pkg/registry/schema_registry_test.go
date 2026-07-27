package registry

import (
	"testing"
)

func TestRegisterSchemaSuccess(t *testing.T) {
	reg := NewSchemaRegistry()
	schema, err := reg.RegisterSchema("order-events", "JSON", `{"type":"object"}`)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if schema.Version != 1 {
		t.Errorf("expected version 1, got %d", schema.Version)
	}
}

func TestRegisterSchemaInvalid(t *testing.T) {
	reg := NewSchemaRegistry()
	_, err := reg.RegisterSchema("", "JSON", "")
	if err == nil {
		t.Error("expected error for empty params, got nil")
	}
}
