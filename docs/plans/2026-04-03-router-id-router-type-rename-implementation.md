# Router ID Router Type Rename Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Rename the chapter 01 router fields from `ID` and `Type` to `RouterID` and `RouterType` across domain, ports, use cases, adapters, tests, and documentation.

**Architecture:** The change preserves the current hexagonal structure and only adjusts the naming of the router identity and type fields. All application ports, use cases, adapters, tests, and docs must agree on the new names so the project stays internally consistent.

**Tech Stack:** Go 1.26, standard library testing

---

### Task 1: Update tests and documentation to the new names

**Files:**
- Modify: `topologyinventory/internal/domain/router_test.go`
- Modify: `topologyinventory/internal/application/usecases/add_router_test.go`
- Modify: `topologyinventory/internal/framework/adapters/input/cli_test.go`
- Modify: `topologyinventory/internal/framework/adapters/output/router_repository_test.go`
- Modify: `docs/chapter-01.md`

**Step 1: Write the failing test changes**

Replace `ID` and `Type` expectations with `RouterID` and `RouterType`.

**Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL because the implementation still uses the old field names.

### Task 2: Rename the domain model and dependent contracts

**Files:**
- Modify: `topologyinventory/internal/domain/router.go`
- Modify: `topologyinventory/internal/application/ports/input/add_router.go`
- Modify: `topologyinventory/internal/application/ports/output/router_repository.go`
- Modify: `topologyinventory/internal/application/usecases/add_router.go`

**Step 1: Update the domain model**

Rename the `Router` fields and constructor assignments to `RouterID` and `RouterType`.

**Step 2: Update application contracts**

Rename command fields and any usages in the use case implementation.

**Step 3: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS for domain and use-case tests.

### Task 3: Rename adapters and entrypoint usage

**Files:**
- Modify: `topologyinventory/internal/framework/adapters/input/cli.go`
- Modify: `topologyinventory/internal/framework/adapters/output/router_repository.go`
- Modify: `topologyinventory/cmd/routercli/main.go`

**Step 1: Update adapters**

Rename field access so input and output adapters use `RouterID` and `RouterType`.

**Step 2: Update main**

Rename the printed and retrieved field usages to match the new names.

**Step 3: Run final verification**

Run: `go test ./...`
Expected: PASS

Run: `go run ./cmd/routercli`
Expected: successful sample output
