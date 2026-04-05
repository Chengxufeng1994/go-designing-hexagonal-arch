# Chapter 06 Domain Hexagon Design

## 目標

Chapter 06 的 Go 版要開始把系統從 Chapter 05 的 application / adapters 主線，重新拉回 `Domain Hexagon`。

這一章的重點不是新增 endpoint，也不是新增 persistence adapter，而是重構 `topologyinventory/internal/domain`，讓它更接近書中 Chapter 06 的 domain hierarchy 與語言。

## 這次的核心方向

這一輪設計已固定幾個重要決議：

- 以書中的 domain intent 為主，但只搬有語意價值的概念
- 直接重構既有 model，不保留舊 hierarchy 長期過渡
- 實作時允許短期兩段式切換，同一輪完成 call sites 遷移後刪除舊型別
- `Equipment` 會存在，而且是共同設備抽象
- `Equipment` 會承擔共同 identity，命名直接收成書中的 `ID`
- `Router` 會變成 abstract entity
- `CoreRouter` / `EdgeRouter` 會變成獨立 concrete entities
- `Switch` 也屬於 equipment family
- `Network` 在 Chapter 06 仍維持 value object
- `Event` 不納入 Chapter 06 新的 domain core
- `service` 會一起重組成 `Router / Switch / Network` 三條主線
- `RouterType` 仍保留，但不再是主要建模手段
- application boundary 會對齊新的 domain 語言
- framework adapters 只做必要相容調整，不主動重寫 Chapter 05 wiring

## Domain Hierarchy

Chapter 06 的 Go 版 domain hierarchy 預計收成：

```text
Equipment
├── Router (abstract)
│   ├── CoreRouter
│   └── EdgeRouter
└── Switch
```

`Network` 不進 entity hierarchy，仍維持 value object。

`Event` 不屬於這次新的 core hierarchy，保留在 Chapter 05 的 messaging 脈絡，不作為 Chapter 06 domain redesign 的中心。

## Abstract Entity Strategy

Go 版不使用 interface 直接模擬 Java abstract entity。

原因：

- interface 在 Go 裡比較適合描述能力，不適合承載共享資料
- Chapter 06 這一輪要的是有價值的抽象，不是純命名對齊
- 如果只用 interface，`RouterID`、設備共通狀態等欄位最後還是會散在各 concrete entities 上

所以這次固定採用：

- `Equipment` 用小型 base struct
- abstract `Router` 也用小型 base struct
- `CoreRouter` / `EdgeRouter` / `Switch` 透過 composition / embedding 取得共通狀態與行為

## Equipment 原則

`Equipment` 不做成很胖的父類。

它只承載真正共通而且穩定的設備語意，不為了抽象而上提欄位。

也就是：

- 小而真
- 只放 router / switch 真的共享的狀態或行為
- 不預設把所有共通資料都往上搬

## Router Strategy

`Router` 會從目前單一 concrete entity 重構成 abstract entity。

理由：

- 書中的 Chapter 06 明確引入 abstract `Router`
- `CoreRouter` / `EdgeRouter` 不應該只剩 `RouterType` 這種 tag
- 如果兩種 router 未來有不同 rules / capabilities / specifications，型別本身就應該承載那些差異

這代表目前以 `RouterType` 區分 router 的方式，會逐步讓位給真正的 concrete entities：

- `CoreRouter`
- `EdgeRouter`

`RouterType` 仍保留，但它不再是主要區分手段，而是補充分類資訊與 mapping discriminator。

另外，`CoreRouter` / `EdgeRouter` 的 constructor 需要直接保證型別一致性：

- `NewCoreRouter(...)` 只能建立 `CORE`
- `NewEdgeRouter(...)` 只能建立 `EDGE`

不允許呼叫端自由組出 concrete entity 與 `RouterType` 不一致的狀態。

## Switch Strategy

`Switch` 會被納入 `Equipment` family。

原因：

- 這樣整個設備語言才完整
- 否則 `Equipment` 只覆蓋 router family，抽象價值太弱
- 書中的 Chapter 06 本來也明確把 switch entity 拉進 domain hexagon 的主線

這一章不再往下引入 switch subtype hierarchy。

也就是：

- `Switch` 維持單一 entity
- `SwitchType` value object 保留
- 不額外拆出 concrete switch subtypes

## Network Strategy

`Network` 在 Chapter 06 仍維持 value object。

這是刻意決議。

原因：

- 書中的語意更接近 VO
- 目前的 Go 版也已經把 `Network` 建模成 VO
- 若在這一章把它升成 entity，會讓 domain hierarchy 膨脹，且偏離本章重點

