# Chapter 02 Switch Entity Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add the chapter 02 `Switch` entity and its supporting value objects to the Go domain model while preserving the current chapter 01 behavior.

**Architecture:** The new `Switch` entity will live under `internal/domain/entity`, and its supporting value objects will live under `internal/domain/valueobject`. The implementation will preserve the Java example's immutable-style `AddNetwork(network, router)` flow without yet wiring switch behavior into application ports or adapters.

**Tech Stack:** Go 1.26, standard library testing

---

### Task 1: Add failing tests for the new value objects and entity

**Files:**
- Create: `topologyinventory/internal/domain/inventorycore/entity/switch_test.go`
- Create: `topologyinventory/internal/domain/valueobject/ip_test.go`
- Create: `topologyinventory/internal/domain/valueobject/network_test.go`
- Create: `topologyinventory/internal/domain/valueobject/switch_id_test.go`
- Create: `topologyinventory/internal/domain/valueobject/switch_type_test.go`

**Step 1: Write the failing tests**

Define the constructors and behaviors for `Switch`, `SwitchID`, `SwitchType`, `IP`, and `Network`, including the immutable `AddNetwork` behavior.

**Step 2: Run test to verify it fails**

Run: `go test ./internal/domain/...`
Expected: FAIL because the new types do not exist yet.

### Task 2: Implement the new value objects

**Files:**
- Create: `topologyinventory/internal/domain/valueobject/switch_id.go`
- Create: `topologyinventory/internal/domain/valueobject/switch_type.go`
- Create: `topologyinventory/internal/domain/valueobject/ip.go`
- Create: `topologyinventory/internal/domain/valueobject/network.go`

**Step 1: Add constructors and accessors**

Implement each value object with minimal validation and string rendering support.

**Step 2: Run tests**

Run: `go test ./internal/domain/valueobject/...`
Expected: PASS for value object tests.

### Task 3: Implement the Switch entity

**Files:**
- Create: `topologyinventory/internal/domain/inventorycore/entity/switch.go`
- Modify: `topologyinventory/internal/domain/inventorycore/entity/router.go`

**Step 1: Add the entity**

Implement `Switch` with constructor, `AddNetwork`, `GetNetworks`, and `String`.

**Step 2: Add the router helper needed by the Java-aligned method**

Expose a router network retrieval method if needed so `Switch.AddNetwork(network, router)` can remain faithful to the Java version.

**Step 3: Run tests**

Run: `go test ./internal/domain/...`
Expected: PASS

### Task 4: Update docs

**Files:**
- Modify: `docs/chapter-01.md`

**Step 1: Note the chapter 2 domain expansion**

Add a short note that phase 1 of chapter 2 now introduces the `Switch` entity and related value objects.

**Step 2: Run final verification**

Run: `go test ./...`
Expected: PASS
