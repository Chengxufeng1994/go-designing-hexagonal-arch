# IP Protocol ValueObject Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Refactor `IP` to match the chapter 2 Java model by storing both `address` and inferred `protocol`.

**Architecture:** `IP` remains a value object constructed from a single address string, but it now derives and stores a `Protocol`. `Value()` continues returning the raw address, while `String()` becomes the pretty representation of both fields.

**Tech Stack:** Go 1.26, standard library testing

---

### Task 1: Update tests for inferred protocol behavior

**Files:**
- Modify: `topologyinventory/internal/domain/valueobject/ip_test.go`
- Modify: `topologyinventory/internal/domain/valueobject/network_test.go`
- Modify: `topologyinventory/internal/domain/inventorycore/entity/switch_test.go`

**Step 1: Write the failing tests**

Expect IPv4 protocol inference for short addresses, IPv6 for longer addresses, and the new pretty `String()` output.

**Step 2: Run tests to verify failure**

Run: `go test ./internal/domain/...`
Expected: FAIL because `IP` still stores only a raw string.

### Task 2: Implement the new IP shape

**Files:**
- Modify: `topologyinventory/internal/domain/valueobject/ip.go`
- Modify: `topologyinventory/internal/domain/valueobject/protocol.go`

**Step 1: Store inferred protocol**

Add `address` and `protocol` fields to `IP`, infer protocol in `NewIP`, and expose `GetProtocol()` plus `Value()`.

**Step 2: Update formatting**

Make `IP.String()` include both address and protocol in the agreed pretty format.

**Step 3: Run focused tests**

Run: `go test ./internal/domain/...`
Expected: PASS

### Task 3: Run final verification

**Files:**
- Verify only

**Step 1: Run full tests**

Run: `go test ./...`
Expected: PASS

**Step 2: Run the example app**

Run: `GOCACHE=$(pwd)/.gocache go run ./cmd/routercli`
Expected: current router listing remains unchanged.
