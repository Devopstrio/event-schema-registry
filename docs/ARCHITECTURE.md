# Event Schema Registry Architecture

The **Event Schema Registry** provides versioning, JSON/Avro schema validation, and backward/forward compatibility checking written in **pure Golang (Go)**.

![Event Schema Registry Architecture](images/architecture_diagram.jpg)

## Component Sequence Diagram

```mermaid
flowchart TD
    Producer[Event Publisher / Producer Service] -->|1. Submit New Schema Version| Registry[Schema Registry Engine]
    Registry -->|2. Evaluate Backward/Forward Rules| Compatibility[Compatibility Checker Module]
    Compatibility --> IsCompatible{Is Schema Compatible?}
    IsCompatible -- Incompatible Breaking Change --> Error[Reject Registration & Return 409 Conflict]
    IsCompatible -- Compatible Schema --> Validator[Schema Validator Module]
    Validator -->|3. Store & Register Version| Storage["Schema Storage Repository (JSON / Avro)"]
```

## Core Engine Packages

1. **Schema Registry (`pkg/registry/schema_registry.go`)**
   - Manages versioning history and schema definitions.

2. **Schema Validator (`pkg/validator/schema_validator.go`)**
   - Validates event payload strings against registered schema definitions.

3. **Compatibility Checker (`pkg/compatibility/checker.go`)**
   - Checks backward and forward schema compatibility rules before registration.

4. **CLI Entrypoint (`main.go`)**
   - Command-line interface (`schema-reg`) for registering and validating event schemas.
