# Chapter 01

## Overview

Chapter 01 introduces the central promise of hexagonal architecture: business logic should not depend on delivery mechanisms or persistence details. The book presents this through three major areas: `domain`, `application`, and `framework`.

This Go version follows those chapter terms directly, but places them under `internal/` so the code also fits normal Go project boundaries.

## Why Hexagonal Architecture?

Hexagonal architecture exists to stop business rules from being trapped inside frameworks, transport layers, or persistence code. When an application is built around HTTP handlers, ORM models, or infrastructure classes, the real behavior of the system becomes harder to test, reuse, and change.

In this chapter's example, the important behavior is simple: retrieve routers that match a given type. Even for a small use case like this, the architecture still matters. The domain should define what a router is, the application should define how routers are retrieved, and the framework should only provide ways to interact with the outside world.

That separation gives three practical benefits:

- business logic can be tested without stdin or file I/O
- adapters can be replaced without changing the core logic
- the codebase shows dependency direction clearly from outside to inside

## Technical Requirements

For this Go version of chapter 01, the technical requirements are intentionally small:

- model `Router`, `RouterID`, and `RouterType` in the domain
- expose a `RouterViewUseCase` boundary in the application layer
- implement the input port so it retrieves routers through an output port
- provide one input adapter using stdin-oriented interaction
- provide one output adapter using file-style seeded data
- allow filtering routers by router type
- keep the dependency direction pointing inward at all times

## Reviewing Software Architecture

When reviewing whether this implementation is actually hexagonal, the key questions are structural rather than cosmetic:

- does the domain depend on framework code
- does the use case depend on a concrete adapter
- can adapters be replaced without rewriting domain logic
- are dependencies pointing inward from adapters to application to domain

In the current codebase, the answer is yes for the intended architecture:

- the domain defines router concepts and predicates
- the application boundary is expressed as a use-case interface
- the input port implementation depends on an output port abstraction
- the stdin and file adapters stay at the framework edge

## Understanding Hexagonal Architecture

The easiest way to understand the architecture is to follow one request through the system:

1. the stdin adapter receives a router type from the outside world
2. it converts that router type into a domain predicate
3. the use case receives that predicate as its boundary input
4. the input port asks the output port for available routers
5. the domain selects routers that satisfy the predicate
6. the filtered routers are returned back through the adapter

This is the core chapter 01 lesson: the application core should not care whether the input came from stdin, HTTP, messaging, or tests, and it should not care whether routers came from a file, database, or API.

## Architecture Mapping

The book's core ideas map to this project as follows:

- `internal/domain` contains the `Router` entity, a `RouterID` value object, a validated `RouterType`, and domain-specific validation errors
- `internal/application/usecases` contains the `RouterViewUseCase` interface
- `internal/application/ports/input` contains the `RouterViewInputPort` implementation
- `internal/application/ports/output` contains the `RouterViewOutputPort` interface
- `internal/framework/adapters/input/stdin` contains the stdin-oriented CLI adapter used by the executable
- `internal/framework/adapters/output/file` contains the file-style adapter that provides routers
- `cmd/app` composes the application at the edge

The dependency direction still points inward. Input adapters depend on the use-case interface. Output adapters implement the output port. The input port implementation depends on the output port and domain logic. The domain depends on nothing else.

## Package Structure

```text
go-designning-hexagonal-arch/
├── docs/chapter-01.md
└── davivieira
    ├── cmd/app
    └── internal
        ├── application
        │   ├── ports
        │   │   ├── input
        │   │   └── output
        │   └── usecases
        ├── domain
        └── framework
            └── adapters
                ├── input
                │   └── stdin
                └── output
                    └── file
```

## Minimal Example

The chapter example queries routers of a specific type through an application use case and fetches available routers through an output port. A file-style adapter provides the source data so the example stays focused on chapter 01 boundaries instead of external infrastructure.

This gives us one clear path to study:

1. `main` wires the CLI adapter, the `RouterViewInputPort`, and the file adapter together.
2. the CLI adapter calls the `RouterViewUseCase` interface with a requested router type
3. the `RouterViewInputPort` fetches routers through the output port and filters them in the domain using `RouterType`
4. the file adapter returns the available routers

## Why This Shape Fits Go

This layout avoids over-layering while still making the architecture visible:

- `internal/domain` keeps the business model isolated
- `internal/application/usecases` exposes the application boundary
- `internal/application/ports` makes inbound and outbound implementation points explicit
- `internal/framework/adapters` makes external concerns replaceable
- `internal/` keeps these chapter-specific implementation packages from becoming public API

For chapter 01, this is enough structure to follow the book closely without forcing Java-style packaging into Go.

## Summary

Chapter 01 establishes the boundary lines for the rest of the system. In this Go version:

- the domain owns router concepts and router selection rules
- the application layer defines the use-case boundary and port contracts
- the framework layer provides stdin and file adapters
- composition happens in `cmd/app`

The implementation is intentionally small, but it already demonstrates the main hexagonal principle: infrastructure supports the application, not the other way around.

## Questions

Use these questions when reviewing or discussing the chapter:

- Why is `RouterPredicate` in the domain instead of the framework layer?
- Why does the stdin adapter translate input before calling the use case?
- Why does the input port depend on an output port interface rather than a file adapter directly?
- What would change if the output adapter were replaced by PostgreSQL?
- Is `RouterType` business knowledge or infrastructure detail?

## Further Reading Answers

Some likely follow-up answers after chapter 01:

- If you add HTTP later, it should be another input adapter, not a rewrite of the use case.
- If you add database persistence later, it should be another output adapter behind the same output port.
- If the filtering rules become more complex, they should still stay in the domain, because they describe business selection logic.
- If multiple delivery mechanisms need the same use case, the use-case interface should stay stable while adapters vary.

## Run

```bash
cd davivieira
go run ./cmd/app
```

If the local sandbox blocks the default Go build cache, run:

```bash
cd davivieira
GOCACHE=$(pwd)/.gocache go run ./cmd/app
```

## Test

```bash
cd davivieira
go test ./...
```

## Next Steps

Later chapters can extend this baseline by adding:

- more application services
- additional framework implementations
- input adapters such as HTTP
- persistent infrastructure such as PostgreSQL
