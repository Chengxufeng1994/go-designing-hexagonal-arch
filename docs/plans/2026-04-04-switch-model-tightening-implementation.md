# Switch Model Tightening Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Tighten the chapter 2 `Switch` entity and `SwitchType` value object without changing application behavior.

**Architecture:** Keep the current chapter 2 structure intact and only improve domain-model boundaries. `Switch` will defensively copy network slices and expose consistent getters, while `SwitchType` will gain a clearer value-object API aligned with `RouterType`.

**Tech Stack:** Go 1.26, standard library testing

---

### Task 1: Update tests for the desired entity and value object behavior

**Files:**
- Modify: `topologyinventory/internal/domain/inventorycore/entity/switch_test.go`
- Modify: `topologyinventory/internal/domain/valueobject/switch_type_test.go`

**Step 1: Write the failing tests**

Add expectations for `Switch` getters, defensive-copy behavior in constructor and accessor paths, and the minimal `SwitchType.String()` / validation behavior.

**Step 2: Run test to verify it fails**

Run: `go test ./internal/domain/...`
Expected: FAIL because the entity and value object do not yet satisfy the tightened behavior.

### Task 2: Implement the minimal model changes

**Files:**
- Modify: `topologyinventory/internal/domain/inventorycore/entity/switch.go`
- Modify: `topologyinventory/internal/domain/valueobject/switch_type.go`

**Step 1: Tighten the entity boundary**

Copy network slices in `NewSwitch` and `GetNetworks`, and add the missing getters for switch identity, type, and address.

**Step 2: Tighten the value object API**

Add `String()` and minimal allowed-values validation for `SwitchType`.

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
