# Chapter 04

## 標題

Creating Adapters to Interact with the Outside World

## 概述

Chapter 04 的重點，是把前一章已經整理好的 application hexagon，真正接到 framework hexagon。這一章不再只停留在 use case、input port、output port 的定義，而是開始具體展示：

- 同一條 use case 如何被不同 input adapter 驅動
- output port 如何對接不同外部技術
- framework adapter 如何把外部資料格式轉進 domain / application

如果 Chapter 03 講的是「行為邊界」，Chapter 04 講的就是「邊界外面真的接什麼」。

對目前這個 Go 專案來說，Chapter 03 已經把 `RouterNetwork` 這條線補齊，所以 Chapter 04 的起點不錯。真正缺少的是：

- 加入 REST input adapter
- 把 file adapter 升級成 JSON persistence adapter
- 加入第二種 output adapter
- 加入 framework 專屬的 persistence DTO / mapper layer

## 技術需求

Chapter 04 在 Java 版中的技術需求可以整理成：

- 保留 Chapter 03 已建立的 `RouterNetworkUseCase`
- 讓同一條 use case 可以被 `CLI` 與 `REST` 兩種 input adapter 使用
- 讓同一條 output port 可以由 `file` 與 `H2` 兩種 output adapter 實作
- 在 framework layer 內建立 JSON / database data model 與 mapper
- 在最外層 `App` 入口根據外部模式切換 adapter

Go 版如果要對齊這章，重點不是改 domain，而是擴大 framework adapters 的種類與職責。

## 章節主線

Chapter 04 的 Java `App.java` 已經很明確地展示這章在做什麼：

- `cli` 模式
  - input adapter: `RouterNetworkCLIAdapter`
  - output adapter: `RouterNetworkFileAdapter`
- `rest` 模式
  - input adapter: `RouterNetworkRestAdapter`
  - output adapter: `RouterNetworkH2Adapter`

也就是說，Chapter 04 不是新增新的 use case，而是用同一條 `RouterNetwork` use case 去接兩種不同的外部世界。

## Chapter 04 Java 類別清單

已確認存在的 Java classes 包括：

- `dev.topologyinventory.App`
- `application.usecases.RouterNetworkUseCase`
- `application.ports.input.RouterNetworkInputPort`
- `application.ports.output.RouterNetworkOutputPort`
- `framework.adapters.input.RouterNetworkAdapter`
- `framework.adapters.input.stdin.RouterNetworkCLIAdapter`
- `framework.adapters.input.rest.RouterNetworkRestAdapter`
- `framework.adapters.output.file.RouterNetworkFileAdapter`
- `framework.adapters.output.file.json.RouterJson`
- `framework.adapters.output.file.json.NetworkJson`
- `framework.adapters.output.file.mappers.RouterJsonFileMapper`
- `framework.adapters.output.h2.RouterNetworkH2Adapter`
- `framework.adapters.output.h2.data.RouterData`
- `framework.adapters.output.h2.data.SwitchData`
- `framework.adapters.output.h2.data.NetworkData`
- `framework.adapters.output.h2.mappers.RouterH2Mapper`

另外，Chapter 04 仍延續使用 Chapter 02~03 已建立的 domain 類型，例如：

- `Router`
- `Switch`
- `Network`
- `IP`
- `RouterId`

## Java -> Go 對照表

| Java class | 目前 Go 對應 | 狀態 | 備註 |
| --- | --- | --- | --- |
| `App` | [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/networkcli/main.go), [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/networkrest/main.go) | Go 版對應 | Go 版以雙入口清楚表達 `cli -> file` 與 `rest -> sqlite` |
| `RouterNetworkUseCase` | [router_network_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/router_network_use_case.go) | 已有 | 主責任一致 |
| `RouterNetworkInputPort` | [router_network_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/router_network_input_port.go) | 已有 | orchestration 已建立 |
| `RouterNetworkOutputPort` | [router_network_output_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/output/router_network_output_port.go) | 已有 | Go 版額外回 `error` |
| `RouterNetworkAdapter` | [base_router_network_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/base_router_network_adapter.go) | Go 版對應 | 以 base adapter struct 取代 Java abstract base，CLI / REST 透過 embedding 共用實作 |
| `RouterNetworkCLIAdapter` | [router_network_cli_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/stdin/router_network_cli_adapter.go) | 部分對齊 | Go 版以 `HandleAddNetwork(reader, writer)` 從 stdin 逐步讀取輸入，語意更接近 Java 版的 `Scanner` flow |
| `RouterNetworkRestAdapter` | [router_network_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/router_network_rest_adapter.go) | 已有 | Go 版用 `net/http` 暴露 `HandleAddNetwork(w, r)` |
| `RouterNetworkFileAdapter` | [router_network_file_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/file/router_network_file_adapter.go) | 已有 | Go 版現在讀寫 [inventory.json](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/data/inventory.json)，並以 singleton 建立 |
| `RouterJson` | [router_json.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/file/json/router_json.go) | 已有 | Go 版以 JSON DTO 表達 persistence shape |
| `NetworkJson` | [network_json.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/file/json/network_json.go) | 已有 | Go 版以 JSON DTO 表達 persistence shape |
| `RouterJsonFileMapper` | [router_json_file_mapper.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/file/mappers/router_json_file_mapper.go) | 已有 | domain <-> JSON mapper 已建立 |
| `RouterNetworkH2Adapter` | [router_network_sqlite_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/router_network_sqlite_adapter.go) | Go 版替代 | 以 SQLite adapter 對應 Java 的第二種 persistence adapter |
| `RouterData` | [router_record.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/data/router_record.go) | Go 版替代 | 以 SQLite record 取代 H2/JPA entity |
| `SwitchData` | [switch_record.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/data/switch_record.go) | Go 版替代 | 以 SQLite record 取代 H2/JPA entity |
| `NetworkData` | [network_record.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/data/network_record.go) | Go 版替代 | 以 SQLite record 取代 H2/JPA entity |
| `RouterH2Mapper` | [router_sqlite_mapper.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/mappers/router_sqlite_mapper.go) | Go 版替代 | 以 `RouterSQLiteMapper` 對應 Java 的 H2 mapper |

