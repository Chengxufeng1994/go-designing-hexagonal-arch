# Chapter 08 Framework Hexagon Design

Date: 2026-04-06
Repo: `go-designning-hexagonal-arch`
Scope: `topologyinventory`
Status: planned

## Goal

Implement Chapter 08, `Building the Framework Hexagon`, in a way that is faithful to the book's framework structure while keeping the migration controlled and testable.

This chapter is not about changing domain rules or redefining application contracts.
Those were established in Chapter 06 and Chapter 07.

This chapter is about:

- aligning framework adapters to the Chapter 07 management language
- implementing production persistence adapters for management contracts
- implementing REST input adapters for router/switch/network management
- removing legacy framework surfaces in a second phase

## Fixed decisions

These decisions are already locked:

1. Follow the book's framework hexagon structure faithfully.
2. Remove legacy `router_network_*` naming from the long-term architecture.
3. Keep adapter management simple, do not add pointless wrapper layers.
4. `SwitchManagement` must be complete in this chapter:
   - output adapter
   - input adapter
5. Keep only REST as the primary input adapter.
6. Remove CLI as part of Chapter 08 cleanup.
7. Keep only SQLite as the persistence backend.
8. Remove file persistence as part of Chapter 08 cleanup.
9. `NetworkManagement` REST surface becomes switch-centered.
10. `persistRouter` remains an application/output concern, not an HTTP endpoint.
11. Each management area gets its own REST adapter / handler struct.
12. `notify_event` / websocket / kafka are not Chapter 08 core scope.

## Scope shape

Chapter 08 will be implemented in two phases.

### Phase 1

Add the new framework hexagon paths without removing the old network surface yet.

This phase exists to make the new design testable before deleting compatibility paths.

Deliverables:

- `RouterManagementSQLiteAdapter`
- `SwitchManagementSQLiteAdapter`
- REST adapters for:
  - router management
  - switch management
  - network management
- new REST tests for those handlers
- entrypoint wiring for the new REST adapters
- compatibility period where old network REST surface may still exist

### Phase 2

Remove the old framework artifacts and finalize the Chapter 08 shape.

Deliverables:

- remove CLI entrypoints and CLI adapters
- remove file persistence adapters
- remove old `router_network_*` framework naming and compatibility routes
- keep only management-language REST and SQLite adapters

## Architecture decisions

### 1. SQLite output adapters

We will not keep one oversized persistence adapter pretending to serve every management area.

Instead:

- create `RouterManagementSQLiteAdapter`
- create `SwitchManagementSQLiteAdapter`

These adapters may share mapper or persistence helpers, but their public responsibilities must follow management boundaries.

Rationale:

- aligns with Chapter 08 language
- keeps explicit boundaries
- avoids a legacy "god adapter"

### 2. No standalone NetworkManagement SQLite adapter

`NetworkManagement` will get its own REST adapter, but not its own standalone SQLite output adapter.

Reason:

- networks live inside switch/router aggregates
- persistence should follow aggregate ownership
- creating a fake standalone network store would add accidental complexity

So the design is:

- `NetworkManagement` owns REST input behavior
- persistence continues through switch/router aggregate writes

### 3. REST is the only primary input surface

Chapter 08 will standardize on REST handlers.

We will not carry forward:

- CLI adapters
- CLI entrypoints

Reason:

- CLI is an earlier teaching artifact
- keeping CLI and REST doubles the framework migration surface
- REST is enough to represent the framework hexagon cleanly

### 4. Management-oriented REST handlers

REST adapters will be split by management area:

- `RouterManagementRESTAdapter`
- `SwitchManagementRESTAdapter`
- `NetworkManagementRESTAdapter`

Each adapter owns routes and request parsing for its management area.

We will not create a single combined REST adapter.

Reason:

- makes framework boundaries explicit
- matches Chapter 07/08 language
- reduces cross-handler coupling

### 5. Compatibility strategy

We will not do a big-bang external route migration in Phase 1.

Instead:

- Phase 1 adds the new management REST surface
- old network REST routes may remain temporarily for compatibility
- Phase 2 removes the old surface

This keeps the migration reversible while the new handlers are tested.

## Expected framework shape after Chapter 08

