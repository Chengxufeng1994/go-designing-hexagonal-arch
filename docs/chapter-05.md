# Chapter 05

## 標題

Handling Communication with Events and Messaging

## 概述

Chapter 05 的重點，不再只是把 use case 接到不同的 input/output adapter，而是讓 application 在完成核心行為後，進一步和外部世界做「通知」。

這一章延續 Chapter 04 已經完成的 `RouterNetwork` 主線，但新增了一條新的 adapter 軸線：

- 新增 network 後，不只要 persist router
- 還要把這個動作轉成 event
- 再透過 messaging / notification adapter 對外發布

如果 Chapter 04 講的是「同一條 use case 如何被不同介面驅動」，Chapter 05 講的就是「這條 use case 做完之後，如何和外部系統溝通」。

對目前這個 Go 專案來說，Chapter 04 的基礎已經不錯：

- `RouterNetworkUseCase`
- `RouterNetworkInputPort`
- file output adapter
- sqlite output adapter
- CLI / REST input adapter

所以 Chapter 05 真正新增的主題，不是再擴充 router persistence，而是補出 notification/event 這條線。

## 技術需求

Chapter 05 在 Java 版中的技術需求可以整理成：

- 保留既有 `RouterNetworkUseCase`
- 讓 `RouterNetworkInputPort` 除了 persistence output port 外，再依賴一個 notification output port
- 在 `rest` flow 中，新增 Kafka adapter 作為 notification output adapter
- 啟動 WebSocket adapter，讓 event 能被外部 client 接收
- 讓 `App` 在 `rest` mode 下同時組裝 persistence + notification

Go 版如果要對齊這章，重點不在 domain 規則，而在 application hexagon 外圍新增 event communication adapters。

這裡有一個刻意的 Go 收斂：

- 保留書中的 notification 主線
- 但不硬搬 `GetEvent()` 這種比較偏 sample plumbing 的 boundary
- `NotifyEventOutputPort` 只保留 use case 真正需要的 `SendEvent(...)`
- 目前程式碼先用 direct WebSocket output adapter 跑通主線，下一步會補 Kafka 版對齊書中的 default flow

## 章節主線

Chapter 05 的 Java `App.java` 已經把主線寫得很清楚：

- `cli` 模式
  - input adapter: `RouterNetworkCLIAdapter`
  - output adapter: `RouterNetworkFileAdapter`
  - 不做 notification
- `rest` 模式
  - input adapter: `RouterNetworkRestAdapter`
  - persistence output adapter: `RouterNetworkH2Adapter`
  - notification output adapter: `NotifyEventKafkaAdapter`
  - 再額外啟動 `NotifyEventWebSocketAdapter`

也就是說，Chapter 05 真正要表達的是：

- 同一條 use case 可以同時依賴多個 output port
- persistence 與 messaging 是兩條不同責任的外部溝通管道
- REST flow 比 CLI flow 多了一層通知能力

## Chapter 05 Java 類別清單

目前已確認的核心 Java classes 包括：

- `dev.topologyinventory.App`
- `application.usecases.RouterNetworkUseCase`
- `application.ports.input.RouterNetworkInputPort`
- `application.ports.output.RouterNetworkOutputPort`
- `application.ports.output.NotifyEventOutputPort`
- `framework.adapters.input.RouterManageNetworkAdapter`
- `framework.adapters.input.stdin.RouterNetworkCLIAdapter`
- `framework.adapters.input.rest.RouterNetworkRestAdapter`
- `framework.adapters.input.websocket.NotifyEventWebSocketAdapter`
- `framework.adapters.output.file.RouterNetworkFileAdapter`
- `framework.adapters.output.h2.RouterNetworkH2Adapter`
- `framework.adapters.output.kafka.NotifyEventKafkaAdapter`
- `framework.adapters.output.file.mappers.RouterJsonFileMapper`
- `framework.adapters.output.h2.mappers.RouterH2Mapper`

另外，Chapter 05 仍延續使用 Chapter 02~04 已建立的 domain 類型，例如：

- `Router`
- `Switch`
- `Network`
- `IP`
- `RouterId`

## Java -> Go 對照表

