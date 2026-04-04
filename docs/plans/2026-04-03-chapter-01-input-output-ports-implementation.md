# Chapter 01 Input Output Ports Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Restructure the chapter 01 Go example to follow the book's `application/ports`, `application/usecases`, and `framework/adapters` layout, with explicit input and output separation.

**Architecture:** The refactor keeps the book's terminology visible while preserving Go module boundaries under `internal/`. Domain logic lives in `internal/domain`, use-case contracts live in `internal/application/ports/input`, persistence contracts live in `internal/application/ports/output`, use-case orchestration lives in `internal/application/usecases`, and concrete adapters live in `internal/framework/adapters/input` and `internal/framework/adapters/output`.

**Tech Stack:** Go 1.26, standard library testing, in-memory repository, CLI composition

---

### Task 1: Update documentation and tests to target the final layout

**Files:**
- Modify: `topologyinventory/chapter-01.md`
- Modify: `topologyinventory/internal/application/add_router_test.go`
- Modify: `topologyinventory/internal/framework/router_repository_test.go`

**Step 1: Point the project description to the new package layout**

Rewrite the document so it references `ports/input`, `ports/output`, `usecases`, and `adapters/input|output`.

**Step 2: Move tests to the final package paths**

Update tests so they import the final internal package layout.

**Step 3: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL because the final package layout does not exist yet.

### Task 2: Implement the application ports and use case

**Files:**
- Create: `topologyinventory/internal/application/ports/input/add_router.go`
- Create: `topologyinventory/internal/application/ports/output/router_repository.go`
- Create: `topologyinventory/internal/application/usecases/add_router.go`
- Create: `topologyinventory/internal/application/usecases/add_router_test.go`

**Step 1: Write the failing test**

Define the use-case behavior through the final package path.

**Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL because the final use-case and ports do not exist yet.

**Step 3: Write minimal implementation**

Implement the input contract, output contract, and `AddRouter` use case.

**Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS for the use-case package.

### Task 3: Implement input and output adapters

**Files:**
- Create: `topologyinventory/internal/framework/adapters/input/cli.go`
- Create: `topologyinventory/internal/framework/adapters/output/router_repository.go`
- Create: `topologyinventory/internal/framework/adapters/output/router_repository_test.go`

**Step 1: Write the failing adapter test**

Define repository behavior through the final output adapter path.

**Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL because the adapter has not been implemented yet.

**Step 3: Write minimal implementation**

Implement the in-memory output adapter and a small input adapter that invokes the use case.

**Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS for adapter tests.

### Task 4: Update entrypoint and remove superseded structure

**Files:**
- Modify: `topologyinventory/cmd/routercli/main.go`
- Delete: `topologyinventory/internal/application/add_router.go`
- Delete: `topologyinventory/internal/application/add_router_test.go`
- Delete: `topologyinventory/internal/framework/router_repository.go`
- Delete: `topologyinventory/internal/framework/router_repository_test.go`

**Step 1: Rewire main to the final package layout**

Compose the CLI input adapter with the in-memory output adapter and use-case implementation.

**Step 2: Remove the old intermediate files**

Delete the pre-ports/usecases/adapters package files.

**Step 3: Run final verification**

Run: `go test ./...`
Expected: PASS

Run: `go run ./cmd/routercli`
Expected: successful sample output
