# Design: Chapter 04 Adapters

Generated on 2026-04-04
Branch: main
Repo: go-designning-hexagonal-arch
Status: DRAFT

## Problem Statement

Chapter 03 已經把 `RouterNetwork` 這條 application spine 建出來，但 Chapter 04 的重點不是新增 business rule，而是證明同一條 use case 可以被不同 input adapter 驅動，也可以透過不同 output adapter 連到不同的外部資料世界。

目前 Go 專案已經有：

- `RouterNetworkUseCase`
- `RouterNetworkInputPort`
- `RouterNetworkOutputPort`
- `RouterNetworkCLIAdapter`
- `RouterNetworkFileAdapter`

但目前仍缺少 Chapter 04 真正想展示的三個核心：

- REST input adapter
- framework 專屬的 JSON DTO / mapper layer
- 第二種 output adapter

## Goal

以 Java repository 為基礎，補齊 Chapter 04 的 adapter 擴張，但保留 Go 版的可維護性。這代表：

- 保留相同的 use case 與 output port 邊界
- 新增 REST input adapter
- 把目前簡化版 file adapter 升級成真正的 JSON file adapter
- 以 Go 可維護的方式補出第二種 output adapter
- 避免直接搬運 Java 的 JPA / H2 / abstract base class 寫法

## Non-Goals

- 不重做 domain model
- 不回頭改 Chapter 03 的 application contract
- 不導入 ORM
- 不為了模仿 Java 而引入 `Object` 式 request 入口
- 保留 `networkcli` / `networkrest` 兩個入口，讓兩條 wiring 一眼可見

## Java Reference Points

Chapter 04 Java repo 的關鍵訊號是：

- `App.java` 會根據 mode 切不同 adapter
- `RouterNetworkAdapter` 收斂 CLI / REST 共用的 request parsing 與 use case 呼叫
- `RouterNetworkCLIAdapter` 與 `RouterNetworkRestAdapter` 都是 input adapter
- `RouterNetworkFileAdapter` 會讀寫 `inventory.json`
- `RouterNetworkH2Adapter` 展示第二種 output adapter
- `RouterJson` / `NetworkJson` / `RouterJsonFileMapper` 把 framework data model 和 domain 分開

Go 版應保留這些概念，但不需要逐字照搬。

## Approaches Considered

### Approach A: 忠實移植 Java 結構

Summary:
保留 `RouterNetworkAdapter` 抽象基底、保留 Java 式 mode switch、file adapter 改成 JSON、再引入真正資料庫 adapter 來模仿 H2。

Pros:
- 和 Java repo 最接近
- 文件對照容易

Cons:
- 需要額外引入資料庫 driver 或 ORM
- 會讓這個讀書專案過早變成 infrastructure setup
- Go 版的抽象基底會比實際需要更重

### Approach B: Go 折衷版

Summary:
保留 Chapter 04 的概念，但用 Go 標準庫與明確型別收斂。REST adapter 用 `net/http`，file adapter 改成 JSON 檔案讀寫，第二種 output adapter 以 SQLite 落地。

Pros:
- 保留章節核心概念
- 不需要外部依賴
- code path 清楚，測試也容易做

Cons:
- 第二種 output adapter 不會長得像 Java 的 H2/JPA

### Approach C: 跳過 adapter base，直接做 REST + JSON file

Summary:
只做 REST input adapter 和 JSON file adapter，第二種 output adapter 延後。

Pros:
- 最小變更
- 很快可以看到 Chapter 04 一半成果

Cons:
- 章節核心不完整
- output port 可替換性展示不足

## Recommended Approach

選擇 Approach B。

原因：

- Java Chapter 04 的真正教學重點是「同一 use case 面對多種 adapter」。
- 在 Go 版中，`net/http` 和 JSON file 已足夠展示這個概念。
- 若要更貼近 Chapter 04 的教學意圖，第二種 persistence adapter 仍然值得做。
- 在 Go 版中，用 SQLite 取代 H2/JPA，比 memory adapter 更接近章節想表達的內容。

## Proposed Design

### Input Adapters

保留既有：

- `internal/framework/adapters/input/stdin/router_network_cli_adapter.go`

新增：

- `internal/framework/adapters/input/rest/router_network_rest_adapter.go`

Go 版不直接照搬 Java abstract class，而是改成 base adapter struct。

改採：

- `BaseRouterNetworkAdapter`
- 內部持有 `RouterNetworkUseCase`
- 提供 `AddNetworkToRouter(routerID, address, name, cidr)` 共用實作
- CLI 與 REST adapter 透過 embedding 共用這段邏輯，再各自暴露 `HandleAddNetwork(...)`

理由：

- 這比單純 helper function 更接近書裡的 `RouterNetworkAdapter` 概念
- 也比額外引入一個只描述能力的 interface 更有價值
- 在 Go 端仍然保持明確與可讀

### Output Adapters

保留並升級：

- `internal/framework/adapters/output/file/router_network_file_adapter.go`

設計收斂：

- `file` adapter 代表 Chapter 04 的 JSON persistence 路線
- `sqlite` adapter 代表 Chapter 04 的第二種 persistence 路線
- `RouterNetworkFileAdapter` 採 singleton，對齊既有 `RouterViewFileAdapter` 的建立方式

這代表目前 Chapter 04 的重點是：

- `cli -> file adapter`
- REST input adapter
- `rest -> sqlite adapter`
- JSON file persistence
- framework DTO / mapper layer

### Framework DTO And Mapper

新增：

