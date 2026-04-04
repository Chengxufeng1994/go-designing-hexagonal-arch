# Router Value Objects Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Replace plain string router fields with proper `RouterID` and `RouterType` value object structs across the chapter 01 Go implementation.

**Architecture:** The domain will own two value objects, `RouterID` and `RouterType`, each with constructor and accessor behavior. The `Router` aggregate, filtering logic, adapters, use case contracts, tests, and documentation must all use these value objects consistently so chapter 01 remains structurally coherent.

**Tech Stack:** Go 1.26, standard library testing

---

### Task 1: Update tests to require value objects

**Files:**
- Modify: `topologyinventory/internal/domain/router_test.go`
- Modify: `topologyinventory/internal/application/usecases/router_view_input_port_test.go`
- Modify: `topologyinventory/internal/framework/adapters/input/router_view_cli_adapter_test.go`
- Modify: `topologyinventory/internal/framework/adapters/output/router_view_file_adapter_test.go`

**Step 1: Write the failing test changes**

Make tests assert through value-object constructors and accessors instead of raw strings.

**Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL because the implementation still uses raw strings.

### Task 2: Implement domain value objects

**Files:**
- Create: `topologyinventory/internal/domain/router_id.go`
- Create: `topologyinventory/internal/domain/router_type.go`
- Modify: `topologyinventory/internal/domain/router.go`

**Step 1: Add `RouterID` and `RouterType`**

Implement constructors and `String()` accessors with minimal validation.

**Step 2: Update `Router` and filtering**

Make `Router` hold the value objects and make filtering work through `RouterType`.

**Step 3: Run tests**

Run: `go test ./...`
Expected: FAIL only where application and adapters still use raw strings.

### Task 3: Update application and adapters

**Files:**
- Modify: `topologyinventory/internal/application/usecases/router_view_use_case.go`
- Modify: `topologyinventory/internal/application/ports/input/router_view_input_port.go`
- Modify: `topologyinventory/internal/framework/adapters/input/router_view_cli_adapter.go`
- Modify: `topologyinventory/internal/framework/adapters/output/router_view_file_adapter.go`
- Modify: `topologyinventory/cmd/routercli/main.go`
- Modify: `docs/chapter-01.md`

**Step 1: Propagate value objects**

Make use cases and adapters construct and consume `RouterID` and `RouterType`.

**Step 2: Update documentation**

Explain that the domain now models router identity and type as value objects.

**Step 3: Run final verification**

Run: `go test ./...`
Expected: PASS

Run: `GOCACHE=$(pwd)/.gocache go run ./cmd/routercli`
Expected: successful output showing filtered routers
