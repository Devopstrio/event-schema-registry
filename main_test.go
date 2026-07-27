package main

import (
	"testing"
	"github.com/Devopstrio/event-schema-registry/pkg/compatibility"
	"github.com/Devopstrio/event-schema-registry/pkg/registry"
	"github.com/Devopstrio/event-schema-registry/pkg/validator"
)

func TestMainSchemaRegistryPipeline(t *testing.T) {
	reg := registry.NewSchemaRegistry()
	val := validator.NewSchemaValidator()
	comp := compatibility.NewCompatibilityChecker()

	schema, err := reg.RegisterSchema("test-subject", "JSON", `{"type":"string"}`)
	if err != nil {
		t.Fatalf("register error: %v", err)
	}

	valid, err := val.ValidatePayload(schema, `"test"`)
	if err != nil || !valid {
		t.Fatalf("validation error: %v", err)
	}

	compatible, err := comp.CheckCompatibility(schema, schema)
	if err != nil || !compatible {
		t.Fatalf("compatibility error: %v", err)
	}
}
