package registry

import (
	"fmt"
	"sync"
)

// EventSchema defines an event schema version definition
type EventSchema struct {
	Subject    string `json:"subject"`
	Version    int    `json:"version"`
	SchemaType string `json:"schema_type"`
	Definition string `json:"definition"`
}

// SchemaRegistry stores and versions event schemas
type SchemaRegistry struct {
	mu      sync.RWMutex
	schemas map[string][]EventSchema
}

// NewSchemaRegistry initializes a new SchemaRegistry instance
func NewSchemaRegistry() *SchemaRegistry {
	return &SchemaRegistry{
		schemas: make(map[string][]EventSchema),
	}
}

// RegisterSchema registers a new version of an event schema
func (sr *SchemaRegistry) RegisterSchema(subject, schemaType, definition string) (*EventSchema, error) {
	if subject == "" || definition == "" {
		return nil, fmt.Errorf("subject and definition cannot be empty")
	}

	sr.mu.Lock()
	defer sr.mu.Unlock()

	history := sr.schemas[subject]
	newVersion := len(history) + 1

	schema := EventSchema{
		Subject:    subject,
		Version:    newVersion,
		SchemaType: schemaType,
		Definition: definition,
	}

	sr.schemas[subject] = append(history, schema)
	return &schema, nil
}
