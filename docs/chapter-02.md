# Chapter 02

## 概述

Chapter 02 的重點，從六角架構的邊界，轉向 domain hexagon 內部真正承載商業規則的物件。在 Java 書本版本中，這一章開始把 business behavior 拆進 entity、value object、service、policy 與 specification。

這個 Go 版本沿用同樣方向。Chapter 01 已經先建立 application 與 framework 的外部邊界，Chapter 02 則讓 domain 本身變得更有語意。

目前實作主要集中在：

- `topologyinventory/internal/domain/inventorycore/entity`
- `topologyinventory/internal/domain/valueobject`
- `topologyinventory/internal/domain/inventorycore/service`
- `topologyinventory/internal/domain/policy`
- `topologyinventory/internal/domain/inventorycore/specification`

## Java 對照 Go

下表整理 Packt Chapter 02 Java repository 中主要 class，對應到目前 Go 專案中的檔案位置。

| Java repo class | Go file | 說明 |
| --- | --- | --- |
| `domain.entity.Router` | `topologyinventory/internal/domain/inventorycore/entity/router.go` | 責任切分大致一致 |
| `domain.entity.Switch` | `topologyinventory/internal/domain/inventorycore/entity/switch.go` | 責任切分大致一致 |
| `domain.entity.Event` | `topologyinventory/internal/domain/inventorycore/entity/event.go` | parse 入口保留在 entity，實際 parser 放在 policy |
| `domain.vo.RouterType` | `topologyinventory/internal/domain/valueobject/router_type.go` | typed string |
| `domain.vo.SwitchType` | `topologyinventory/internal/domain/valueobject/switch_type.go` | typed string |
| `domain.vo.Protocol` | `topologyinventory/internal/domain/valueobject/protocol.go` | typed string，並做 parser 輸入正規化 |
| `domain.vo.IP` | `topologyinventory/internal/domain/valueobject/ip.go` | 結構與 Java 版接近 |
| `domain.vo.Network` | `topologyinventory/internal/domain/valueobject/network.go` | 結構與 Java 版接近 |
| `domain.vo.Activity` | `topologyinventory/internal/domain/valueobject/activity.go` | 結構與 Java 版接近 |
| `domain.vo.EventId` | `topologyinventory/internal/domain/valueobject/event_id.go` | 改成 string-backed value object，方向和 Java 一致 |
| `domain.vo.ParsePolicyType` | `topologyinventory/internal/domain/valueobject/parse_policy_type.go` | Go 版使用 typed string |
| `domain.service.RouterSearch` | `topologyinventory/internal/domain/inventorycore/service/router_search.go` | 以 predicate 做 router 篩選 |
| `domain.service.EventSearch` | `topologyinventory/internal/domain/inventorycore/service/event_search.go` | 服務責任與 Java 版接近 |
| `domain.service.NetworkOperation` | `topologyinventory/internal/domain/inventorycore/service/network_operation.go` | 服務責任接近，但修正了 CIDR 判斷 |
| `domain.policy.EventParser` | `topologyinventory/internal/domain/policy/event_parser.go` | 介面與共用 parser metadata |
| `domain.policy.RegexEventParser` | `topologyinventory/internal/domain/policy/regex_event_parser.go` | 對齊目前 `testdata/event` 與 `testdata/events.txt` 格式 |
| `domain.policy.SplitEventParser` | `topologyinventory/internal/domain/policy/split_event_parser.go` | 對齊目前 `testdata/event` 與 `testdata/events.txt` 格式 |
| `domain.specification.Specification` | `topologyinventory/internal/domain/inventorycore/specification/specification.go` | generic Go interface |
| `domain.specification.AbstractSpecification` | `topologyinventory/internal/domain/inventorycore/specification/abstract_specification.go` | 提供共用 `And(...)` 行為 |
| `domain.specification.AndSpecification` | `topologyinventory/internal/domain/inventorycore/specification/and_specification.go` | 明確的組合式 specification |
| `domain.specification.CIDRSpecification` | `topologyinventory/internal/domain/inventorycore/specification/cidr_specification.go` | 相同職責 |
| `domain.specification.NetworkAmountSpecification` | `topologyinventory/internal/domain/inventorycore/specification/network_amount_specification.go` | 相同職責 |
| `domain.specification.NetworkAvailabilitySpecification` | `topologyinventory/internal/domain/inventorycore/specification/network_availability_specification.go` | 相同職責 |
| `domain.specification.RouterTypeSpecification` | `topologyinventory/internal/domain/inventorycore/specification/router_type_specification.go` | 相同職責 |

