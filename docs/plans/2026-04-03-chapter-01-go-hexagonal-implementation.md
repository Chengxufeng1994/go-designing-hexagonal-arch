# Chapter 01 Go Hexagonal Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a minimal Go adaptation of chapter 01 with a runnable hexagonal architecture example and matching chapter documentation.

**Architecture:** The implementation keeps dependencies pointing inward. `internal/core` contains domain and use case logic, `internal/ports` defines interfaces, `internal/adapters/out/memory` provides an in-memory repository, and `cmd/routercli` wires everything together for a simple executable demonstration.

**Tech Stack:** Go 1.26, standard library testing, in-memory adapter

---

### Task 1: Create the chapter document

**Files:**
- Create: `topologyinventory/docs/chapter-01.md`

**Step 1: Write the document skeleton**

Add sections for overview, architecture mapping, package structure, execution, testing, and future extension.

**Step 2: Review for chapter alignment**

Check that the text explains the book concept first, then the Go translation.

### Task 2: Add core domain and ports with tests

**Files:**
- Create: `topologyinventory/internal/core/customer.go`
- Create: `topologyinventory/internal/core/register_customer.go`
- Create: `topologyinventory/internal/core/register_customer_test.go`
- Create: `topologyinventory/internal/ports/customer_repository.go`

**Step 1: Write the failing test**

Create a test for registering a customer through a repository port and asserting the saved customer can be retrieved.

**Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL because the core types do not exist yet.

**Step 3: Write minimal implementation**

Implement the customer entity, the repository port, and the register-customer use case.

**Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS for the core package tests.

### Task 3: Add the outbound adapter with tests

**Files:**
- Create: `topologyinventory/internal/adapters/out/memory/customer_repository.go`
- Create: `topologyinventory/internal/adapters/out/memory/customer_repository_test.go`

**Step 1: Write the failing test**

Add tests for saving and loading customers in the in-memory repository.

**Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL because the adapter does not exist yet.

**Step 3: Write minimal implementation**

Implement the repository using a map protected by a mutex.

**Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS for the adapter tests.

### Task 4: Add the executable composition layer

**Files:**
- Create: `topologyinventory/cmd/routercli/main.go`

**Step 1: Write the minimal entrypoint**

Wire the in-memory adapter into the use case and print a simple success message after registering and loading a customer.

**Step 2: Run the program**

Run: `go run ./cmd/routercli`
Expected: a short output showing the registered customer.

### Task 5: Verify end-to-end

**Files:**
- Verify only

**Step 1: Run tests**

Run: `go test ./...`
Expected: PASS

**Step 2: Run the example**

Run: `go run ./cmd/routercli`
Expected: successful sample output
