# Chapter 06 Consistency Check

## 目的

這份文件用來比對目前 Go 版 `topologyinventory/internal/domain` 與書中 Chapter 06 Domain Hexagon 的一致程度。

這裡只檢查 domain 主線，不延伸到 Chapter 07 application hexagon。

## 已對齊

- `Equipment -> Router -> CoreRouter / EdgeRouter -> Switch` hierarchy 已建立
- `Equipment` 已承載共同欄位：
  - `ID`
  - `Vendor`
  - `Model`
  - `IP`
  - `Location`
- `RouterType` 仍保留
- `CoreRouter` / `EdgeRouter` constructor 已固定對應 router type
- `Network` 維持 value object
- Chapter 06 specification framework 已建立：
  - `Specification`
  - `AbstractSpecification`
  - `BaseAbstractSpecification`
  - `AndSpecification`
- 已補齊的主要 specs：
  - `CIDR`
  - `NetworkAmount`
  - `NetworkAvailability`
  - `RouterType`
  - `SameCountry`
  - `SameIP`
  - `EmptyNetwork`
  - `EmptyRouter`
  - `EmptySwitch`
- `CoreRouter` / `EdgeRouter` entity methods 已開始直接使用 specification
- `RouterService`
  - `FilterAndRetrieveRouters(...)`
  - `FindRouterByID(...)`
- `SwitchService`
  - `FilterAndRetrieveSwitches(...)`
  - `FindSwitchByID(...)`
- `NetworkService` 已收成 package-level function，和另外兩個 service 的形狀一致

## 刻意差異

- `RouterService` 沒有直接做成書中的 `Predicate<Equipment>` 版本
  - Go 版目前保留 `Predicate[Router]`
  - 原因是現有 predicate 像 `GetRouterTypePredicate(...)` 是 router-specific
  - Go 沒有 Java 那種函式型別協變，硬改成 `Predicate[Equipment]` 會讓現有型別不自然

- `specification` package 目前使用 reflection accessor 讀取 domain state
  - 這是為了避免 `entity -> specification` 與 `specification -> entity` 的 package cycle
  - 這是 Go 版特有做法，不是書中的 Java 實作外形

- `Equipment` / `Router` / `Switch` 的 predicate 目前是 package-level function
  - 語意上接近書中的 static predicate
  - 寫法上是 Go 版本地化調整

## 尚未完全對齊

- `NetworkService` 仍保留 Chapter 05 遺留假設
  - 目前沒有顯式 `switchID`
  - 仍透過 `primarySwitch(...)` 選一個 switch
  - 這表示 add-network flow 還沒有完全長成後續章節會需要的型狀

- `Event` 相關 artifact 仍留在 domain 區
  - `entity/event.go`
  - `service/event_search.go`
  - 這和 Chapter 06 設計決議一致：
    - 不以 `Event` 作為這一章 domain redesign 的中心
  - 但就 repo 形狀來說，它們仍然存在於 domain tree

- `Switch` 與 `Router` 仍保留少量 Chapter 05 相容思維
  - 雖然主幹結構已改對
  - 但部分 method naming 與使用情境仍混有前面章節的 use-case 導向痕跡

## 判斷

如果只看 Chapter 06 的 domain 主軸，目前 Go 版大致已經對齊到：

- hierarchy
- core value objects
- specifications
- domain services
- equipment family language

整體對齊度可估為約 `80-85%`。

目前最大的未對齊點不是 hierarchy，而是：

- `NetworkService` 還留著單一 switch 的過渡假設
- `Event` artifact 還留在 domain tree
- specification 為了 Go package 邊界做了刻意本地化調整

## 下一步建議

- Chapter 06 如果要先收尾，應優先接受目前的 `primarySwitch(...)` 為過渡設計，不急著在這章硬解
- Chapter 07 再處理：
  - `switchID` 進入 application boundary
  - network flow 不再猜測 target switch
- `Event` 這條線先維持不動，不要讓 Chapter 06 和 Chapter 05 混在一起收尾
