# Chapter 02 Phase 1 Domain Structure Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Restructure the existing chapter 01 domain code into chapter 02-style domain folders for entity, value object, policy, service, and specification without changing behavior.

**Architecture:** The current domain logic will be redistributed into five chapter-02-aligned folders under `internal/domain`. Existing chapter 01 behavior will remain intact while application and adapter imports are updated to depend on the new package layout.

**Tech Stack:** Go 1.26, standard library testing

---

### Task 1: Update tests to reference the chapter 02 domain folders

**Files:**
- Modify: `topologyinventory/internal/domain/router_test.go`
- Modify: `topologyinventory/internal/application/usecases/router_view_input_port_test.go`
- Modify: `topologyinventory/internal/framework/adapters/input/stdin/router_view_cli_adapter_test.go`
- Modify: `topologyinventory/internal/framework/adapters/output/file/router_view_file_adapter_test.go`

**Step 1: Point tests at the new domain subpackages**

Replace direct imports from `internal/domain` with the planned `entity`, `valueobject`, `service`, and `specification` packages where appropriate.

**Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL because the new folder layout does not exist yet.

### Task 2: Create chapter 02 domain folders and move code

**Files:**
- Create: `topologyinventory/internal/domain/inventorycore/entity/router.go`
- Create: `topologyinventory/internal/domain/valueobject/router_id.go`
- Create: `topologyinventory/internal/domain/valueobject/router_type.go`
- Create: `topologyinventory/internal/domain/inventorycore/specification/router.go`
- Create: `topologyinventory/internal/domain/inventorycore/service/router.go`
- Create: `topologyinventory/internal/domain/policy/router.go`
- Delete: `topologyinventory/internal/domain/router.go`
- Delete: `topologyinventory/internal/domain/router_id.go`
- Delete: `topologyinventory/internal/domain/router_type.go`

**Step 1: Move entity and value objects**

Create the new packages and move `Router`, `RouterID`, and `RouterType` into their chapter 02 folders.

**Step 2: Move specification and service logic**

Place `RouterPredicate` and `FilterRouterByType` in specification, and `RetrieveRouter` in service.

**Step 3: Add a minimal policy package**

Create a minimal router policy abstraction so the policy folder exists with a concrete purpose in phase 1.

**Step 4: Run tests**

Run: `go test ./...`
Expected: FAIL only where application and adapters still reference old package paths.

### Task 3: Update application, adapters, and docs

**Files:**
- Modify: `topologyinventory/internal/application/usecases/router_view_use_case.go`
- Modify: `topologyinventory/internal/application/ports/input/router_view_input_port.go`
- Modify: `topologyinventory/internal/framework/adapters/input/stdin/router_view_cli_adapter.go`
- Modify: `topologyinventory/internal/framework/adapters/output/file/router_view_file_adapter.go`
- Modify: `topologyinventory/cmd/routercli/main.go`
- Modify: `docs/chapter-01.md`

**Step 1: Update imports and type references**

Make application and adapters depend on the new domain subpackages.

**Step 2: Update the chapter doc**

Describe the chapter 02 phase 1 folder structure and how the old domain logic was redistributed.

**Step 3: Run final verification**

Run: `go test ./...`
Expected: PASS

Run: `GOCACHE=$(pwd)/.gocache go run ./cmd/routercli`
Expected: successful output showing filtered routers
