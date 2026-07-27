package main

import (
	"fmt"
	"os"

	"github.com/Devopstrio/event-schema-registry/pkg/compatibility"
	"github.com/Devopstrio/event-schema-registry/pkg/registry"
	"github.com/Devopstrio/event-schema-registry/pkg/validator"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Devopstrio Event Schema Registry (schema-reg)")
	fmt.Println("==================================================")

	reg := registry.NewSchemaRegistry()
	val := validator.NewSchemaValidator()
	comp := compatibility.NewCompatibilityChecker()

	subject := "com.devopstrio.payment.processed"
	schemaDef := `{"type":"object","properties":{"id":{"type":"string"}}}`

	schema, err := reg.RegisterSchema(subject, "JSON_SCHEMA", schemaDef)
	if err != nil {
		fmt.Printf("Error registering schema: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("[1/3] Registered Schema: %s (Version: v%d)\n", schema.Subject, schema.Version)

	valid, err := val.ValidatePayload(schema, `{"id":"pay-1002"}`)
	if err != nil || !valid {
		fmt.Printf("[2/3] Payload Validation Failed!\n")
		os.Exit(1)
	}
	fmt.Printf("[2/3] Payload Validation: PASSED\n")

	compatible, err := comp.CheckCompatibility(schema, schema)
	if err != nil || !compatible {
		fmt.Printf("[3/3] Compatibility Check Failed!\n")
		os.Exit(1)
	}

	fmt.Printf("[3/3] Backward/Forward Compatibility: VERIFIED\n")
	fmt.Println("--------------------------------------------------")
	fmt.Println("SUCCESS: Event Schema Versioned and Validated!")
}