## Event Strategy

`Event` 不納入 Chapter 06 新的 domain core。

原因：

- `Event` 是 Chapter 05 messaging / notification flow 帶進來的 domain artifact
- Chapter 06 的主線應該聚焦 topology inventory
- 若把 `Event` 也放進新的 hierarchy，會混入不同 problem domain

這不代表馬上刪除 `Event` 程式碼，而是這次 domain redesign 不以它為中心。

## Domain Services

Chapter 06 不只重構 entities / specifications，也會一起重構 services。

這一輪固定改成：

- `Router service`
- `Switch service`
- `Network service`

而且這些 service 只承載純 domain 規則，不承擔 application orchestration。

也就是不保留目前偏前幾章功能導向的語言，例如：

- `NetworkOperation`
- `RouterSearch`
- `EventSearch`

其中：

- `EventSearch` 不屬於新的 core domain 主線
- `NetworkOperation` / `RouterSearch` 需要重新評估是否映射到新的 domain service 角色

同時，specification framework 會保留，避免為了對齊 Chapter 06 而做純粹 rename storm。

也就是：

- 共通規則維持 generic specification
- 只有真正屬於 `CoreRouter` / `EdgeRouter` 差異的規則，才拆成專屬 spec

## Scope

### In Scope

- 重構 `internal/domain/entity`
- 重構 `internal/domain/specification`
- 重構 `internal/domain/service`
- 重構 `internal/application` 讓 boundary 對齊新的 domain 語言
- 補 Chapter 06 domain tests
- 調整受 domain redesign 影響的必要 adapter mapping

### Not In Scope

- 新增新的 REST endpoint
- 新增新的 Kafka / WebSocket 能力
- 新增新的 persistence adapter
- 主動重寫 Kafka / REST / SQLite / WebSocket wiring
- 重塑 file / sqlite persistence schema
- 拆成多個 Go modules
- 重做 Chapter 05 messaging flow

## 對 Go 版的刻意差異

雖然這章要貼書，但仍保留幾個 Go 版刻意差異：

- 不做 Java JPMS module 對應物
- 不用 interface 模擬 abstract entity
- 以 composition / embedding 取代 Java 式 inheritance

## 實作順序

建議順序：

1. 先建立 `Equipment` 與 abstract `Router`
2. 引入 `CoreRouter` / `EdgeRouter`
3. 調整 `Switch` 進入 equipment family
4. 保持 `Network` 為 VO
5. 重新整理 specifications
6. 重新整理 domain services
7. 補 domain tests
8. 修正 application boundary 與必要 adapter mapping

## 測試策略

至少覆蓋三層：

1. domain unit tests
2. application boundary tests
3. Chapter 05 regression tests

測試內容至少覆蓋：

- `Equipment` 共通語意
- abstract `Router` 的共享行為
- `CoreRouter` 與 `EdgeRouter` 的差異規則
- `Switch` 與 equipment family 的關係
- `Network` 仍維持 VO 語意
- 新的 router / switch / network domain services
- Chapter 05 既有主線在 domain 重構後仍可通過

其中 Chapter 05 regression 要特別確認：

- REST add/get 主線仍成立
- sqlite / file adapter mapping 仍可重建正確 hierarchy
- Kafka / WebSocket notification flow 不因新的 application boundary 而被破壞

## Persistence Strategy

Chapter 06 這輪不主動重塑 storage schema。

也就是：

- `inventory.sql` 盡量維持現狀
- file seed 結構盡量維持現狀
- 新 hierarchy 主要由 adapter mapping 層重建

這樣可以把複雜度留在 mapping，而不是把 domain refactor 與 schema redesign 綁在一起。

## Delivery Slicing

實作順序固定為：

1. hierarchy / identity
2. specifications / services
3. application boundary
4. adapter mapping
5. regression pass

這個順序是刻意的。

原因：

- 先把最不穩定的 domain shape 定住
- 再往外推到 application
- 最後才碰 adapter mapping 與全線回歸

## 成功標準

Chapter 06 完成時，應該看到：

- `internal/domain` 的語言更接近 topology inventory domain
- `Equipment` / abstract `Router` / `CoreRouter` / `EdgeRouter` / `Switch` hierarchy 成形
- `Network` 仍為 VO
- `Event` 不再佔據新的 domain core 設計焦點
- domain services 依 `Router / Switch / Network` 重組
- 既有測試與 Chapter 05 主線仍成立
