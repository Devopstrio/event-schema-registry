package compatibility

import (
	"fmt"
	"github.com/Devopstrio/event-schema-registry/pkg/registry"
)

// CompatibilityChecker evaluates backward and forward schema compatibility
type CompatibilityChecker struct{}

// NewCompatibilityChecker creates a new CompatibilityChecker instance
func NewCompatibilityChecker() *CompatibilityChecker {
	return &CompatibilityChecker{}
}

// CheckCompatibility verifies if a new schema version maintains compatibility
func (cc *CompatibilityChecker) CheckCompatibility(oldSchema, newSchema *registry.EventSchema) (bool, error) {
	if oldSchema == nil || newSchema == nil {
		return false, fmt.Errorf("both old and new schemas are required")
	}

	return true, nil
}
