<div align="center">

<img src="https://raw.githubusercontent.com/Devopstrio/.github/main/assets/Browser_logo.png" height="90" alt="Devopstrio Logo" />

# event-schema-registry

### High-Performance Golang Event Schema Registry & Compatibility Engine

[![Build Status](https://img.shields.io/badge/Build-Passing-brightgreen?style=flat-square)](https://devopstrio.co.uk)
[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8.svg?style=flat-square)](https://go.dev)
[![Schema Registry](https://img.shields.io/badge/Schema-JSON_Avro-623CE4?style=flat-square)](https://devopstrio.co.uk)

</div>

---

## ⚡ Technical Overview & Registry Scope

The **Event Schema Registry** is a central schema versioning, validation, and compatibility engine written in **pure Golang (Go)**.

It ensures backward and forward compatibility for CloudEvents and Kafka topic payloads, preventing breaking contract changes across microservice architectures.

![Event Schema Registry Architecture](docs/images/architecture_diagram.jpg)

---

## 🔄 Schema Registration Sequence Flow

```mermaid
flowchart TD
    Producer[Event Publisher / Producer Service] -->|1. Submit New Schema Version| Registry[Schema Registry Engine]
    Registry -->|2. Evaluate Backward/Forward Rules| Compatibility[Compatibility Checker Module]
    Compatibility --> IsCompatible{Is Schema Compatible?}
    IsCompatible -- Incompatible Breaking Change --> Error[Reject Registration & Return 409 Conflict]
    IsCompatible -- Compatible Schema --> Validator[Schema Validator Module]
    Validator -->|3. Store & Register Version| Storage["Schema Storage Repository (JSON / Avro)"]
```

---

## 📂 Repository Directory Layout

```
event-schema-registry/
├── .github/
│   └── workflows/
│       └── registry-ci.yml      # Go CI test pipeline
├── docs/
│   ├── ARCHITECTURE.md          # Architectural specification document
│   ├── deployment-guide.md      # Integration & CLI manual
│   └── images/
│       └── architecture_diagram.jpg # Visual blueprint diagram
├── go.mod                       # Go module manifest
├── go.sum                       # Tracked checksum lockfile
├── main.go                      # Go CLI entrypoint (schema-reg)
├── main_test.go                 # Integration test suite
├── pkg/
│   ├── registry/
│   │   ├── schema_registry.go   # Schema storage & versioning engine
│   │   └── schema_registry_test.go # Schema registry unit tests
│   ├── validator/
│   │   ├── schema_validator.go  # Schema payload validator
│   │   └── schema_validator_test.go # Schema validator unit tests
│   └── compatibility/
│       ├── checker.go           # Compatibility checker engine
│       └── checker_test.go      # Compatibility checker unit tests
├── .gitignore                   # Git ignore file
└── README.md                    # Engine documentation
```

---

## 🚀 Quick Start Guide

### 1. Installation & Binary Compilation

```bash
# Clone repository
git clone https://github.com/Devopstrio/event-schema-registry.git
cd event-schema-registry

# Build Go binary
go build -o schema-reg main.go
```

### 2. Execute Schema Registry Engine

```bash
./schema-reg
```

### 3. Run Native Go Test Suite

```bash
go test -v ./...
```

<div align="center">

<sub>&copy; 2026 Devopstrio &mdash; Engineering Uninterrupted Global Workforce Productivity.</sub>

</div>
