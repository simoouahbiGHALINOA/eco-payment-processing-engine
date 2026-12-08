# eco-payment-processing-engine

An in-memory, idempotent transfer ledger for payment workflow prototypes.

## What this project does

A Go starter for exercising transfer validation, idempotency, and balance checks against an in-memory ledger. It does not contact a bank, payment provider, or move real money.

## What you will find

- A small, typed domain library implementing the core behavior.
- A runnable command-line example with no external service dependency.
- Focused tests for the supported behavior and important invalid inputs.
- CI checks and short design/development notes.

## Requirements

- Go 1.25 or newer.

## Run the example

```powershell
go run ./cmd/demo
```

## Validate changes

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Boundaries

This repository is a working starter, not a production-ready platform. The README and [architecture notes](docs/architecture.md) describe what is intentionally out of scope. No license is granted by this repository unless one is added separately.

## Documentation

- [Architecture](docs/architecture.md)
- [Development](docs/development.md)
