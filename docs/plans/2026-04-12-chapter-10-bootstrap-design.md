# Chapter 10 Bootstrap Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Extract a dedicated Go bootstrap layer that plays the same architectural role as Chapter 10's Quarkus bootstrap module, while keeping explicit constructor-based DI instead of introducing a container.

**Architecture:** Keep the existing `domain` / `application` / `framework` split unchanged, but move runtime wiring out of `cmd/app/main.go` into an `internal/bootstrap` package with a small app builder. The builder should assemble stores, output adapters, input ports, REST handlers, websocket/kafka side adapters, and the HTTP router so runtime composition becomes testable and chapter-aligned.

**Tech Stack:** Go 1.26, `gorilla/mux`, `httptest`, existing sqlite/websocket/kafka adapters

---

### Task 1: Add a bootstrap package skeleton

**Files:**
- Create: `topologyinventory/internal/bootstrap/app.go`
- Create: `topologyinventory/internal/bootstrap/config.go`
- Test: `topologyinventory/internal/bootstrap/app_test.go`

**Step 1: Write the failing test**

```go
func TestNewAppBuildsHTTPHandler(t *testing.T) {
	cfg := bootstrap.Config{
		SQLitePath: t.TempDir() + "/sqlite.db",
	}

	app, err := bootstrap.NewApp(cfg)
	if err != nil {
		t.Fatalf("NewApp() error = %v", err)
	}

	if app.Handler == nil {
		t.Fatal("expected Handler to be initialized")
	}
}
```

**Step 2: Run test to verify it fails**

Run: `cd topologyinventory && go test ./internal/bootstrap -run TestNewAppBuildsHTTPHandler -v`
Expected: FAIL with `package .../internal/bootstrap` not found

**Step 3: Write minimal implementation**

Create `topologyinventory/internal/bootstrap/config.go`:

```go
package bootstrap

type Config struct {
	SQLitePath string
	HTTPAddr   string
}
```

Create `topologyinventory/internal/bootstrap/app.go`:

```go
package bootstrap

import "net/http"

type App struct {
	Handler http.Handler
}

func NewApp(Config) (App, error) {
	return App{Handler: http.NewServeMux()}, nil
}
```

**Step 4: Run test to verify it passes**

Run: `cd topologyinventory && go test ./internal/bootstrap -run TestNewAppBuildsHTTPHandler -v`
Expected: PASS

**Step 5: Commit**

```bash
git add topologyinventory/internal/bootstrap/app.go topologyinventory/internal/bootstrap/config.go topologyinventory/internal/bootstrap/app_test.go
git commit -m "feat: add bootstrap app skeleton"
```

### Task 2: Move runtime wiring from `cmd/app` into bootstrap

**Files:**
- Modify: `topologyinventory/internal/bootstrap/app.go`
- Modify: `topologyinventory/internal/bootstrap/config.go`
- Modify: `topologyinventory/cmd/app/main.go`
- Test: `topologyinventory/internal/bootstrap/app_test.go`

**Step 1: Write the failing test**

Add to `topologyinventory/internal/bootstrap/app_test.go`:

```go
func TestNewAppRegistersManagementRoutes(t *testing.T) {
	cfg := bootstrap.Config{
		SQLitePath: t.TempDir() + "/sqlite.db",
	}

	app, err := bootstrap.NewApp(cfg)
	if err != nil {
		t.Fatalf("NewApp() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/router/retrieve/11111111-1111-1111-1111-111111111111", nil)
	rec := httptest.NewRecorder()

	app.Handler.ServeHTTP(rec, req)

	if rec.Code == http.StatusNotFound {
		t.Fatal("expected route to be registered")
	}
}
```

**Step 2: Run test to verify it fails**

Run: `cd topologyinventory && go test ./internal/bootstrap -run TestNewAppRegistersManagementRoutes -v`
Expected: FAIL with `404` because no routes are registered yet

**Step 3: Write minimal implementation**

In `topologyinventory/internal/bootstrap/app.go`:

- Build the sqlite store from `Config.SQLitePath`
- Construct:
  - `outputsqlite.NewRouterManagementSQLiteAdapter`
  - `outputsqlite.NewSwitchManagementSQLiteAdapter`
  - `inputport.NewRouterManagementInputPort`
  - `inputport.NewSwitchManagementInputPort`
  - `inputport.NewNetworkManagementInputPort`
  - websocket/kafka adapters
  - REST adapters
- Register current routes on `mux.NewRouter()`
- Return `App{Handler: router}`

In `topologyinventory/internal/bootstrap/config.go`:

- Add helper to default empty `HTTPAddr` to `:8080`

In `topologyinventory/cmd/app/main.go`:

- Replace manual wiring with:

```go
app, err := bootstrap.NewApp(bootstrap.Config{})
if err != nil {
	log.Fatal(err)
}

log.Fatal(http.ListenAndServe(app.Config.HTTPAddr, app.Handler))
```

**Step 4: Run tests to verify they pass**

Run: `cd topologyinventory && go test ./internal/bootstrap ./cmd/app -v`
Expected: PASS

**Step 5: Commit**

```bash
git add topologyinventory/internal/bootstrap/app.go topologyinventory/internal/bootstrap/config.go topologyinventory/internal/bootstrap/app_test.go topologyinventory/cmd/app/main.go
git commit -m "refactor: move app wiring into bootstrap package"
```

### Task 3: Verify route-level integration through bootstrap

**Files:**
- Modify: `topologyinventory/internal/bootstrap/app_test.go`

**Step 1: Write the failing test**

Add to `topologyinventory/internal/bootstrap/app_test.go`:

```go
func TestNewAppNetworkRouteUsesBootstrapWiring(t *testing.T) {
	cfg := bootstrap.Config{
		SQLitePath: t.TempDir() + "/sqlite.db",
	}

	app, err := bootstrap.NewApp(cfg)
	if err != nil {
		t.Fatalf("NewApp() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/network/remove?switchId=11111111-1111-1111-1111-111111111111&name=test", nil)
	rec := httptest.NewRecorder()

	app.Handler.ServeHTTP(rec, req)

	if rec.Code == http.StatusNotFound {
		t.Fatal("expected network route to be wired")
	}
}
```

**Step 2: Run test to verify it fails**

Run: `cd topologyinventory && go test ./internal/bootstrap -run TestNewAppNetworkRouteUsesBootstrapWiring -v`
Expected: FAIL if any route or adapter wiring is missing

**Step 3: Write minimal implementation**

In `topologyinventory/internal/bootstrap/app.go`:

- Ensure all current management routes are registered:
  - `/router/create`
  - `/router/retrieve/{id}`
  - `/router/remove/{id}`
  - `/router/add`
  - `/router/remove`
  - `/switch/retrieve/{id}`
  - `/switch/create`
  - `/switch/remove`
  - `/network/add`
  - `/network/remove`
  - `/events`

**Step 4: Run tests to verify they pass**

Run: `cd topologyinventory && go test ./internal/bootstrap -v`
Expected: PASS

**Step 5: Commit**

```bash
git add topologyinventory/internal/bootstrap/app.go topologyinventory/internal/bootstrap/app_test.go
git commit -m "test: cover bootstrap route wiring"
```

### Task 4: Document the Chapter 10 Go mapping

**Files:**
- Modify: `docs/chapter-10.md`
- Test: none

**Step 1: Write the failing check**

Manual check:
- `docs/chapter-10.md` should still describe `cmd/app/main.go` as the sole composition root before bootstrap extraction

**Step 2: Verify the doc is stale**

Run: `sed -n '1,220p' docs/chapter-10.md`
Expected: still describes bootstrap as a future idea rather than implemented structure

**Step 3: Write minimal implementation**

Update `docs/chapter-10.md` to reflect:

- `internal/bootstrap` now exists
- `cmd/app/main.go` is thin
- Go Chapter 10 maps Quarkus DI to explicit constructor wiring in bootstrap
- Integration tests live in `internal/bootstrap/app_test.go`

**Step 4: Verify the doc update**

Run: `sed -n '1,260p' docs/chapter-10.md`
Expected: shows bootstrap package as current state, not a future idea

**Step 5: Commit**

```bash
git add docs/chapter-10.md
git commit -m "docs: update chapter 10 bootstrap mapping"
```

### Task 5: Full verification and cleanup

**Files:**
- Modify: none unless fixes are needed

**Step 1: Run focused tests**

Run: `cd topologyinventory && go test ./internal/bootstrap ./internal/framework/adapters/input/rest ./internal/framework/adapters/output/sqlite`
Expected: PASS

**Step 2: Run full test suite**

Run: `cd topologyinventory && go test ./...`
Expected: PASS

**Step 3: Review git diff**

Run: `git -C /Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch diff --stat`
Expected: changes limited to bootstrap extraction, entrypoint simplification, and doc update

**Step 4: Final commit if needed**

```bash
git add docs/chapter-10.md topologyinventory/internal/bootstrap topologyinventory/cmd/app/main.go
git commit -m "refactor: align chapter 10 bootstrap wiring"
```

