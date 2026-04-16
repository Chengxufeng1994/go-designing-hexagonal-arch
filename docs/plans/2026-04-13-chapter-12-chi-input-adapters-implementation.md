# Chapter 12 Chi Input Adapters Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Replace `gorilla/mux` with `chi` and make each REST adapter own its route mounting so the Go REST layer better matches Chapter 12's framework-backed input adapter focus.

**Architecture:** Keep the current bootstrap/application/domain split and preserve the existing endpoint surface, but move route registration into the REST adapters via `MountRoutes`. Use `chi` as the framework router and add adapter-level HTTP tests so Chapter 12 is aligned through routing ownership and HTTP behavior, not through reactive runtime imitation.

**Tech Stack:** Go 1.26, `github.com/go-chi/chi/v5`, `net/http`, `httptest`

---

### Task 1: Replace `gorilla/mux` with `chi`

**Files:**
- Modify: `topologyinventory/go.mod`
- Modify: `topologyinventory/go.sum`
- Modify: `topologyinventory/internal/bootstrap/app.go`
- Test: none

**Step 1: Write the failing check**

Manual check:

```bash
cd topologyinventory && rg "gorilla/mux|mux.NewRouter|mux.Vars" .
```

Expected: matches still exist

**Step 2: Verify current dependency is still mux**

Run:

```bash
cd topologyinventory && rg "gorilla/mux|mux.NewRouter" .
```

Expected: shows `go.mod`, `internal/bootstrap/app.go`, and REST adapters

**Step 3: Write minimal implementation**

- Replace `github.com/gorilla/mux` with `github.com/go-chi/chi/v5` in `go.mod`
- In `topologyinventory/internal/bootstrap/app.go`, switch `mux.NewRouter()` to `chi.NewRouter()`
- Do not move all route mounting yet in this task

**Step 4: Run module/test verification**

Run:

```bash
cd topologyinventory && go mod tidy && go test ./...
```

Expected: compile may still fail if REST adapters still reference `mux.Vars`

**Step 5: Commit**

```bash
git add topologyinventory/go.mod topologyinventory/go.sum topologyinventory/internal/bootstrap/app.go
git commit -m "refactor: replace mux with chi"
```

### Task 2: Add route mounting to router REST adapter

**Files:**
- Modify: `topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter.go`
- Test: `topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter_test.go`

**Step 1: Write the failing test**

Create `topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter_test.go`:

```go
func TestRouterManagementAdapterMountRoutesRegistersRetrieve(t *testing.T) {
	r := chi.NewRouter()
	adapter := rest.NewRouterManagementGenericAdapter(fakeRouterUseCase{})

	adapter.MountRoutes(r)

	req := httptest.NewRequest(http.MethodGet, "/router/retrieve/invalid", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code == http.StatusNotFound {
		t.Fatal("expected route to be registered")
	}
}
```

**Step 2: Run test to verify it fails**

Run:

```bash
cd topologyinventory && go test ./internal/framework/adapters/input/rest -run TestRouterManagementAdapterMountRoutesRegistersRetrieve -v
```

Expected: FAIL because `MountRoutes` does not exist yet

**Step 3: Write minimal implementation**

In `topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter.go`:

- import `github.com/go-chi/chi/v5`
- add:

```go
func (a RouterManagementGenericAdapter) MountRoutes(r chi.Router) {
	r.Post("/create", a.CreateRouter)
	r.Get("/retrieve/{id}", a.RetrieveRouter)
	r.Get("/remove/{id}", a.RemoveRouter)
	r.Post("/add", a.AddRouterToCoreRouter)
	r.Post("/remove", a.RemoveRouterFromCoreRouter)
}
```

- replace `mux.Vars(r)["id"]` with `chi.URLParam(r, "id")`

**Step 4: Run test to verify it passes**

Run:

```bash
cd topologyinventory && go test ./internal/framework/adapters/input/rest -run TestRouterManagementAdapterMountRoutesRegistersRetrieve -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter.go topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter_test.go
git commit -m "refactor: mount router routes in adapter"
```

