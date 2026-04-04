# Chapter 01 Go Hexagonal Design

## Goal

Create a Go adaptation of chapter 01 that preserves the core hexagonal architecture ideas from the book while using package boundaries and naming that are idiomatic for Go.

## Scope

The first chapter implementation will be intentionally small. It will include:

- a minimal domain model
- one application use case
- inbound and outbound ports
- an in-memory outbound adapter
- a simple CLI-style entrypoint that wires dependencies
- a chapter document that explains the mapping from book concepts to the Go code

It will not include HTTP transport, database integration, or external framework setup.

## Architecture

The code will use a compromise between strict layered separation and pragmatic Go packaging:

- `cmd/routercli` will compose the application
- `internal/core` will contain the domain model and use case implementation
- `internal/ports` will define inbound and outbound ports
- `internal/adapters/out/memory` will provide an in-memory repository implementation

The dependency direction is inward only. Adapters depend on ports. The use case depends on ports. The domain stays free of infrastructure concerns.

## Minimal Use Case

The sample use case will register a customer and retrieve it through an outbound repository port. This is enough to demonstrate:

- business behavior living in the core
- persistence abstracted behind a port
- adapters being swappable
- composition happening at the edge

## Testing Strategy

Tests will focus on the application core and the in-memory adapter:

- use case tests will verify interaction through the outbound port
- domain tests will verify basic invariants
- adapter tests will verify repository behavior where needed

## Documentation

`chapter-01.md` will explain:

- what chapter 01 tries to teach
- how the Go project maps those ideas
- what each package represents
- how to run and test the example
- what later chapters can extend