目前明確存在的差異：

- `RouterID` 與 `SwitchID` 在 Go 版仍然是 UUID-backed
- event parser 已改成配合目前 `topologyinventory/testdata` 下的 log 樣本
- parser 為了避開 Go 的 import cycle，會先回 intermediate parsed fields，再由 entity 組成 `Event`

## 技術需求

在 Go 版本中，Chapter 02 的技術需求大致是：

- 保留 Chapter 01 已建立的 hexagonal boundaries
- 將商業規則收回 domain，不放在 adapter 裡零散處理
- 用 entity 與 value object 取代大量匿名 primitive
- 為跨多個 domain object 的行為建立 domain service
- 使用 policy 與 specification 來承載 business rule 選擇與驗證
- 先為後續 aggregate 做準備，但不過早引入 aggregate ceremony

具體來說，這一章在 Go 專案裡新增或強化了：

- 更完整的 `Router`、`Switch`、`Event`
- 更明確的 `IP`、`Network`、`Activity`、`Protocol`、`EventID`
- `RouterSearch`、`EventSearch`、`NetworkOperation`
- `RegexEventParser`、`SplitEventParser`
- `CIDRSpecification`、`NetworkAvailabilitySpecification` 等 rule objects

## 回看軟體架構

Chapter 01 先建立了外部形狀：

- `application` 放 use case interface 與 input port implementation
- `framework/adapters` 放 input/output adapters
- `domain` 放核心商業概念

Chapter 02 並沒有改掉這個結構，而是把 domain 中心變厚。

也就是說，這一章的架構重點不是再加新的 adapter，而是：

- adapter 繼續往內依賴
- application 繼續負責 orchestration
- domain 本身開始承擔更多真正的 business meaning 與 business rules

在目前的 Go 專案裡，這個變化已經很明顯：

- domain 不再只是 string 與 helper function
- domain 內開始出現命名清楚的型別
- parser policy、specification、service 都有自己的位置

## 用 Entity 建模問題領域

### Router

`Router` 仍然是核心 entity。

- 檔案：`topologyinventory/internal/domain/inventorycore/entity/router.go`
- 身分：`RouterID`
- 類型：`RouterType`
- 關聯交換器：`NetworkSwitch`

目前 `Router` 內的主要行為有：

- `IsCore()`
- `IsEdge()`
- `CreateNetwork(...)`
- `AddNetworkToSwitch(...)`
- `RetrieveNetworks()`

這個 Go 版本刻意讓 `Router` 保持小而清楚。屬於 router 自己的行為放在 entity，跨多個物件的規則則往 service 移。

### Switch

`Switch` 是 Chapter 02 很明顯的新 entity。

- 檔案：`topologyinventory/internal/domain/inventorycore/entity/switch.go`
- 欄位：
  - `SwitchType`
  - `SwitchID`
  - `[]Network`
  - `IP`

`Switch.AddNetwork(network, router)` 保留了 Java 範例的風格：不是直接改目前 slice，而是基於 router 的 networks 建立新的 `Switch` 值。

另外，constructor 與 getter 也會處理 slice copy，避免把內部可變 slice 狀態直接暴露出去。

### Event

`Event` 是和 parser/policy 線最直接相關的 entity。

- 檔案：`topologyinventory/internal/domain/inventorycore/entity/event.go`
- 欄位：
  - `Timestamp`
  - `EventID`
  - `Protocol`
  - `Activity`

目前主要行為：

- `ParseEvent(unparsedEvent, policyType)`
- `Compare(other Event) int`
- `Equal(other Event) bool`

目前 parse 入口放在 entity，是為了盡量保留和 Java 設計相近的閱讀方式；而實際 parsing strategy 則放在 `policy` package，避免 Go 的 import cycle。

## 用 Value Object 增加描述力

Chapter 02 最重要的價值之一，就是讓 domain 不再只用 primitive 說話。現在 Go 版中已有這些 value objects 或 typed values：

