# Chapter 07 Application Hexagon Design

## 目標

Chapter 07 的 Go 版要把 Chapter 06 已完成的 domain hexagon 往上包成正式的 application hexagon。

這一章的重點不是新增新 adapter，也不是先擴 driver surface，而是重整：

- `internal/application/usecases`
- `internal/application/ports/input`
- `internal/application/ports/output`
- application tests

讓 Go 版更貼書中 Chapter 07 的 application contract。

## 核心方向

這一輪設計固定以下決議：

- 直接照書中的 Java application contract 重建
- 不保留 `RouterNetworkUseCase` / `RouterViewUseCase` 作為主線
- `notify_event` 不參與 Chapter 07 主線
- application layer 分成三組：
  - `RouterManagement`
  - `SwitchManagement`
  - `NetworkManagement`
- output 只先新增 / 收斂：
  - `RouterManagementOutputPort`
- 其他 output 暫時不主動重建
- framework adapters 要維持 compile-through
- 但 adapter 只做必要相容接線，不是這章主體

## 以書為準的 Application Contract

### RouterManagementUseCase

依書中 Java Chapter 07，Go 版對齊為：

- `CreateRouter(...)`
- `AddRouterToCoreRouter(...)`
- `RemoveRouterFromCoreRouter(...)`
- `RetrieveRouter(...)`
- `PersistRouter(...)`

### SwitchManagementUseCase

- `CreateSwitch(...)`
- `AddSwitchToEdgeRouter(...)`
- `RemoveSwitchFromEdgeRouter(...)`

### NetworkManagementUseCase

- `CreateNetwork(...)`
- `AddNetworkToSwitch(...)`
- `RemoveNetworkFromSwitch(...)`

## Input Ports

對應 input ports 固定為：

- `RouterManagementInputPort`
- `SwitchManagementInputPort`
- `NetworkManagementInputPort`

其中：

- `RouterManagementInputPort` 會依賴 `RouterManagementOutputPort`
- `SwitchManagementInputPort` 第一輪不接 output port
- `NetworkManagementInputPort` 第一輪不接 output port

這樣的切法直接對齊書的 Java 形狀。

## Output Ports

這一輪只先新增 / 收斂：

- `RouterManagementOutputPort`

責任固定為：

- `RetrieveRouter(ID)`
- `PersistRouter(Router)`

不在這一輪主動新增：

- `SwitchManagementOutputPort`
- `NetworkManagementOutputPort`

原因：

- 這符合書中的 Chapter 07 形狀
- 也能把 blast radius 控制在 application layer

## 舊 API 處理原則

這一輪不保留舊的 application 主線命名：

- `RouterNetworkUseCase`
- `RouterViewUseCase`
- `router_network_input_port.go`
- `router_view_input_port.go`

它們可以在第二段直接移除。

原則是：

- 不再讓前幾章的教學型 naming 繼續主導 application hexagon
- 新的 application language 要直接對齊書

## 實作策略

### 採兩段式，不一次硬切

這一輪固定採：

1. 第一段  
   - 新增新的 Chapter 07 use cases
   - 新增新的 input ports
   - 新增 `RouterManagementOutputPort`
   - 補新的 application tests
   - 先讓新 contract 自己變綠

2. 第二段  
   - 刪除舊 API
   - 修 adapter compile-through
   - 跑 regression

這樣可以避免單一大 diff 同時混入：

- 新 contract
- 舊 API 拔除
- adapter rewiring
- regression fixing

## Reuse 原則

雖然 contract 與 naming 照書，但 implementation 不從零重寫。

固定採：

- 儘量重用現有 application orchestration 核心
- 儘量重用現有 tests 與 test helper
- 用最小 diff 重新包裝到新的 management contracts 底下

不採：

- 為了「更像書」而重寫一遍 application implementation

## Router Retrieval / Persistence Strategy

這一輪 `RouterManagementUseCase` contract 直接對齊書。

所以：

- `RetrieveRouter(...)` 回傳 `entity.Router`
- `PersistRouter(...)` 回傳 `entity.Router`

不再讓 Chapter 05 的 `EdgeRouter` persistence shape 綁死 contract。

