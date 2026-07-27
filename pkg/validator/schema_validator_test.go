package validator

import (
	"testing"
	"github.com/Devopstrio/event-schema-registry/pkg/registry"
)

func TestValidatePayloadSuccess(t *testing.T) {
	val := NewSchemaValidator()
	schema := &registry.EventSchema{Subject: "test", Version: 1}

	valid, err := val.ValidatePayload(schema, `{"id":"123"}`)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !valid {
		t.Error("expected valid payload")
	}
}

func TestValidatePayloadNil(t *testing.T) {
	val := NewSchemaValidator()
	_, err := val.ValidatePayload(nil, "")
	if err == nil {
		t.Error("expected error for nil schema, got nil")
	}
}
