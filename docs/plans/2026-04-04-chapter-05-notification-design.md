# Chapter 05 Notification Design

## 目標

Chapter 05 的重點不是重做 Chapter 04 的 persistence，而是在既有 `RouterNetwork` 主線上新增 notification 這條 outbound flow。

Go 版這次要表達的核心是：

- `RouterNetworkUseCase` 除了 persistence output port 之外，再依賴一個 notification output port
- `AddNetworkToRouter(...)` 成功進入 use case flow 後會發 event
- `GetRouter(...)` 也會發 event
- REST flow 預設會把 event 送進 Kafka，再轉送到 WebSocket clients

這樣可以保留書中要表達的架構訊號：

- 同一條 use case 可以同時依賴多個 outbound ports
- persistence 與 notification 是兩條不同責任
- application layer 不需要知道 Kafka 或 WebSocket 細節
- `networkrest` 比 `networkcli` 多出 messaging 這條 outbound flow

## 對齊原則

這份設計稿以「先盡量貼書」為原則，不先發明新的 event schema，也不先導入 Go 專屬抽象。

本次明確決議：

- `NotifyEventOutputPort` 保留書中的 method name，但改成 Go 的 error-aware 版本
- event payload 直接使用 `string`
- event message 內容直接照書
- `RouterNetworkUseCase` 補上 `GetRouter(...)`
- `routercli` 暫時維持獨立，但 Chapter 05 主線的 read path 改由 `RouterNetworkUseCase.GetRouter(...)` 承擔
- 保留 direct WebSocket output adapter 當 fallback
- 預設 `networkrest` 改走 Kafka notification adapter
- Kafka 採 KRaft mode，不使用 Zookeeper
- `docker-compose.yml` 放在 repo root，提供 `kafka` 與 `kafka-ui`
- Kafka adapter 會貼近書中的 producer + consumer + websocket forward flow
- `web/` 提供 add/get/events 的 browser demo

## Use Case Shape

`RouterNetworkUseCase` 在 Chapter 05 會收斂成：

```go
type RouterNetworkUseCase interface {
	AddNetworkToRouter(
		routerID valueobject.RouterID,
		network valueobject.Network,
	) (entity.Router, error)
	GetRouter(routerID valueobject.RouterID) (entity.Router, error)
}
```

理由：

- 與書中的 use case shape 對齊
- 讓 notification flow 可以同時覆蓋 write path 與 read path
- `routercli` 雖然獨立存在，但 `RouterNetwork` 這條 application boundary 仍可完整對照書中的 Chapter 05

## Notification Output Port

`NotifyEventOutputPort` 保留書中的 method name，但簽名改成 Go 版：

```go
type NotifyEventOutputPort interface {
	SendEvent(event string) error
}
```

`GetEvent()` 不再放進 application boundary。

理由：

- use case 真正需要的能力只有送 event
- `GetEvent()` 比較像 Java sample 為了串 Kafka/WebSocket 所留下的 plumbing API，不是 application 的核心需求
- 保留書中的 method 名稱，但用 Go 的 `error` 風格處理 failure
- 降低 Chapter 05 的實作範圍
- 把焦點放在多 output ports 與 notification flow，而不是 event modeling
- direct WebSocket 與 Kafka 版本都可以實作同一個 port，由 composition root 決定注入哪個 adapter

## Event Messages

event message 內容直接照書：

- `Adding <networkName> network to router <routerUUID>`
- `Retrieving router ID <routerUUID>`

對應規則：

- `AddNetworkToRouter(...)`
  - 先 fetch router
  - 執行 create/persist flow
  - persist 成功後才送出 `Adding ...`
- `GetRouter(...)`
  - fetch 成功後才送出 `Retrieving ...`

這裡刻意不做更豐富的 payload，例如：

- JSON string
- timestamp
- event type enum
- router snapshot

因為這些都不是 Chapter 05 這一輪要表達的重點。

## Input Port Responsibilities

`RouterNetworkInputPort` 在 Chapter 05 的責任會變成：

1. 透過 `RouterNetworkOutputPort` 取得 router
2. 執行 `NetworkOperation`
3. 保存更新後 router
4. 透過 `NotifyEventOutputPort` 發 event
5. 回傳 router

方法邊界建議：

- `AddNetworkToRouter(...)`
  - `fetchRouter`
  - `createNetwork`
  - `persistRouter`
  - `sendAddingEvent`
- `GetRouter(...)`
  - `fetchRouter`
  - `sendRetrievingEvent`

目前先維持 notification 為 best-effort flow。也就是：

- notification adapter 會回 `error`
- use case 不讓 notification failure 影響主 flow

## Adapter Boundaries

### `routercli`

`routercli` 繼續保持獨立，不納入 Chapter 05 notification 主線。

原因：

- 它是早期章節的基線
- Chapter 05 的主線 read path 已改由 `RouterNetworkUseCase.GetRouter(...)` 承擔
- 目前先不切 CLI wiring，避免這一章同時動到過多入口
- 後續章節可以再收斂，甚至移除 `routercli`

### `networkcli`

`networkcli` 仍然是 `RouterNetwork` 的 CLI 入口，但 Chapter 05 的 notification 不以 CLI 為重點。

CLI flow 可以先維持：

- input adapter: stdin
- output adapter: file
- 不啟動 notification adapter

### `networkrest`

`networkrest` 是 Chapter 05 的主入口。

這條線會表達：