- `RouterType`
- `SwitchType`
- `Protocol`
- `IP`
- `Network`
- `Activity`
- `EventID`
- `ParsePolicyType`

### RouterType

- 檔案：`topologyinventory/internal/domain/valueobject/router_type.go`
- 以 typed string 表示
- constructor 會限制合法值

### SwitchType

- 檔案：`topologyinventory/internal/domain/valueobject/switch_type.go`
- 以 typed string 表示
- 目前只允許章節中會用到的 switch 類型

### Protocol

- 檔案：`topologyinventory/internal/domain/valueobject/protocol.go`
- 以 typed string 表示
- domain 內標準值是 `IPv4`、`IPv6`
- parser 輸入時會接受 `IP` / `IPV4`、`IP6` / `IPV6`

### IP

- 檔案：`topologyinventory/internal/domain/valueobject/ip.go`
- 欄位：
  - `address`
  - 自動推導出的 `protocol`

這裡沿用 Java 範例的精神：

- 空 address 不合法
- 較短字串視為 IPv4
- 較長字串視為 IPv6

### Network

- 檔案：`topologyinventory/internal/domain/valueobject/network.go`
- 欄位：
  - `address`
  - `name`
  - `cidr`

目前驗證規則：

- CIDR 必須介於 `1` 到 `32`

`name` 目前不做驗證，這是照你先前確認的方向。

### Activity

- 檔案：`topologyinventory/internal/domain/valueobject/activity.go`
- 欄位：
  - `srcHost`
  - `dstHost`

這讓 event model 不再只是一串字串，而是具體的 host-to-host domain concept。

### EventID

- 檔案：`topologyinventory/internal/domain/valueobject/event_id.go`

`EventID` 現在是 string-backed value object，而不是 UUID。這點反而比之前更接近 Chapter 02 Java repo，因為 Java 裡的 `EventId` 本來就是 wrapped string。

### 這一章的 ID 策略

目前專案裡有兩種 identity 風格：

- `RouterID` 與 `SwitchID` 是 UUID-backed
- `EventID` 是 string-backed

這是部分對齊 Java、部分保留 Go 專案決策的結果：

- `EventID` 現在已經和 Java 版方向一致
- `RouterID`、`SwitchID` 則仍維持 UUID-backed

## 用 Aggregate 維持一致性

這個主題雖然出現在 Chapter 02 目錄裡，但目前 Go 版還沒有正式引入 explicit aggregate。

現在的狀態是：

- `Router` 與 `Switch` 已存在
- `Router` 目前實際扮演 network 相關規則的協調中心
- 尚未建立明確 aggregate root type

這是刻意的停點，不是漏做。因為目前模型還在 chapter 2 的中段，如果太早把 aggregate 抽出來，會讓程式變得更重，但不一定更清楚。

不過一致性思維其實已經開始出現：

- network creation 需要先通過多個 specification
- switch 內的 networks 不是任意外部都能直接改
- service 已經先替 domain 做多條 business rule 驗證

## 使用 Domain Services

Chapter 02 開始把某些不適合放在單一 entity 內的行為，搬進 domain service。

### RouterSearch

- 檔案：`topologyinventory/internal/domain/inventorycore/service/router_search.go`

責任：

- 根據 router predicate，從一組 routers 裡找出符合條件的項目

這個 service 延續 Chapter 01 的 router view use case，同時避免把跨多物件的篩選邏輯塞回 adapter。

### EventSearch

- 檔案：`topologyinventory/internal/domain/inventorycore/service/event_search.go`

責任：

- 將一組未解析的 event 字串轉成 `[]Event`

這和 Java 版的責任很接近：

- iterate `[]string`
- 呼叫 `entity.ParseEvent(...)`
- 回傳 parsed domain events

### NetworkOperation

- 檔案：`topologyinventory/internal/domain/inventorycore/service/network_operation.go`

責任：

- 在通過所有 business rules 後，替 router 建立新的 network

目前這個 service 會使用 specification 來決定是否允許建立：

- `CIDRSpecification`
- `NetworkAvailabilitySpecification`
- `NetworkAmountSpecification`
- `RouterTypeSpecification`

目前回傳的錯誤包含：

