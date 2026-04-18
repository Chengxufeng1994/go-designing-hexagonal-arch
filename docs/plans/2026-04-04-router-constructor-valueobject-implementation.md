# Router Constructor ValueObject Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Change `entity.NewRouter` to accept `RouterType` and `RouterID` value objects directly instead of raw strings.

**Architecture:** This is a narrow refactor inside the chapter 2 domain model. Validation remains in `valueobject.NewRouterID` and `valueobject.NewRouterType`, while `entity.NewRouter` becomes a pure assembler for the `Router` entity.

**Tech Stack:** Go 1.26, standard library testing

---

### Task 1: Update tests to call the constructor with value objects

**Files:**
- Modify: `topologyinventory/internal/domain/router_test.go`
- Modify: `topologyinventory/internal/domain/inventorycore/entity/router_test.go`
- Modify: `topologyinventory/internal/domain/inventorycore/entity/switch_test.go`

**Step 1: Write the failing test changes**

Replace raw-string constructor calls with `valueobject.NewRouterID(...)` and `valueobject.NewRouterType(...)`, then call `entity.NewRouter(routerType, routerID)`.

**Step 2: Run test to verify it fails**

Run: `go test ./internal/domain/...`
Expected: FAIL because `NewRouter` still accepts raw strings.

### Task 2: Update the entity constructor

**Files:**
- Modify: `topologyinventory/internal/domain/inventorycore/entity/router.go`

**Step 1: Change the constructor signature**

Update `NewRouter` to accept `valueobject.RouterType` and `valueobject.RouterID` directly and return a `Router` without re-validating raw strings.

**Step 2: Run focused tests**

Run: `go test ./internal/domain/...`
Expected: PASS

### Task 3: Run full verification

**Files:**
- Verify only

**Step 1: Run full test suite**

Run: `go test ./...`
Expected: PASS

**Step 2: Run the example app**

Run: `GOCACHE=$(pwd)/.gocache go run ./cmd/routercli`
Expected: prints the current `EDGE` routers without behavior changes.