- input adapter: REST
- persistence output adapter: sqlite
- notification output adapter: 預設 Kafka adapter
- WebSocket server: 啟動並對外廣播 event
- `main.go` 可在 Kafka 與 direct WebSocket adapter 之間切換，但預設走 Kafka

## Kafka Direction

Go 版這一輪會直接把 Kafka 補回 Chapter 05 主線。

目標不是做一套很重的 event platform，而是補出書中真正想表達的結構：

- `NotifyEventKafkaAdapter` 實作 `NotifyEventOutputPort`
- adapter 內同時持有 producer 與 consumer
- `SendEvent(...)` 先把 event string 送進 Kafka topic
- 再由 consumer 讀回 event
- 最後轉送給 `input/websocket.NotifyEventWebSocketAdapter` 做 `Broadcast(...)`

這樣保留了書中的主味道：

- notification 的主線是 Kafka
- WebSocket 是對外 delivery channel
- use case 不直接知道任何 messaging transport

Go 版不照搬的地方只有：

- 不保留 `GetEvent()` 在 application port
- 由 Go composition root 決定要注入 Kafka 版還是 direct WebSocket 版

## WebSocket Direction

這一輪仍依照書中的行為取向，讓 WebSocket 扮演「收到 event 後主動 broadcast」的角色。

也就是：

- 不是 client 主動來拉最後一個 event
- 而是 application 有 event 時，notification flow 會把字串送到 WebSocket server
- WebSocket server 再 broadcast 給所有已連線 client

Go 版會保留這個責任切分：

- `input/websocket.NotifyEventWebSocketAdapter`
  - 管理 WebSocket server
  - 管理 client connections
  - 對所有連線做 `Broadcast(...)`
- `output/websocket.NotifyEventWebSocketAdapter`
  - 直接實作 `NotifyEventOutputPort`
  - `SendEvent(...)` 內部委派給 input websocket adapter 的 `Broadcast(...)`
- `output/kafka.NotifyEventKafkaAdapter`
  - 直接實作 `NotifyEventOutputPort`
  - `SendEvent(...)` 內部負責 Kafka publish / consume，再委派給 input websocket adapter 的 `Broadcast(...)`

direct WebSocket 版本保留為 fallback，不是 Chapter 05 的預設主線。

## Docker Compose

這一輪會補 repo root 的 `docker-compose.yml`。

目標只放最小必要 infra：

- `kafka`
- `kafka-ui`

限制也刻意很清楚：

- Kafka 採 KRaft mode
- 不引入 Zookeeper
- 不先加 schema registry、connect、redpanda console 之類額外元件

理由：

- Chapter 05 的重點是 notification architecture，不是 Kafka 維運教學
- repo root 的 compose 最直覺，`web/` 與 `topologyinventory/` 都能共用
- 使用者只需要 `docker compose up` 就能看到 broker 與 UI

## Go 版刻意差異

雖然這次以貼書為主，但仍保留幾個 Go 版刻意差異：

- 保留雙入口
  - `networkcli`
  - `networkrest`
- `routercli` 繼續獨立存在
- persistence output port 繼續使用 Go 的 `error` 風格
- `RouterNetworkInputPort` 仍 persist 更新後的 router，不回退到 Java sample 那個較奇怪的 persist 舊 router 行為

這些差異不影響 Chapter 05 要表達的主題。

## 實作順序

建議順序：

1. 完成 `NotifyEventOutputPort` 與 `RouterNetworkUseCase` / `RouterNetworkInputPort` 邊界收斂
2. 保留 direct WebSocket output adapter 當 fallback
3. 新增 `output/kafka.NotifyEventKafkaAdapter`
4. 補 Kafka producer / consumer / websocket forward flow
5. 在 repo root 新增 `docker-compose.yml` 與 Kafka UI
6. 調整 `networkrest` 預設注入 Kafka adapter
7. 補 REST/WebSocket/Kafka 驗證與文件同步
8. 視需要補 `web/` demo pages 的 Kafka 使用說明

## Test Strategy

至少覆蓋：

- `AddNetworkToRouter(...)` persist 成功後才會送出 `Adding ...`
- `GetRouter(...)` fetch 成功後才會送出 `Retrieving ...`
- create/persist/fetch 失敗時，不會提早送出 misleading event
- notification adapter failure 的行為要在測試裡固定
- Kafka adapter 能成功 publish event
- Kafka consumer 能把 event 轉送到 WebSocket broadcast
- REST flow 成功新增 network 後，WebSocket client 可收到訊息
- `web/events.html` 可收到 event
- `web/add.html` 與 `web/get.html` 可成功打 REST endpoints
- `routercli` 不受 Chapter 05 notification 變更影響

## Open Decisions

這輪刻意先不定：

- Kafka topic name
- `networkrest` 要用 env 還是常數切換 fallback adapter
- 是否把 `SendEvent` 後續收斂成更 typed 的 event model

## 成功標準

Chapter 05 完成時，應該看到：

- `RouterNetworkUseCase` 同時有 `AddNetworkToRouter(...)` 與 `GetRouter(...)`
- `RouterNetworkInputPort` 同時依賴 persistence 與 notification 兩條 output ports
- `NotifyEventOutputPort` 在 Go 版只暴露 `SendEvent(event string) error`
- event string 內容與書一致
- repo root 已有 `docker-compose.yml` 可啟動 Kafka 與 Kafka UI
- `networkrest` 預設透過 Kafka flow 在成功操作後把 event 廣播到 WebSocket clients
- `web/` 已有可直接驗證 Chapter 05 flow 的頁面
- `routercli` 仍維持獨立，並在文件中明確標為早期章節基線
