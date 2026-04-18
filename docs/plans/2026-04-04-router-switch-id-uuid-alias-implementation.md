# Router and Switch ID UUID Alias Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Replace `RouterID` and `SwitchID` wrappers with direct `uuid.UUID` aliases.

**Architecture:** This change deliberately trades custom ID formatting for direct UUID semantics. Constructors will parse UUID strings into aliases of `uuid.UUID`, and all tests plus seed data will use fixed valid UUID strings.

**Tech Stack:** Go 1.26, `github.com/google/uuid`, standard library testing

---

### Task 1: Update tests and seed data to fixed UUID strings

**Files:**
- Modify: `topologyinventory/internal/application/usecases/router_view_input_port_test.go`
- Modify: `topologyinventory/internal/domain/inventorycore/entity/router_test.go`
- Modify: `topologyinventory/internal/domain/inventorycore/entity/switch_test.go`
- Modify: `topologyinventory/internal/domain/valueobject/switch_id_test.go`
- Modify: `topologyinventory/internal/framework/adapters/input/stdin/router_view_cli_adapter_test.go`
- Modify: `topologyinventory/internal/framework/adapters/output/file/router_view_file_adapter.go`
- Modify: `topologyinventory/internal/framework/adapters/output/file/router_view_file_adapter_test.go`
- Modify: `topologyinventory/cmd/routercli/main.go`

**Step 1: Replace ad-hoc IDs**

Use stable UUID literals instead of `router-01` / `switch-01`.

**Step 2: Run tests to verify failure**

Run: `go test ./...`
Expected: FAIL because the current ID types still use wrapper methods such as `Value()`.

### Task 2: Refactor the ID types

**Files:**
- Modify: `topologyinventory/internal/domain/valueobject/router_id.go`
- Modify: `topologyinventory/internal/domain/valueobject/switch_id.go`
- Modify: `topologyinventory/go.mod`

**Step 1: Alias to `uuid.UUID`**

Make `RouterID` and `SwitchID` aliases of `uuid.UUID` and parse in their constructors.

**Step 2: Update usages**

Replace remaining `.Value()` calls with `.String()` and remove wrapper-specific expectations.

**Step 3: Run focused verification**

Run: `go test ./...`
Expected: PASS

### Task 3: Run final verification

**Files:**
- Verify only

**Step 1: Run app**

Run: `GOCACHE=$(pwd)/.gocache go run ./cmd/routercli`
Expected: app prints UUID router IDs and current router types.
