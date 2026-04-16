# Chapter 12 Chi Input Adapters Design

## Goal

Use `chi` as the Go framework router for Chapter 12 so the REST layer better matches the book's "framework-backed input adapters" intent, without trying to imitate RESTEasy Reactive itself.

## Design Summary

Chapter 12 in the Java book is about implementing input adapters with a framework-native HTTP layer.  
For the Go version, the closest faithful mapping is:

- keep Chapter 11 bootstrap/composition as-is
- replace `gorilla/mux` with `chi`
- make each REST input adapter own its route mounting
- strengthen HTTP-level tests around router/switch/network adapters

This keeps the architecture aligned:

- `bootstrap` composes the app
- `rest` adapters expose use cases over HTTP
- the router framework is part of the Chapter 12 concern

## Scope

### In Scope

- Replace `gorilla/mux` with `chi`
- Update REST adapters to use `chi.URLParam`
- Move route registration responsibility into each REST adapter
- Keep existing endpoint surface unless a Chapter 12 mismatch is already known
- Add adapter-level HTTP tests

### Out of Scope

- Introducing reactive runtime semantics
- Rewriting handlers around streaming or async APIs
- Introducing a DI container
- Major request DTO/response DTO redesign
- OpenAPI generation in the same pass unless needed later

## Target Architecture

### Bootstrap

[app.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/app.go)

Responsibilities:

- create sqlite store
- create output adapters
- create input ports
- create REST adapters
- create `chi.Router`
- mount each adapter onto the router

Bootstrap should no longer manually list every route line-by-line if that logic can live in the adapter.

### REST Adapters

Each adapter should expose a small route-mounting method, for example:

- `MountRoutes(r chi.Router)`

or

- `Routes() http.Handler`

Recommended choice:

- `MountRoutes(r chi.Router)`

because it keeps bootstrap in control of the top-level router while letting each adapter own its subroutes.

### Route Ownership

Recommended grouping:

- router adapter mounts under `/router`
- switch adapter mounts under `/switch`
- network adapter mounts under `/network`

Examples:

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

This keeps the current surface stable while making route registration more framework-native.

## Adapter Changes

### Router Adapter

[router_management_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter.go)

Changes:

- import `github.com/go-chi/chi/v5`
- replace `mux.Vars(r)["id"]` with `chi.URLParam(r, "id")`
- add `MountRoutes(r chi.Router)`
- keep handler methods as the current public adapter API unless renaming is explicitly desired later

### Switch Adapter

[switch_management_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/switch_management_rest_adapter.go)

Changes:

- import `chi`
- replace `mux.Vars(...)` usage with `chi.URLParam(...)`
- add `MountRoutes(r chi.Router)`

### Network Adapter

[network_management_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/network_management_rest_adapter.go)

Changes:

- add `MountRoutes(r chi.Router)`
- route registration moves here even though it currently has no path params

## Testing Strategy

### Bootstrap Tests

[app_test.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/app_test.go)

Keep existing tests:

- app builds
- routes are registered
- network route is wired

These continue to verify top-level composition.

### Adapter-Level HTTP Tests

Add focused HTTP tests for:

- router retrieve route returns non-404 and handles invalid IDs
- switch retrieve route returns non-404 and handles invalid IDs
- network remove route returns non-404 and handles invalid params

These tests should use:

- `httptest.NewRequest`
- `httptest.NewRecorder`
- a `chi` router with only the adapter under test mounted

This is the biggest missing Chapter 12 alignment today.

## Risks

### Risk 1: accidental router-swap-only refactor

If the change only swaps `mux` to `chi` but leaves route ownership in bootstrap, Chapter 12 alignment stays shallow.

Mitigation:

- move route mounting into adapters

### Risk 2: changing endpoint semantics while changing framework

Changing both framework and HTTP contract at once will expand scope too much.

Mitigation:

- keep current endpoints stable in the first pass

### Risk 3: overengineering request binding

This chapter can drift into DTO redesign and validation work.

Mitigation:

- keep request parsing local for now
- focus on router framework and HTTP tests

## Recommended Execution Order

1. Replace `gorilla/mux` dependency with `chi`
2. Add `MountRoutes` to each REST adapter
3. Simplify bootstrap to mount adapters instead of manually declaring all routes
4. Update path param extraction to `chi.URLParam`
5. Add adapter-level HTTP tests
6. Run full test suite

## Success Criteria

Chapter 12 is considered aligned enough when:

- `chi` is the active framework router
- each REST adapter owns its route registration
- bootstrap only composes and mounts adapters
- existing HTTP surface still works
- adapter-level HTTP tests exist
