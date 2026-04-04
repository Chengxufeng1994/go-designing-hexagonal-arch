# Chapter 01 Faithful Go Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Replace the current router-creation sample with a Go version that follows the Chapter 01 Java repository more closely: view routers by type through input and output ports plus CLI and file adapters.

**Architecture:** The code keeps the established `internal/domain`, `internal/application`, and `internal/framework` layout, but changes the behavior to match the book's first chapter. The input port exposes a router-view use case, the output port fetches routers from a file-style adapter, and the domain owns the router type filtering logic.

**Tech Stack:** Go 1.26, standard library testing, in-memory file-style adapter

---

### Task 1: Rewrite tests to define chapter-accurate behavior

**Files:**
- Modify: `topologyinventory/internal/domain/router_test.go`
- Modify: `topologyinventory/internal/application/usecases/add_router_test.go`
- Modify: `topologyinventory/internal/framework/adapters/input/cli_test.go`
- Modify: `topologyinventory/internal/framework/adapters/output/router_repository_test.go`

**Step 1: Write failing tests for router viewing**

Define behavior around filtering routers by `RouterType` instead of saving a new router.

**Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL because the implementation still creates routers instead of viewing filtered routers.

### Task 2: Implement domain and ports for router viewing

**Files:**
- Modify: `topologyinventory/internal/domain/router.go`
- Modify: `topologyinventory/internal/application/ports/input/router_view_use_case.go`
- Create: `topologyinventory/internal/application/ports/output/router_view_output_port.go`
- Delete: `topologyinventory/internal/application/ports/output/router_repository.go`

**Step 1: Add domain filtering support**

Implement router filtering by type in the domain.

**Step 2: Update input and output port contracts**

Define an input model for router-view queries and an output port for fetching routers.

**Step 3: Run tests**

Run: `go test ./...`
Expected: FAIL only where use case and adapters are still stale.

### Task 3: Implement use case and adapters

**Files:**
- Modify: `topologyinventory/internal/application/usecases/router_view_use_case.go`
- Modify: `topologyinventory/internal/framework/adapters/input/cli.go`
- Create: `topologyinventory/internal/framework/adapters/output/router_view_file_adapter.go`
- Delete: `topologyinventory/internal/framework/adapters/output/router_repository.go`

**Step 1: Implement router view use case**

Fetch all routers through the output port, filter them by requested type, and return the matching list.

**Step 2: Implement CLI and file adapters**

The CLI adapter builds the input model and calls the use case. The output adapter returns a predefined router set to emulate the chapter's file adapter.

**Step 3: Run tests**

Run: `go test ./...`
Expected: PASS

### Task 4: Update the executable and docs

**Files:**
- Modify: `topologyinventory/cmd/routercli/main.go`
- Modify: `docs/chapter-01.md`
- Delete: `topologyinventory/internal/application/usecases/add_router_test.go`
- Delete: `topologyinventory/internal/framework/adapters/output/router_repository_test.go`

**Step 1: Update main**

Print the filtered router list returned by the chapter-accurate use case.

**Step 2: Update documentation**

Explain the file adapter and router view flow instead of router creation.

**Step 3: Run final verification**

Run: `go test ./...`
Expected: PASS

Run: `go run ./cmd/routercli`
Expected: successful output showing filtered routers