- `ErrAddressAlreadyExists`
- 包裝後的 `ErrInvalidCIDR`

有一點需要特別註明：Java sample 裡的 CIDR 判斷看起來是反的：

- `if(cidrSpec.isSatisfiedBy(network.cidr())) throw ...`

Go 版這裡採用的是可運作的邏輯：

- `!cidrSpec.IsSatisfiedBy(network.Cidr)` 才視為錯誤

## 用 Policy 與 Specification 處理商業規則

這是 Chapter 02 後半段最關鍵的設計主題。

### Policy

`policy` package 目前承載 event parsing strategies：

- `EventParser`
- `RegexEventParser`
- `SplitEventParser`

對應檔案：

- `topologyinventory/internal/domain/policy/event_parser.go`
- `topologyinventory/internal/domain/policy/regex_event_parser.go`
- `topologyinventory/internal/domain/policy/split_event_parser.go`

#### 為什麼這裡是 Policy

因為 domain 需要 parse event 的能力，但 parse 方式不是唯一固定的，而是根據 policy 選擇：

- `REGEX`
- `SPLIT`

也就是：

- entity 保留 parse 入口
- policy 實作不同 parsing strategy

#### 目前 event format

目前 parser 已對齊到：

- `topologyinventory/testdata/events.txt`
- `topologyinventory/testdata/event/valid.txt`

範例：

```text
00:44:06.906367 IP6 casanova.58183 > menuvivofibra.br.domain: 64865+ PTR? 1.0.0.224.in-addr.arpa. (40)
```

目前欄位對應：

- timestamp: `00:44:06.906367`
- protocol: `IP6`
- source host: `casanova.58183`
- destination host: `menuvivofibra.br.domain`
- event id: `64865+`

這裡和 Java sample 有刻意差異。Chapter 02 的 Java repo 展示的是比較簡化的 token layout：

- timestamp
- event id
- protocol
- source
- separator
- destination

而目前 Go 版是為了配合本地 `testdata` 中的 log 樣本。

### Specification

`specification` package 目前承載 `NetworkOperation` 需要的 formal business rules。

對應檔案：

- `topologyinventory/internal/domain/inventorycore/specification/specification.go`
- `topologyinventory/internal/domain/inventorycore/specification/abstract_specification.go`
- `topologyinventory/internal/domain/inventorycore/specification/and_specification.go`
- `topologyinventory/internal/domain/inventorycore/specification/cidr_specification.go`
- `topologyinventory/internal/domain/inventorycore/specification/network_amount_specification.go`
- `topologyinventory/internal/domain/inventorycore/specification/network_availability_specification.go`
- `topologyinventory/internal/domain/inventorycore/specification/router_type_specification.go`

#### Specification Interface

Go 版目前的核心介面是：

- `IsSatisfiedBy(T) bool`
- `And(Specification[T]) Specification[T]`

`AbstractSpecification` 提供：

- 預設 `IsSatisfiedBy(...) == true`
- 可重用的 `And(...)` 組合行為

各個 concrete specification 則自己實作 `IsSatisfiedBy(...)`。

#### CIDRSpecification

檢查 CIDR 是否滿足這一章設定的最低條件。

#### NetworkAmountSpecification

檢查 router 是否還允許增加更多 networks。

#### NetworkAvailabilitySpecification

檢查欲建立的 network 是否已經存在於 router 上。

#### RouterTypeSpecification

檢查 router type 是否允許執行該操作。

#### AndSpecification

將兩個 specification 組合起來，要求兩者都成立。

目前直接在 `NetworkOperation` 中使用：

- `amountSpec.And(routerTypeSpec).IsSatisfiedBy(router)`

## 和 Java Repository 的一致性確認

在對照 Chapter 02 Java repository 之後，目前可以確認這些部分在責任與設計意圖上是對齊的：

- `Router`、`Switch`、`Event` 這三個主要 entity
- `EventId` 作為 string-backed value object
- `IP`、`Network` 作為 richer value objects
- `EventSearch` 作為逐筆 parse 原始 event 的 domain service
- `Specification`、`AbstractSpecification` 與各個 network-related specification
- `NetworkOperation` 作為組合 specification 後再建立 network 的 service

目前刻意保留的 Go 差異有：