### Task 3: Add route mounting to switch and network REST adapters

**Files:**
- Modify: `topologyinventory/internal/framework/adapters/input/rest/switch_management_rest_adapter.go`
- Modify: `topologyinventory/internal/framework/adapters/input/rest/network_management_rest_adapter.go`
- Test: `topologyinventory/internal/framework/adapters/input/rest/switch_management_rest_adapter_test.go`
- Test: `topologyinventory/internal/framework/adapters/input/rest/network_management_rest_adapter_test.go`

**Step 1: Write the failing tests**

Create `topologyinventory/internal/framework/adapters/input/rest/switch_management_rest_adapter_test.go`:

```go
func TestSwitchManagementAdapterMountRoutesRegistersRetrieve(t *testing.T) {
	r := chi.NewRouter()
	adapter := rest.NewSwitchManagementGenericAdapter(fakeSwitchUseCase{}, fakeRouterUseCase{})

	adapter.MountRoutes(r)

	req := httptest.NewRequest(http.MethodGet, "/switch/retrieve/invalid", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code == http.StatusNotFound {
		t.Fatal("expected route to be registered")
	}
}
```

Create `topologyinventory/internal/framework/adapters/input/rest/network_management_rest_adapter_test.go`:

```go
func TestNetworkManagementAdapterMountRoutesRegistersRemove(t *testing.T) {
	r := chi.NewRouter()
	adapter := rest.NewNetworkManagementGenericAdapter(fakeNetworkUseCase{}, fakeSwitchUseCase{})

	adapter.MountRoutes(r)

	req := httptest.NewRequest(http.MethodPost, "/network/remove", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code == http.StatusNotFound {
		t.Fatal("expected route to be registered")
	}
}
```

**Step 2: Run tests to verify they fail**

Run:

```bash
cd topologyinventory && go test ./internal/framework/adapters/input/rest -run "TestSwitchManagementAdapterMountRoutesRegistersRetrieve|TestNetworkManagementAdapterMountRoutesRegistersRemove" -v
```

Expected: FAIL because `MountRoutes` does not exist yet

**Step 3: Write minimal implementation**

In `topologyinventory/internal/framework/adapters/input/rest/switch_management_rest_adapter.go`:

- import `chi`
- add:

```go
func (a SwitchManagementGenericAdapter) MountRoutes(r chi.Router) {
	r.Get("/retrieve/{id}", a.RetrieveSwitch)
	r.Post("/create", a.CreateAndAddSwitchToEdgeRouter)
	r.Post("/remove", a.RemoveSwitchFromEdgeRouter)
}
```

- replace `mux.Vars(r)["id"]` with `chi.URLParam(r, "id")`

In `topologyinventory/internal/framework/adapters/input/rest/network_management_rest_adapter.go`:

- import `chi`
- add:

```go
func (a NetworkManagementGenericAdapter) MountRoutes(r chi.Router) {
	r.Post("/add", a.AddNetworkToSwitch)
	r.Post("/remove", a.RemoveNetworkFromSwitch)
}
```

**Step 4: Run tests to verify they pass**

Run:

```bash
cd topologyinventory && go test ./internal/framework/adapters/input/rest -run "TestSwitchManagementAdapterMountRoutesRegistersRetrieve|TestNetworkManagementAdapterMountRoutesRegistersRemove" -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add topologyinventory/internal/framework/adapters/input/rest/switch_management_rest_adapter.go topologyinventory/internal/framework/adapters/input/rest/network_management_rest_adapter.go topologyinventory/internal/framework/adapters/input/rest/switch_management_rest_adapter_test.go topologyinventory/internal/framework/adapters/input/rest/network_management_rest_adapter_test.go
git commit -m "refactor: mount switch and network routes in adapters"
```

### Task 4: Simplify bootstrap to mount adapters instead of registering every route

**Files:**
- Modify: `topologyinventory/internal/bootstrap/app.go`
- Test: `topologyinventory/internal/bootstrap/app_test.go`

**Step 1: Write the failing check**

Manual check:

