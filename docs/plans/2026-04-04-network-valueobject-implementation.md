# Network ValueObject Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Refactor `Network` into a structured chapter 2 value object containing `IP`, `name`, and `cidr`.

**Architecture:** Replace the current single-string `Network` with a proper value object aligned with the Java record model. Validation belongs in the constructor, while entity code keeps treating `Network` as an immutable value object.

**Tech Stack:** Go 1.26, standard library testing

---

### Task 1: Update tests and constructor call sites

**Files:**
- Modify: `topologyinventory/internal/domain/valueobject/network_test.go`
- Modify: `topologyinventory/internal/domain/inventorycore/entity/switch_test.go`
- Modify: `topologyinventory/internal/domain/inventorycore/entity/router_test.go`

**Step 1: Write the failing tests**

Change `NewNetwork(...)` calls to use `IP`, `name`, and `cidr`, and assert the record-style string representation.

**Step 2: Run test to verify it fails**

Run: `go test ./internal/domain/...`
Expected: FAIL because `Network` still accepts a single string.

### Task 2: Implement the new value object

**Files:**
- Modify: `topologyinventory/internal/domain/valueobject/network.go`

**Step 1: Replace the string-only implementation**

Add fields for `address`, `name`, and `cidr`, validate CIDR range, and expose getters plus `String()`.

**Step 2: Run focused tests**

Run: `go test ./internal/domain/...`
Expected: PASS

### Task 3: Run final verification

**Files:**
- Verify only

**Step 1: Run full test suite**

Run: `go test ./...`
Expected: PASS

**Step 2: Run the example app**

Run: `GOCACHE=$(pwd)/.gocache go run ./cmd/routercli`
Expected: current router listing remains unchanged.