| Java class | 目前 Go 對應 | 狀態 | 備註 |
| --- | --- | --- | --- |
| `App` | [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/networkcli/main.go), [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/networkrest/main.go) | 部分對齊 | Go 版保留雙入口，不用單一 mode switch |
| `RouterNetworkUseCase` | [router_network_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/router_network_use_case.go) | 已對齊主線 | 已包含 `AddNetworkToRouter(...)` 與 `GetRouter(...)` |
| `RouterNetworkInputPort` | [router_network_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/router_network_input_port.go) | 已對齊主線 | 已新增 notify output port，且 event 在成功後才送 |
| `RouterNetworkOutputPort` | [router_network_output_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/output/router_network_output_port.go) | 已有 | Go 版額外回 `error` |
| `NotifyEventOutputPort` | [notify_event_output_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/output/notify_event_output_port.go) | 已有 | Go 版收斂成只暴露 `SendEvent(event string) error` |
| `RouterManageNetworkAdapter` | [base_router_network_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/base_router_network_adapter.go) | Go 版對應 | Go 版仍用 base adapter struct 收斂 request parsing |
| `RouterNetworkCLIAdapter` | [router_network_cli_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/stdin/router_network_cli_adapter.go) | 已有 | 已改成 stdin-driven flow，語意接近 Java `Scanner` |
| `RouterNetworkRestAdapter` | [router_network_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/router_network_rest_adapter.go) | 已有 | Go 版用 `net/http` handler，而不是讓 adapter 直接持有 server |
| `NotifyEventWebSocketAdapter` | [notify_event_websocket_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/websocket/notify_event_websocket_adapter.go), [notify_event_websocket_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/websocket/notify_event_websocket_adapter.go) | Go 版替代 | input adapter 專管 connection，output adapter 實作 notification port |
| `RouterNetworkFileAdapter` | [router_network_file_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/file/router_network_file_adapter.go) | 已有 | Chapter 04 基線可直接延用 |
| `RouterNetworkH2Adapter` | [router_network_sqlite_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/router_network_sqlite_adapter.go) | Go 版替代 | 以 SQLite adapter 對應第二種 persistence adapter |
| `NotifyEventKafkaAdapter` | 規劃中 | 待補齊 | 下一步會補 `output/kafka`，並讓 `networkrest` 預設走 Kafka notification flow |
| `RouterJsonFileMapper` | [router_json_file_mapper.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/file/mappers/router_json_file_mapper.go) | 已有 | file mapper 可直接沿用 |
| `RouterH2Mapper` | [router_sqlite_mapper.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/mappers/router_sqlite_mapper.go) | Go 版替代 | sqlite mapper 已存在 |

## 已一致的部分

目前和 Java Chapter 05 已經能直接對上的部分包括：

- `RouterNetworkUseCase` 已包含 `AddNetworkToRouter(...)` 與 `GetRouter(...)`
- `RouterNetworkInputPort` 已同時依賴 persistence 與 notification output ports
- `RouterNetworkCLIAdapter` 已是 stdin-driven flow
- `RouterNetworkRestAdapter` 已同時提供 `/network/add` 與 `/network/get`
- `RouterNetworkFileAdapter` 已存在
- `RouterNetworkSQLiteAdapter` 已能作為第二種 persistence adapter
- WebSocket notification flow 已存在
- file/sqlite mapper 分層已存在

也就是說，Chapter 05 不是要推倒重來。Chapter 04 建好的 persistence / adapter spine 幾乎都能直接沿用。

## 目前差異

目前和 Java repo 相比，真正還沒對齊的重點有這些：

1. Go 版仍保留雙入口
   Java Chapter 05 用單一 `App.java` 以 mode 切換 `cli/rest`。Go 版則延續 Chapter 04 的雙入口：
   - [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/networkcli/main.go)
   - [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/networkrest/main.go)

2. `routercli` 仍保留在舊的 `RouterViewUseCase`
   這是刻意保留的早期章節基線。Chapter 05 的主線 read path 會回到 `RouterNetworkUseCase.GetRouter(...)`，但暫不切 CLI wiring。

3. Java 用 Kafka 再轉 WebSocket，Go 版目前仍以 direct WebSocket output adapter 承擔 notification
   這是目前狀態，不是最終定案。下一步會補 Kafka KRaft + Kafka UI，讓 `networkrest` 預設回到 Kafka 主線。

其中這三點都是刻意差異，不再是缺功能。

## Go 版目前可重用的基礎

Chapter 05 若要往下做，現在已有的可重用基礎包括：

- [router_network_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/router_network_use_case.go)
- [router_network_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/router_network_input_port.go)
- [router_network_output_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/output/router_network_output_port.go)
- [router_network_cli_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/stdin/router_network_cli_adapter.go)
- [router_network_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/router_network_rest_adapter.go)
- [router_network_file_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/file/router_network_file_adapter.go)
- [router_network_sqlite_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/router_network_sqlite_adapter.go)

