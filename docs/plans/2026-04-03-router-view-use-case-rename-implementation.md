# Router View Use Case Rename Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Rename the chapter 01 input port and use case from `AddRouter` semantics to `RouterViewUseCase` and `RouterViewInput`.

**Architecture:** The project keeps the same hexagonal package layout and behavior, but the inbound application naming changes from action-style naming to chapter-style naming. Input ports, use case implementation, adapters, tests, and docs must all align on the new names so the boundary language stays consistent.

**Tech Stack:** Go 1.26, standard library testing

---

### Task 1: Update tests and documentation to target the new names

**Files:**
- Modify: `topologyinventory/internal/application/usecases/add_router_test.go`
- Modify: `topologyinventory/internal/framework/adapters/input/cli_test.go`
- Modify: `docs/chapter-01.md`

**Step 1: Write the failing test changes**

Replace `AddRouter` and `AddRouterCommand` references with `RouterViewUseCase` and `RouterViewInput`.

**Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL because the implementation still uses the old names.

### Task 2: Rename the input port and use case implementation

**Files:**
- Create: `topologyinventory/internal/application/ports/input/router_view_use_case.go`
- Create: `topologyinventory/internal/application/usecases/router_view_use_case.go`
- Delete: `topologyinventory/internal/application/ports/input/add_router.go`
- Delete: `topologyinventory/internal/application/usecases/add_router.go`

**Step 1: Implement the renamed input port**

Define `RouterViewInput` and `RouterViewUseCase`.

**Step 2: Implement the renamed use case**

Create the use case implementation with the new naming while preserving behavior.

**Step 3: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS for use-case tests.

### Task 3: Rename adapter wiring and entrypoint usage

**Files:**
- Modify: `topologyinventory/internal/framework/adapters/input/cli.go`
- Modify: `topologyinventory/cmd/routercli/main.go`

**Step 1: Update adapter dependency names**

Make the CLI depend on `RouterViewUseCase` and `RouterViewInput`.

**Step 2: Update main composition**

Construct the renamed use case in the executable entrypoint.

**Step 3: Run final verification**

Run: `go test ./...`
Expected: PASS

Run: `go run ./cmd/routercli`
Expected: successful sample output
