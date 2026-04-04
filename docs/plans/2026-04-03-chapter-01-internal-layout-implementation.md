# Chapter 01 Internal Layout Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Restructure the chapter 01 Go example so it follows the book's `application`, `domain`, and `framework` terminology while keeping those packages under `internal/`.

**Architecture:** The refactor keeps the chapter 01 concepts visible in the codebase and uses `internal/domain`, `internal/application`, and `internal/framework` to avoid leaking implementation packages outside the module. The runnable example remains a minimal router use case with an in-memory repository and a small composition root in `cmd/routercli`.

**Tech Stack:** Go 1.26, standard library testing, in-memory repository

---

### Task 1: Update chapter documentation

**Files:**
- Modify: `topologyinventory/chapter-01.md`

**Step 1: Rewrite the document structure**

Describe the chapter using the book's three terms: `domain`, `application`, and `framework`, and explain why the Go version nests them under `internal/`.

**Step 2: Verify path examples**

Check that all paths in the document match the new package layout.

### Task 2: Add failing tests for the new structure

**Files:**
- Modify: `topologyinventory/application/add_router_test.go`
- Modify: `topologyinventory/framework/router_repository_test.go`
- Create: `topologyinventory/internal/domain/router_test.go`

**Step 1: Point tests at the internal layout**

Update test imports so they expect `topologyinventory/internal/application`, `topologyinventory/internal/domain`, and `topologyinventory/internal/framework`.

**Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL because the new internal packages do not exist yet.

### Task 3: Implement the new chapter 01 packages

**Files:**
- Create: `topologyinventory/internal/domain/router.go`
- Create: `topologyinventory/internal/application/add_router.go`
- Create: `topologyinventory/internal/framework/router_repository.go`

**Step 1: Write the minimal domain**

Implement the `Router` entity and chapter-level errors in `internal/domain`.

**Step 2: Write the minimal application use case**

Implement `AddRouter` and its command, depending on a repository abstraction.

**Step 3: Write the minimal framework adapter**

Implement an in-memory `RouterRepository`.

**Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS for the new chapter 01 packages.

### Task 4: Update the executable entrypoint

**Files:**
- Modify: `topologyinventory/cmd/routercli/main.go`

**Step 1: Rewire main**

Compose the new `internal/framework` repository with the `internal/application` use case and print a short router message.

**Step 2: Run the example**

Run: `go run ./cmd/routercli`
Expected: successful output for a sample router.

### Task 5: Remove the old experimental structure

**Files:**
- Delete: `topologyinventory/application/add_router_test.go`
- Delete: `topologyinventory/framework/router_repository_test.go`
- Delete: `topologyinventory/internal/adapters/out/memory/customer_repository.go`
- Delete: `topologyinventory/internal/adapters/out/memory/customer_repository_test.go`
- Delete: `topologyinventory/internal/core/customer.go`
- Delete: `topologyinventory/internal/core/register_customer.go`
- Delete: `topologyinventory/internal/core/register_customer_test.go`
- Delete: `topologyinventory/internal/ports/customer_repository.go`

**Step 1: Remove the superseded files**

Delete the old customer-based structure and the temporary root-level tests created during the interrupted refactor.

**Step 2: Run final verification**

Run: `go test ./...`
Expected: PASS

Run: `go run ./cmd/routercli`
Expected: successful sample output
