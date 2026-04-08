# Chapter 08

## 標題

Building the Framework Hexagon

## 概述

Chapter 08 的重點是把 Chapter 07 已經整理好的 application hexagon，接到具體 framework adapters。

這章的核心不是再改 domain 或 use case，而是：

- 實作 input adapters
- 實作 output adapters
- 決定 framework bootstrapping 方式
- 讓 framework layer 明確依賴 application contracts
- 驗證 framework hexagon 可以真正驅動系統

來源：
- O’Reilly 第二版 Chapter 8 目錄：<https://www.oreilly.com/library/view/designing-hexagonal-architecture/9781837635115/>
- Packt Chapter 8 頁面：<https://www.packtpub.com/en-UA/product/designing-hexagonal-architecture-with-java-second-edition-9781837635115/chapter/chapter-8-building-the-framework-hexagon-10/section/technical-requirements-ch10lvl1sec70>
- Java repo：<https://github.com/PacktPublishing/Designing-Hexagonal-Architecture-with-Java/tree/main/Chapter08>

## 書中的 Chapter 08 主線

目前可確認的 framework 主線是：

1. Bootstrapping the framework hexagon
2. Implementing output adapters
   - router management output adapter
   - switch management output adapter
3. Implementing input adapters
   - router management input adapter
   - switch management input adapter
   - network management input adapter
4. Testing the framework hexagon

對 `topologyinventory` 來說，這代表：

- Chapter 07 的 `RouterManagement` / `SwitchManagement` / `NetworkManagement` contracts 已固定
- Chapter 08 要讓 framework adapters 真正對應這三條 application boundary
- 舊章節遺留的 `router_network` 語言應退出主線

## 目前 Go 版 framework 現況

### Input Adapters

- [router_management_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter.go)
- [switch_management_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/switch_management_rest_adapter.go)
- [network_management_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/network_management_rest_adapter.go)
- [notify_event_websocket_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/websocket/notify_event_websocket_adapter.go)

### Output Adapters

- [router_management_sqlite_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/router_management_sqlite_adapter.go)
- [switch_management_sqlite_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/switch_management_sqlite_adapter.go)
- [router_sqlite_mapper.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/mappers/router_sqlite_mapper.go)
- [sqlite_store.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/sqlite_store.go)
- [notify_event_kafka_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/kafka/notify_event_kafka_adapter.go)
- [notify_event_websocket_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/websocket/notify_event_websocket_adapter.go)

### Entrypoint

- [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/app/main.go)

目前 `cmd/app` 是唯一 framework bootstrapping entrypoint。

## 已對齊的部分

### 1. Framework 主線已改成 management language

目前 input/output 主線都已經是：

- `RouterManagement`
- `SwitchManagement`
- `NetworkManagement`

舊的：

- `router_network_*`
- CLI
- file persistence

都已退出 Chapter 08 主線。

### 2. Input adapters 已存在完整主線

目前 framework input 已有三條 management adapter：

- router
- switch
- network

它們都透過 Chapter 07 的 application contracts 驅動，不再直接承接 Chapter 05 風格的 use case。

### 3. Output adapters 已對齊主要 responsibility

目前 output 主線是：

- `RouterManagementSQLiteAdapter`
- `SwitchManagementSQLiteAdapter`

其中：

- router output adapter 已對齊 `retrieve / remove / persist`
- switch output adapter 只保留 `retrieve`

這和書中的 H2 adapter 主責任一致。

### 4. Mapper 主 API 已對齊

[router_sqlite_mapper.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/mappers/router_sqlite_mapper.go) 目前已收成和 `RouterH2Mapper` 對應的主要方法：

- `RouterDataToDomain`
- `RouterDomainToData`
- `SwitchDataToDomain`
- `SwitchDomainToData`
- `LocationDataToLocation`
- `LocationDomainToLocationData`

### 5. Bootstrapping 已集中到單一 entrypoint

[main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/app/main.go) 目前負責：

- 建立 sqlite store
- 注入 sqlite output adapters
- 建立 application input ports
- 注入 REST / websocket / kafka adapters
- 建立 gorilla mux routes

這是 Go 版目前明確的 framework bootstrapping 方式。

## 刻意差異

以下差異是目前 Go 版保留的技術選擇，不是漏做：

### 1. `output/h2` 改為 `output/sqlite`

書中使用：

- H2
- JPA / `EntityManager`

Go 版使用：

- SQLite
- `sqliteStore`

所以 package 名稱與底層 persistence 技術必然不同。

### 2. `input/generic` 改為 `input/rest`

書中的 generic adapter 是 Java 版的 framework input 表達方式。

Go 版目前刻意保留：

- `input/rest`
- gorilla/mux
- JSON response

也就是 transport 細節直接放在 framework input adapter 裡。

### 3. Bootstrapping 方式不同

書中 adapter 會用 `getInstance()` / `setPorts()` 風格。

Go 版目前改成：

- `main.go` 集中建構 dependency graph
- adapter 自身不負責 singleton lifecycle

### 4. Go 保留 `error`

書中的 Java adapter 與 mapper 很多地方依賴：

- runtime exception
- `null`

Go 版保留：

- `(value, error)`

這是刻意保留的語言差異。

## 尚未完全對齊的部分

### 1. Type naming 仍有混合

檔名目前是：

- `*_rest_adapter.go`

但 type 還是：

- `RouterManagementGenericAdapter`
- `SwitchManagementGenericAdapter`
- `NetworkManagementGenericAdapter`

這代表檔名語言和 type 語言還沒有完全一致。

### 2. `notify_event` 仍留在 framework tree

目前仍保留：

- websocket input adapter
- kafka output adapter
- websocket output adapter

這些是 Chapter 05 支線，不是 Chapter 08 主線，但目前還在 repo 內。

### 3. `NetworkManagement` 沒有獨立 sqlite output adapter

這點不一定是問題，因為 network persistence 附著在 router/switch aggregate 上。

但如果只看目錄外觀，會和 router/switch 的對稱性不同。

### 4. 文件仍需以現況為準持續更新

Chapter 08 的 code 目前已比舊版規劃文件更接近書。

之後如果再調整：

- adapter naming
- websocket/kafka 邊線
- bootstrapping style

這份文件也要跟著更新。

## 目前判斷

如果只看 Chapter 08 的 framework 主線：

- router input adapter
- switch input adapter
- network input adapter
- router output adapter
- switch output adapter
- mapper
- framework bootstrapping

那目前 Go 版已經大致對齊。

如果要追求更接近書的表面形式，下一步會是：

1. 決定 `*GenericAdapter` / `*RESTAdapter` 命名是否統一
2. 決定 `notify_event` 這條 framework 支線是否要從 Chapter 08 主文件中弱化
3. 如果需要，補一份 `output/h2 vs output/sqlite` 的獨立對照文件