```bash
cd topologyinventory && sed -n '1,220p' internal/bootstrap/app.go
```

Expected: still contains one `HandleFunc` line per route

**Step 2: Verify the current bootstrap is verbose**

Run:

```bash
cd topologyinventory && rg "HandleFunc" internal/bootstrap/app.go
```

Expected: multiple route lines

**Step 3: Write minimal implementation**

In `topologyinventory/internal/bootstrap/app.go`:

- create `chi.NewRouter()`
- group mount points:

```go
router.Route("/router", func(r chi.Router) {
	routerManagementAdapter.MountRoutes(r)
})
router.Route("/switch", func(r chi.Router) {
	switchManagementAdapter.MountRoutes(r)
})
router.Route("/network", func(r chi.Router) {
	networkManagementAdapter.MountRoutes(r)
})
router.HandleFunc("/events", websocketInputAdapter.HandleConnections)
```

- remove direct per-route registration

**Step 4: Run tests to verify they pass**

Run:

```bash
cd topologyinventory && go test ./internal/bootstrap ./internal/framework/adapters/input/rest -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add topologyinventory/internal/bootstrap/app.go topologyinventory/internal/bootstrap/app_test.go
git commit -m "refactor: let rest adapters own route mounting"
```

### Task 5: Add adapter-level HTTP behavior checks

**Files:**
- Modify: `topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter_test.go`
- Modify: `topologyinventory/internal/framework/adapters/input/rest/switch_management_rest_adapter_test.go`
- Modify: `topologyinventory/internal/framework/adapters/input/rest/network_management_rest_adapter_test.go`

**Step 1: Write the failing tests**

Add one invalid-input behavior test per adapter:

Router:

```go
func TestRouterManagementAdapterRetrieveRejectsInvalidID(t *testing.T) {
	r := chi.NewRouter()
	adapter := rest.NewRouterManagementGenericAdapter(fakeRouterUseCase{})
	r.Route("/router", func(cr chi.Router) { adapter.MountRoutes(cr) })

	req := httptest.NewRequest(http.MethodGet, "/router/retrieve/not-a-uuid", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
```

Switch:

```go
func TestSwitchManagementAdapterRetrieveRejectsInvalidID(t *testing.T) { ... }
```

Network:

```go
func TestNetworkManagementAdapterAddRejectsInvalidCIDR(t *testing.T) { ... }
```

**Step 2: Run tests to verify they fail if behavior is missing**

Run:

```bash
cd topologyinventory && go test ./internal/framework/adapters/input/rest -v
```

Expected: either FAIL or expose weak HTTP behavior coverage

**Step 3: Write minimal implementation**

Adjust handlers only if tests expose mismatches.  
Do not redesign request binding in this task.

**Step 4: Run tests to verify they pass**

Run:

```bash
cd topologyinventory && go test ./internal/framework/adapters/input/rest -v
```

Expected: PASS

**Step 5: Commit**

```bash
git add topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter_test.go topologyinventory/internal/framework/adapters/input/rest/switch_management_rest_adapter_test.go topologyinventory/internal/framework/adapters/input/rest/network_management_rest_adapter_test.go
git commit -m "test: cover chi rest adapter behavior"
```

### Task 6: Full verification and doc sync

**Files:**
- Modify: `docs/chapter-12.md`
- Modify: `docs/chapter-12-consistency-check.md`

**Step 1: Run focused tests**

Run:

```bash
cd topologyinventory && go test ./internal/bootstrap ./internal/framework/adapters/input/rest
```

Expected: PASS

**Step 2: Run full suite**

Run:

```bash
cd topologyinventory && go test ./...
```

Expected: PASS

**Step 3: Update docs if needed**

Update:

- `docs/chapter-12.md`
- `docs/chapter-12-consistency-check.md`

so they reflect:

- `chi` is now the router
- route mounting lives in adapters
- adapter-level HTTP tests exist

**Step 4: Final commit if needed**

```bash
git add docs/chapter-12.md docs/chapter-12-consistency-check.md topologyinventory
git commit -m "refactor: align chapter 12 chi input adapters"
```