- `RouterID`、`SwitchID` 仍是 UUID-backed
- event parser 使用的是 `testdata` 中的 log 格式，而不是 Java sample 的簡化格式
- `NetworkOperation` 的 CIDR 判斷採用邏輯一致的版本，而不是照 Java sample 原樣搬過來

## 已完成 / 待完成

### 已完成

- `Router`、`Switch`、`Event` 三個 entities 已建立
- `IP`、`Network`、`Activity`、`Protocol`、`EventID`、`RouterType`、`SwitchType`、`ParsePolicyType` 已建立為 value object 或 typed value
- `RouterSearch`、`EventSearch`、`NetworkOperation` 已建立為 domain service
- `EventParser`、`RegexEventParser`、`SplitEventParser` 已建立為 domain policy
- `Specification`、`AbstractSpecification`、`AndSpecification`、`CIDRSpecification`、`NetworkAmountSpecification`、`NetworkAvailabilitySpecification`、`RouterTypeSpecification` 已完成
- `testdata/events.txt`、`testdata/routers.txt`、`testdata/event/valid.txt`、`testdata/event/invalid.txt` 已建立
- Chapter 02 目前的 service、policy、specification 都已有測試覆蓋

### 待完成

- 尚未正式建立 explicit aggregate
- router 與 switch 的一致性規則尚未抽成 dedicated aggregate root
- parser 目前只對齊本地 testdata，尚未同時兼容 Java sample format 與本地 log format
- Chapter 02 文件目前仍沒有 sequence diagram 或 object interaction diagram
- event 這條 domain model 尚未從 application / adapter 端一路串接成完整 use case

## 測試資料

目前 Chapter 02 相關測試資料有：

- `topologyinventory/testdata/events.txt`
- `topologyinventory/testdata/routers.txt`
- `topologyinventory/testdata/event/valid.txt`
- `topologyinventory/testdata/event/invalid.txt`

用途包括：

- parser 測試
- service 測試
- 未來 file-based adapter 測試

目前 `policy` 測試已改成直接讀 `testdata/event`。

## 總結

Chapter 02 是這個 Go 專案從「只有分層」走向「有真正 domain model」的重要一步。

目前最主要的成果是：

- 更完整的 entities：`Router`、`Switch`、`Event`
- 更有語意的 value objects：`IP`、`Network`、`Activity`、`Protocol`、`EventID`
- domain services：`RouterSearch`、`EventSearch`、`NetworkOperation`
- parser policies：`RegexEventParser`、`SplitEventParser`
- 針對 network business rules 的 specifications

這一章真正重要的，不是檔案數量變多，而是商業規則終於開始有清楚而穩定的落點。

## 問題

這一章可以拿來回顧的問題包括：

1. 哪些 domain concept 值得用 value object，而不是 plain primitive？
2. 哪些行為應該放在 entity，哪些應該提升到 domain service？
3. parse strategy 選擇比較像 domain policy，還是比較像 infrastructure concern？
4. 哪些 business rules 更適合用 specification，而不是散在 `if` 判斷裡？
5. 目前 router / switch 模型何時會需要演進成 explicit aggregate？
6. 現在的 error types，是否已足夠清楚表達 business rule failure？

## 延伸閱讀

這一章之後很適合延伸的主題：

- Domain-Driven Design tactical patterns
- specification pattern 在 Go 中的取捨
- immutable 與 mutable entity 設計
- aggregate 設計與 transaction boundary
- parser policy 與 application service 的邊界

## 參考答案

根據目前這份 Go 實作，可以先得到這些實務答案：

1. `IP`、`Network`、`Activity`、`Protocol`、`RouterType`、`EventID` 都比 raw string 更適合用 named value object 表達。
2. `Router` 與 `Switch` 保留自身局部行為，`EventSearch` 與 `NetworkOperation` 則負責跨物件規則。
3. parse strategy selection 目前被視為 domain policy，因為 domain 本身決定一條原始 event 如何被轉成 domain event。
4. network validation rules 用 specification 表達，比塞在零散 `if` 中更容易測試與組合。
5. 現在還不一定需要 aggregate，但 router-centered network rules 已經開始顯示出 aggregate 的需求。
6. 目前 service layer 已開始引入明確 business errors，但未來仍可再細化。