## 已一致的部分

目前和 Java repo 已經對齊的部分包括：

- `RouterNetwork` 這條 use case 已存在
- `RouterNetworkInputPort` 與 `RouterNetworkOutputPort` 已存在
- CLI 方向的 `RouterNetworkCLIAdapter` 已存在
- file 方向的 `RouterNetworkFileAdapter` 已存在
- `networkcli` 已能展示 Chapter 04 會繼續沿用的 `RouterNetwork` 行為

也就是說，Chapter 04 並不是從零開始。Go 版已經先有這章的一半骨架。

## 目前差異

目前和 Java repo 相比，主要差異有這些：

1. Go 版的 `RouterNetworkAdapter` 是 base struct，不是 Java abstract class
   Java 用 abstract adapter 收斂 CLI / REST 共用轉換邏輯；Go 版以 `BaseRouterNetworkAdapter` 搭配 embedding 來保留相同概念。

2. Go 版的第二種 persistence adapter 使用 SQLite，而不是 H2/JPA
   Java 用 `RouterNetworkH2Adapter`；Go 版會以 `database/sql + sqlite` 保留相同的教學概念，但不用搬 JPA。

3. Go 版用雙入口取代單一 mode switch
   Java 用單一 `App.java` 以 mode 切 adapter；Go 版則用 `cmd/networkcli` 與 `cmd/networkrest` 讓兩條 wiring 更直接。

4. Go 版把 constructor 與資料路徑固定化
   `networkcli` 固定使用 [inventory.json](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/data/inventory.json)，`networkrest` 固定使用 [sqlite.db](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/data/sqlite.db)。file adapter 透過 singleton 保持和 `RouterViewFileAdapter` 一致的建立方式，另外保留 [inventory.example.json](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/data/inventory.example.json) 作為手動恢復基準。

## Go 版目前可重用的基礎

目前 Go 專案已經有幾個可直接沿用的基礎：

- [router_network_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/router_network_use_case.go)
- [router_network_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/router_network_input_port.go)
- [router_network_output_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/output/router_network_output_port.go)
- [router_network_cli_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/stdin/router_network_cli_adapter.go)
- [router_network_file_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/file/router_network_file_adapter.go)
- [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/networkcli/main.go)
- [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/networkrest/main.go)

真正新的工作會集中在：

- REST input adapter
- JSON file persistence adapter
- SQLite output adapter
- framework data mapper layer
- `networkrest` 的 SQLite output adapter

## 已完成 / 待完成

### 已完成

- `RouterNetwork` use case 已存在
- CLI input adapter 已存在
- REST input adapter 已存在
- file output adapter 已升級成 JSON persistence adapter
- SQLite output adapter 已存在
- JSON DTO 與 mapper 已存在
- JSON DTO 已補上 `Protocol`、`RouterType`、`SwitchType` 等型別，結構更貼近 Java repo
- file mapper 保持單一 `RouterJSONFileMapper`，公開方法收斂成 `ToDomain` / `ToJSON`
- sqlite data 也已補成和 file/json 對稱的型別集合
- `networkcli` 直接透過 [inventory.json](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/data/inventory.json) 執行 file adapter
- Chapter 03 的 `RouterNetwork` 主線已可執行

### 待完成

- 視需要補 `networkcli` / `networkrest` 的使用說明
- 視需要補 REST adapter 的 end-to-end smoke 驗證

## 設計收斂

目前已決定的 Go 版 Chapter 04 方向如下：

- REST adapter 使用 Go 標準庫 `net/http`
- 以 `BaseRouterNetworkAdapter` 搭配 embedding 收斂 CLI / REST 共用 request parsing 與 use case 呼叫
- `RouterNetworkFileAdapter` 改成真正讀寫 [inventory.json](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/data/inventory.json)，並以 singleton 建立
- `cli` mode 使用 file adapter，`rest` mode 使用 SQLite adapter
- framework 層新增 JSON DTO 與 mapper，明確分離 domain 與 persistence shape

詳細實作計畫見：

- [2026-04-04-chapter-04-adapters-design.md](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/docs/plans/2026-04-04-chapter-04-adapters-design.md)

## 總結

Chapter 04 的核心不是新增新的 business behavior，而是證明：

- 同一條 use case 可以被不同協定驅動
- 同一條 output port 可以被不同 persistence 技術實作
- domain 與 application 不需要知道 framework 細節

對目前這個 Go 專案來說，這章最重要的觀察是：

- `RouterNetwork` 這條 application spine 已經有了
- 真正還沒做的是 framework adapter 的擴張
- 因此 Chapter 04 的 Go 版工作，會比較像「擴張 framework hexagon」，不是回頭重做 domain / application

## 問題

讀完這一章後，可以用這些問題做回顧：

1. 為什麼同一條 use case 可以同時被 CLI 與 REST 使用？
2. 為什麼 framework 層需要自己的 DTO / mapper，而不是直接把 domain object 序列化？
3. 如果 output port 已經存在，為什麼還需要第二種 output adapter？
4. 在 Go 版中，Chapter 04 最值得先做的是 REST adapter，還是第二種 persistence adapter？
5. 如果不想過早引入真正資料庫，Go 版應該如何保留章節概念，又避免 over-engineering？