如果 adapter 或既有 flow 仍需要 `EdgeRouter`：

- 由第二段 compile-through 接線時明確 narrowing / casting
- 不在 contract 層繼續洩漏 Chapter 05 的具體型別

## Adapter Strategy

這章不主動重構 adapter surface。

固定原則：

- 先重整 `internal/application`
- adapter 只做 compile-through 所需最小調整
- 不新增新的 switch-driven REST/CLI entrypoints
- 不先解 `switchID` / `primarySwitch(...)` 問題

也就是：

- 這章主戰場在 application
- framework 層只做必要接線

## 測試策略

測試分兩層：

### 第一段：新 application contract tests

必須補：

- `RouterManagementUseCase` / `RouterManagementInputPort`
  - `CreateRouter`
  - `AddRouterToCoreRouter`
  - `RemoveRouterFromCoreRouter`
  - `RetrieveRouter`
  - `PersistRouter`

- `SwitchManagementUseCase` / `SwitchManagementInputPort`
  - `CreateSwitch`
  - `AddSwitchToEdgeRouter`
  - `RemoveSwitchFromEdgeRouter`

- `NetworkManagementUseCase` / `NetworkManagementInputPort`
  - `CreateNetwork`
  - `AddNetworkToSwitch`
  - `RemoveNetworkFromSwitch`

### 第二段：adapter compile-through regression

必須確認：

- REST adapter 仍可 compile-through
- stdin adapter 仍可 compile-through
- sqlite / file adapter interaction 仍成立
- Chapter 05 既有外部 flow 不因 application rename 而壞掉

## Failure Modes

### 1. RouterManagement contract 改成抽象 `Router`

風險：

- adapter 或 call site 仍假設 `EdgeRouter`
- 在第二段接線時出現 narrowing/casting 問題

對策：

- 第一段就補 `RetrieveRouter` / `PersistRouter` 的 application tests
- 第二段補 adapter regression

### 2. SwitchManagement / NetworkManagement 不接 output port

風險：

- 後續讀 code 的人誤以為這條線應該自帶 persistence

對策：

- 測試與命名明確表達這是純 application/domain orchestration
- persistence 留給 Chapter 07 第二段的 compile-through / higher-level flow

### 3. 新舊 API 短期共存

風險：

- 第一段只測舊 API，新的 contracts 實際有 bug

對策：

- 第一段先把新 tests 跑綠
- 第二段一開始就刪舊 API，不長期雙軌

## Not In Scope

- 新的 switch-driven REST/CLI entrypoints
- 重做 framework adapter surface naming
- 重塑 persistence schema
- 解掉 `primarySwitch(...)` / `switchID`
- 重構 `notify_event` 相關 Chapter 05 支線

## What Already Exists

可重用的既有 application 基礎：

- `router_network_input_port.go`
  - 既有 fetch / domain service / persist / notify orchestration
- `router_view_input_port.go`
  - 既有 retrieve / filter orchestration
- `router_network_input_port_test.go`
  - 既有 output port interaction 測試風格
- `router_view_input_port_test.go`
  - 既有 retrieve/filter 測試風格

可重用的 domain 基礎：

- `CoreRouter` / `EdgeRouter` / `Switch`
- Chapter 06 specifications
- `RouterService`
- `SwitchService`
- `CreateNewNetwork(...)`

## 實作順序

固定順序：

1. 新增 `RouterManagementUseCase`
2. 新增 `SwitchManagementUseCase`
3. 新增 `NetworkManagementUseCase`
4. 新增 `RouterManagementInputPort`
5. 新增 `SwitchManagementInputPort`
6. 新增 `NetworkManagementInputPort`
7. 新增 `RouterManagementOutputPort`
8. 補第一段新的 application tests
9. 第一段綠後，刪舊 API
10. 修 adapter compile-through
11. 跑 regression

## 總結

Chapter 07 的 Go 版不是在新增功能，而是在把 application layer 收成真正貼書的形狀。

這一輪的核心原則是：

- contract 對齊書
- implementation 重用現有 orchestration
- output 最小化
- adapter 最小跟隨
- 用兩段式避免大爆炸重構
