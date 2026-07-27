# Developer & Integration Guide: Event Schema Registry

This guide outlines installation, Golang compilation, schema registration, and testing.

## 1. Installation

```bash
git clone https://github.com/Devopstrio/event-schema-registry.git
cd event-schema-registry

# Build Go binary
go build -o schema-reg main.go
```

## 2. Running Schema Registry CLI

```bash
./schema-reg
```

## 3. Running Go Unit Test Suite

```bash
go test -v ./...
```