- `internal/framework/adapters/output/file/json/router_json.go`
- `internal/framework/adapters/output/file/json/switch_json.go`
- `internal/framework/adapters/output/file/json/network_json.go`
- `internal/framework/adapters/output/file/json/ip_json.go`
- `internal/framework/adapters/output/file/mappers/router_json_file_mapper.go`

責任：

- JSON DTO 只表達 file serialization shape
- mapper 負責 domain <-> JSON DTO
- file adapter 不直接操作 domain struct 序列化

這點是 Chapter 04 非常值得保留的教學點。

### Test Data

新增：

- `topologyinventory/data/inventory.json`
- `topologyinventory/data/inventory.example.json`

用途：

- 作為 `RouterNetworkFileAdapter` 的輸入檔
- `inventory.example.json` 作為手動恢復用的基準檔
- 測試與 demo 使用相同資料形狀

JSON shape 會對應 mapper 的 DTO，而不是直接 dump domain struct。

## Data Flow

```text
CLI / REST adapter
  -> parse request fields
  -> RouterNetworkUseCase.AddNetworkToRouter(...)
  -> RouterNetworkInputPort
  -> RouterNetworkOutputPort.FetchRouterByID(...)
  -> NetworkOperation.CreateNewNetwork(...)
  -> RouterNetworkOutputPort.PersistRouter(...)
  -> updated Router
  -> presenter/JSON rendering
```

## Method Shape Decisions

### REST Adapter

建議 shape：

```go
type RouterNetworkRESTAdapter struct {
	routerNetworkUseCase usecases.RouterNetworkUseCase
}

func NewRouterNetworkRESTAdapter(
	routerNetworkUseCase usecases.RouterNetworkUseCase,
) RouterNetworkRESTAdapter

func (a RouterNetworkRESTAdapter) HandleAddNetwork(w http.ResponseWriter, r *http.Request)
```

行為：

- 提供 `POST /network/add`
- 讀 query 或 form fields：`routerId`, `address`, `name`, `cidr`
- 成功時回 JSON
- 失敗時回明確 HTTP status code

Go 版不模仿 Java 的 `processRequest(Object)`，而是直接暴露 handler method，由 `cmd/networkrest` 註冊路由。

### CLI Adapter

Go 版的 CLI adapter 會以 stdin-driven 方式實作：

- `HandleAddNetwork(reader, writer)`
- 逐步提示 `routerId`、`address`、`name`、`cidr`
- 讀完後呼叫共用的 `AddNetworkToRouter(...)`
- 最後將 router JSON 寫到 output

這樣比直接傳四個 primitives 更接近 Java 版 `Scanner` 的章節語意，也讓 `cmd/networkcli` 真正成為 CLI composition root。

### File Adapter

`RouterNetworkFileAdapter` 改成：

- 初始化時讀 `data/inventory.json`
- constructor 使用 singleton
- `FetchRouterByID` 先載入 DTO，再 map 成 domain
- `PersistRouter` 更新 DTO，再寫回 inventory 檔案

這代表 Chapter 04 的 file adapter 將不再是記憶體 sample store。

### SQLite Adapter

新增：

- `internal/framework/adapters/output/sqlite/router_network_sqlite_adapter.go`
- `internal/framework/adapters/output/sqlite/data/router_record.go`
- `internal/framework/adapters/output/sqlite/data/switch_record.go`
- `internal/framework/adapters/output/sqlite/data/network_record.go`
- `internal/framework/adapters/output/sqlite/data/ip_record.go`
- `internal/framework/adapters/output/sqlite/data/protocol_record.go`
- `internal/framework/adapters/output/sqlite/data/router_type_record.go`
- `internal/framework/adapters/output/sqlite/data/switch_type_record.go`
- `internal/framework/adapters/output/sqlite/mappers/router_sqlite_mapper.go`

設計：

- 直接使用 `database/sql`
- 不引入 ORM
- 在 `rest` mode 啟動時建立或開啟 `data/sqlite.db`
- schema 先維持最小：
  - `routers`
  - `switches`
  - `networks`

目標不是做完整 persistence framework，而是清楚表達第二種 output adapter。

## Verification Strategy

最低驗證：

- `cd topologyinventory && go test ./...`

Chapter 04 需要新增的測試：

- REST adapter request parsing 與 HTTP status tests
- file adapter JSON round-trip tests
- mapper tests
- SQLite adapter CRUD / fetch / persist tests

## Risks To Watch

1. file adapter 如果直接對 domain struct 做 JSON serialization，會把 Chapter 04 最重要的 mapper 邏輯繞掉。
2. REST adapter 若把 business decision 放進 handler，會破壞 application / framework 邊界。
3. file adapter 直接改寫固定 inventory 檔案，所以測試必須用 temp copy，不可直接寫 repo 內的 `data/inventory.json`。
4. SQLite schema 與 domain shape 若處理不好，會讓 `persist` 路徑比 Chapter 04 本身還複雜。

## Implementation Order

1. 建立 JSON DTO 與 mapper
2. 把 file adapter 升級成讀寫 `data/inventory.json`
3. 新增 SQLite output adapter
4. 讓 `cmd/networkrest` 切到 SQLite adapter
5. 新增 REST adapter
5. 更新 `docs/chapter-04.md`
6. 跑 `go test ./...`

## Success Criteria

- `RouterNetworkOutputPort` 同時有 file 與 sqlite 兩種實作
- `RouterNetworkFileAdapter` 讀寫 JSON inventory
- REST adapter 能成功呼叫既有 use case
- framework JSON DTO 與 domain model 明確分離
- 文件清楚標註哪些地方與 Java repo 一致，哪些是 Go 版刻意調整