Target shape:

```text
internal/framework/adapters/
├── input/
│   └── rest/
│       ├── router_management_rest_adapter.go
│       ├── switch_management_rest_adapter.go
│       └── network_management_rest_adapter.go
└── output/
    └── sqlite/
        ├── router_management_sqlite_adapter.go
        └── switch_management_sqlite_adapter.go
```

Transitional Phase 1 shape:

```text
Phase 1
=======
new management REST adapters       -> added
new management sqlite adapters     -> added
old router_network REST surface    -> temporarily retained
CLI adapters                       -> still present until Phase 2
file adapters                      -> still present until Phase 2
```

Final Phase 2 shape:

```text
Phase 2
=======
management REST adapters           -> kept
management sqlite adapters         -> kept
router_network_* framework names   -> removed
CLI                                -> removed
file persistence                   -> removed
```

## Route strategy

Exact route names can be finalized in implementation, but they must follow management language.

The key requirement is:

- router management routes are router-centered
- switch management routes are switch-centered
- network management routes are switch-centered

Specifically, network creation/addition must stop using `routerId` as the primary driver parameter.

## Tests required

Chapter 08 must include framework-level tests, not just compile checks.

### Output adapter tests

- `RouterManagementSQLiteAdapter`
  - retrieve router
  - persist router
  - not found path
- `SwitchManagementSQLiteAdapter`
  - retrieve switch through aggregate-backed persistence path
  - persist switch changes
  - not found path

### REST adapter tests

- router management REST
  - create router
  - retrieve router
  - add router to core router
  - remove router from core router
- switch management REST
  - create switch
  - add switch to edge router
  - remove switch from edge router
- network management REST
  - create/add network through switch-centered request
  - remove network from switch
  - invalid parameter paths

### Migration regression tests

Phase 1:

- old network REST surface still compiles and behaves as compatibility path
- new management REST surface works independently

Phase 2:

- old network REST surface removed
- CLI removed
- file persistence removed
- remaining REST/sqlite path still passes full test suite

## Failure modes to design for

### Router management

- router not found
- wrong router type for core-router operations
- duplicate router attachment

### Switch management

- edge router not found
- switch not found
- country mismatch
- IP conflict
- removing non-empty switch

### Network management

- switch not found
- invalid CIDR
- duplicate network address
- network limit reached
- route still accidentally bound to `routerId` instead of `switchId`

Every failure mode above needs:

- an explicit error path
- a test
- clear REST response behavior

## What already exists and should be reused

- `router_network_sqlite_adapter.go`
  - reuse persistence knowledge, SQL schema understanding, mappers
  - do not keep its public responsibility as-is
- `router_network_rest_adapter.go`
  - reuse request/response testing patterns
  - do not keep its management language
- `base_router_network_adapter.go`
  - reuse orchestration ideas if useful
  - likely replaced or split during Chapter 08
- existing SQLite mappers and record structs
  - should be reused wherever they still match the persistence model

## Not in scope

- changing Chapter 07 application contracts
  - rationale: Chapter 08 should consume them, not redesign them
- redesigning domain entities or specifications
  - rationale: Chapter 06 is already the domain baseline
- making `notify_event` part of the main framework migration
  - rationale: messaging is a Chapter 05 side path
- introducing GraphQL, gRPC, or additional transport layers
  - rationale: REST is sufficient for this chapter
- preserving CLI or file adapter compatibility long-term
  - rationale: user already decided to remove them

## Implementation order

1. Add `RouterManagementSQLiteAdapter`
2. Add `SwitchManagementSQLiteAdapter`
3. Add router management REST adapter + tests
4. Add switch management REST adapter + tests
5. Add network management REST adapter + tests
6. Wire entrypoints to new management REST handlers
7. Verify compatibility paths still work in Phase 1
8. Remove old `router_network_*` framework surface in Phase 2
9. Remove CLI
10. Remove file persistence
11. Run full verification

## Review checkpoints

Before coding begins, Chapter 08 plan should be considered ready if:

- two-phase migration is accepted
- management SQLite adapter split is accepted
- no standalone network SQLite adapter is planned
- REST-only input strategy is accepted
- compatibility path is explicitly temporary

