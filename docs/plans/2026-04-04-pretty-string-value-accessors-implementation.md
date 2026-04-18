# Pretty String and Value Accessors Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Change domain `String()` methods to multi-line pretty formatting and add `Value()` accessors where raw scalar output is still needed.

**Architecture:** `String()` becomes the human-readable debug representation for both entities and value objects. Scalar-like value objects such as IDs, IPs, and typed strings gain `Value()` accessors so application code and tests can still retrieve raw values without depending on `String()`.

**Tech Stack:** Go 1.26, standard library testing

---

### Task 1: Update tests and raw-output call sites

**Files:**
- Modify: `topologyinventory/internal/domain/inventorycore/entity/router_test.go`
- Modify: `topologyinventory/internal/domain/inventorycore/entity/switch_test.go`
- Modify: `topologyinventory/internal/domain/valueobject/network_test.go`
- Modify: `topologyinventory/internal/domain/valueobject/router_id_test.go`
- Modify: `topologyinventory/internal/domain/valueobject/switch_id_test.go`
- Modify: `topologyinventory/internal/domain/valueobject/ip_test.go`
- Modify: `topologyinventory/internal/domain/valueobject/switch_type_test.go`
- Modify: `topologyinventory/internal/application/usecases/router_view_input_port_test.go`
- Modify: `topologyinventory/internal/framework/adapters/output/file/router_view_file_adapter_test.go`
- Modify: `topologyinventory/cmd/routercli/main.go`

**Step 1: Write the failing changes**

Expect pretty multi-line `String()` output and switch raw scalar assertions to `Value()`.

**Step 2: Run tests to verify failure**

Run: `go test ./...`
Expected: FAIL because the current implementations still use simple string output.

### Task 2: Implement pretty formatting and value accessors

**Files:**
- Modify: `topologyinventory/internal/domain/inventorycore/entity/router.go`
- Modify: `topologyinventory/internal/domain/inventorycore/entity/switch.go`
- Modify: `topologyinventory/internal/domain/valueobject/router_id.go`
- Modify: `topologyinventory/internal/domain/valueobject/switch_id.go`
- Modify: `topologyinventory/internal/domain/valueobject/ip.go`
- Modify: `topologyinventory/internal/domain/valueobject/switch_type.go`
- Modify: `topologyinventory/internal/domain/valueobject/network.go`

**Step 1: Add `Value()` where needed**

Keep raw scalar access explicit for IDs, IPs, and typed strings.

**Step 2: Replace `String()` output**

Use the agreed multi-line pretty format for all affected types.

**Step 3: Run focused tests**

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
Expected: app still prints simple router values by using `Value()`.