真正新的工作會集中在：

- Kafka adapter 與 repo root `docker-compose.yml`
- `routercli` 是否在後續章節移除
- `web/` demo pages 要不要再更貼近書裡的靜態資產結構

## 已完成 / 待完成

### 已完成

- Chapter 04 的 `RouterNetwork` 主線已存在
- CLI / REST input adapters 已存在
- file / sqlite persistence adapters 已存在
- file / sqlite mapper 已存在
- `networkcli` 已是 stdin-driven
- `networkrest` 已能驅動 sqlite persistence
- `RouterNetworkUseCase` 已補 `GetRouter(...)`
- `RouterNetworkInputPort` 已接上 notification output port
- `NotifyEventWebSocketAdapter` 已落地
- `/network/add`、`/network/get`、`/events` 已可用
- `web/` 已有對應的 add/get/events demo pages
- Kafka 化的 Chapter 05 default flow 已完成設計，待實作

### 待完成

- 補 `output/kafka.NotifyEventKafkaAdapter`
- 在 repo root 補 `docker-compose.yml`，以 KRaft mode 啟動 `kafka` 與 `kafka-ui`
- 讓 `networkrest` 預設改走 Kafka notification adapter，direct WebSocket 保留為 fallback
- 決定 `routercli` 是否在後續章節移除
- 視需要補 `web/` 的更多靜態資產與美術內容

## 總結

Chapter 05 的核心，不是新增新的 router business rule，而是把 application behavior 從「完成資料變更」推進到「完成資料變更後通知外部世界」。

對目前這個 Go 專案來說，Chapter 04 已經把最難的基礎搭好了：

- input adapters
- persistence output adapters
- framework mapper

所以 Chapter 05 真正要做的，是在這個基礎上新增第二條 output 軸線：

- persistence
- notification

這也是 Chapter 05 最重要的設計訊號：一條 use case 可以同時依賴多個 outbound ports，而不需要讓 domain 直接知道 Kafka 或 WebSocket。

Go 版目前已鎖定的收斂是：

- `Adding ...` event 在 persist 成功後才送
- `Retrieving ...` event 在 fetch 成功後才送
- `NotifyEventOutputPort` 只保留 `SendEvent(event string) error`
- WebSocket 拆成兩層
  - input adapter 管 connection 與 broadcast
  - output adapter 實作 notification output port
- Kafka 會補成 Chapter 05 預設 notification output adapter
- repo root 會補 `docker-compose.yml`
  - `kafka`
  - `kafka-ui`
  - KRaft mode
- `routercli` 先保留為早期章節基線，後續章節可能移除
- `web/` 提供對應 Chapter 05 的瀏覽器 demo pages

## Kafka Smoke Test

目前最短的本機驗證路徑是直接驗 `REST -> Kafka -> WebSocket`。

1. 啟動 Kafka 與 Kafka UI

```bash
docker compose up -d
```

2. 啟動 `networkrest`

```bash
cd topologyinventory
go run ./cmd/networkrest
```

3. 開啟事件頁面

- 直接打開 [events.html](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/web/events.html)
- 或用任意靜態檔案 server 提供 `web/`

4. 送一筆 add network request

```bash
curl -X POST "http://localhost:8080/network/add?routerId=ca23800e-9b5a-11eb-a8b3-0242ac130003&address=20.0.0.0&name=Marketing&cidr=8"
```

5. 預期結果

- `curl` 會回 router JSON
- `events.html` 會收到：
  `Adding Marketing network to router ca23800e-9b5a-11eb-a8b3-0242ac130003`
- Kafka UI 可在 `http://localhost:8081` 看到 broker 與 topic

如果你要驗 direct websocket fallback，可以在啟動 `networkrest` 前指定：

```bash
cd topologyinventory
NOTIFY_EVENT_ADAPTER=websocket go run ./cmd/networkrest
```

如果你要指定 broker 或 topic，也可以覆蓋預設值：

```bash
cd topologyinventory
KAFKA_BROKERS=localhost:9094 KAFKA_TOPIC=router-network-events go run ./cmd/networkrest
```

## 問題

讀完 Chapter 05 後，可以用這些問題回顧：

1. 為什麼 notification 應該是一個新的 output port，而不是直接寫進 REST adapter？
2. 為什麼 persistence 與 messaging 要拆成兩條 outbound responsibilities？
3. 如果新增 network 成功但通知失敗，application 應該怎麼定義行為？
4. 為什麼 Go 版可以不把 `GetEvent()` 放進 application boundary？
5. `routercli` 應該在第幾章開始正式移除？
