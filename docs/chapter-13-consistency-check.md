# Chapter 13 Consistency Check

## 結論

目前 Go 版 **已對齊 Chapter 13 output adapter 的大部分主幹責任**，而且已把 framework 內的資料存取責任拆成 `dao` 層；但 **仍和 Java 版的 repository 命名與部分 method semantics 有差異**。

也就是：

- output adapter intent：大致對齊
- Hibernate Reactive / Panache / repository 結構：部分對齊，仍有明顯差異

## 對照基準

這次對照的 Java Chapter 13 主要是：

- [RouterManagementMySQLAdapter.java](/tmp/packt-hex-13/Chapter13/framework/src/main/java/dev/davivieira/topologyinventory/framework/adapters/output/mysql/RouterManagementMySQLAdapter.java)
- [SwitchManagementMySQLAdapter.java](/tmp/packt-hex-13/Chapter13/framework/src/main/java/dev/davivieira/topologyinventory/framework/adapters/output/mysql/SwitchManagementMySQLAdapter.java)
- [RouterManagementRepository.java](/tmp/packt-hex-13/Chapter13/framework/src/main/java/dev/davivieira/topologyinventory/framework/adapters/output/mysql/repository/RouterManagementRepository.java)
- [SwitchManagementRepository.java](/tmp/packt-hex-13/Chapter13/framework/src/main/java/dev/davivieira/topologyinventory/framework/adapters/output/mysql/repository/SwitchManagementRepository.java)
- [RouterMapper.java](/tmp/packt-hex-13/Chapter13/framework/src/main/java/dev/davivieira/topologyinventory/framework/adapters/output/mysql/mappers/RouterMapper.java)

對照的 Go 版主要是：

- [router_management_sqlite_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/router_management_sqlite_adapter.go)
- [switch_management_sqlite_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/switch_management_sqlite_adapter.go)
- [router_management_dao.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/dao/router_management_dao.go)
- [switch_management_dao.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/dao/switch_management_dao.go)
- [sqlite_store.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/sqlite_store.go)
- [router_sqlite_mapper.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/mappers/router_sqlite_mapper.go)

## 已對齊

### 1. router / switch output adapters 都存在

目前 Go 版已有：

- [router_management_sqlite_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/router_management_sqlite_adapter.go)
- [switch_management_sqlite_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/switch_management_sqlite_adapter.go)

這和 Java Chapter 13 的：

- `RouterManagementMySQLAdapter`
- `SwitchManagementMySQLAdapter`

主線一致。

### 2. public method 集合大致對齊

目前 router output adapter 的 public methods：

- `RetrieveRouter`
- `RemoveRouter`
- `PersistRouter`

switch output adapter 的 public methods：

- `RetrieveSwitch`

這和 Java Chapter 13 output adapter 主線一致。

### 3. mapper 主責任大致對齊

目前：

- [router_sqlite_mapper.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/mappers/router_sqlite_mapper.go)

已承接和 Java `RouterMapper` 相同的主責任：

- `RouterDataToDomain`
- `RouterDomainToData`
- `SwitchDataToDomain`
- `SwitchDomainToData`
- `LocationDataToLocation`
- `LocationDomainToLocationData`

### 4. data layer 也有對應 persistence records

目前 Go 版的：

- `router_record.go`
- `switch_record.go`
- `network_record.go`
- `location_record.go`
- `ip_record.go`

已對應 Java 這章的：

- `RouterData`
- `SwitchData`
- `NetworkData`
- `LocationData`
- `IPData`

### 5. framework 內的 SQL/query/write 責任已拆到 dao

目前 Go 版已不是先前的：

- adapter -> store -> data

而是：

- adapter -> dao -> mapper/data

這樣可以避免把 `application/ports/output` 這條 repository-like abstraction，和 framework 內部資料存取層都叫成 repository。

## 刻意差異

### 1. MySQL / Hibernate Reactive vs SQLite / imperative dao

Java 版是：

- MySQL
- Hibernate Reactive
- Panache repository
- `subscribe().asCompletionStage().join()`

Go 版是：

- SQLite
- imperative dao
- transaction + SQL helper methods

這是技術差異，不是主線責任差異。

### 2. Go 保留 error 回傳

Java 版很多地方直接依賴 runtime / framework behavior。

Go 版目前明確回：

- `(Router, error)`
- `(Switch, error)`

這是刻意差異。

## 尚未完全對齊

### 1. Java 是 repository naming，Go 是 dao naming

Java Chapter 13 明確有：

- [RouterManagementRepository.java](/tmp/packt-hex-13/Chapter13/framework/src/main/java/dev/davivieira/topologyinventory/framework/adapters/output/mysql/repository/RouterManagementRepository.java)
- [SwitchManagementRepository.java](/tmp/packt-hex-13/Chapter13/framework/src/main/java/dev/davivieira/topologyinventory/framework/adapters/output/mysql/repository/SwitchManagementRepository.java)

Go 版刻意不用 `repository` 命名，而是：

- [router_management_dao.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/dao/router_management_dao.go)
- [switch_management_dao.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/dao/switch_management_dao.go)

原因是 Go 版把 `application/ports/output` 視為 repository-like contract，framework 內部 collaborator 再叫 `repository` 會撞語意。

### 2. router adapter 的 remove responsibility 還有差異

Java Chapter 13：

- `removeRouter(Id)` 直接呼叫 repository `deleteById(...)`
- return `boolean`

Go 版目前：

- 先 `RetrieveRouter`
- 再 transaction delete
- return removed `Router`

這和 Chapter 08 的做法比較像，還不是 Chapter 13 Java 這章的 remove semantics。

### 3. persist flow 比 Java 更肥

Java Chapter 13 `persistRouter(...)`：

- `RouterMapper.routerDomainToData(router)`
- repository `persist(...)`
- return `router`

Go 版目前 `PersistRouter(...)` 還包含：

- `normalizeRouterIDs(...)`
- `writeRouterRecord(...)`
- child router / switch / network tree write

責任雖然合理，但比 Java adapter 本體重很多。

### 4. tests 還沒對齊到 dao-aware thinking

目前 Go 版測試主要還是 adapter/dao 整合測試：

- [router_management_sqlite_adapter_test.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/router_management_sqlite_adapter_test.go)
- [switch_management_sqlite_adapter_test.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/switch_management_sqlite_adapter_test.go)

但還沒有很明確地切成：

- dao responsibility
- adapter thinness

## 判斷

如果標準是：

- router / switch output adapter 是否存在
- mapper / data records 是否存在
- method 集合是否大致一致

那目前 Go 版 **已大致對齊 Chapter 13 output 主線**。

如果標準是：

- framework data access layer 是否顯式存在
- adapter 是否像 Java 一樣變薄
- remove / persist semantics 是否更接近 Chapter 13 Java

那目前 Go 版 **還沒完全對齊**。

## 建議

Chapter 13 對 Go 版目前最合理的下一步是：

1. 檢查 router adapter 的 `RemoveRouter` 是否要改成更貼 Chapter 13 的語意
2. 檢查 `PersistRouter` 是否還能再變薄
3. 再決定這章剩下的是測試補強，還是只把差異記錄清楚
