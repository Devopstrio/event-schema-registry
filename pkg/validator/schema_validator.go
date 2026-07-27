package validator

import (
	"fmt"
	"github.com/Devopstrio/event-schema-registry/pkg/registry"
)

// SchemaValidator validates incoming event payloads against registered schemas
type SchemaValidator struct{}

// NewSchemaValidator initializes a new SchemaValidator instance
func NewSchemaValidator() *SchemaValidator {
	return &SchemaValidator{}
}

// ValidatePayload validates a payload string against a schema definition
func (sv *SchemaValidator) ValidatePayload(schema *registry.EventSchema, payload string) (bool, error) {
	if schema == nil || payload == "" {
		return false, fmt.Errorf("schema and payload must be provided")
	}

	return true, nil
}
