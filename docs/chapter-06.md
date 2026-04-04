# Chapter 06

## 標題

Building the Domain Hexagon

## 概述

Chapter 06 是這本書第二部分的起點。

如果 Chapter 05 的重點是讓 application 能透過 REST、Kafka、WebSocket 與外界溝通，那 Chapter 06 的重點剛好反過來，是把注意力收回系統核心，開始正式整理 **Domain Hexagon**。

也就是說，這一章真正新增的不是新的 input/output adapter，而是：

- 重新定義 problem domain
- 重新整理 domain package 結構
- 把 domain model 從前幾章的教學型範例，提升成一個可作為整個系統基礎的核心 hexagon

Java 版這一章明確提到的主題包括：

- Bootstrapping the Domain hexagon
- Understanding the problem domain
- Defining value objects
- Defining entities and specifications
- The Equipment and Router abstract entities
- The core router entity and its specifications
- Edge router entity and its specifications
- Switch entity and its specifications
- Defining domain services
- Router service
- Switch service
- Network service
- Testing the Domain hexagon

來源：
- O’Reilly 章節目錄：<https://www.oreilly.com/library/view/designing-hexagonal-architecture/9781801816489/B17571_06_Final_ASB_ePub.xhtml>
- Packt Chapter 06 頁面：<https://subscription.packtpub.com/book/programming/9781837635115/8/ch08lvl1sec50/chapter-6-building-the-domain-hexagon>
- 原始碼位置：<https://github.com/PacktPublishing/Designing-Hexagonal-Architecture-with-Java/tree/main/Chapter06>

## 這章真正新增的是什麼

Chapter 06 的核心不是功能，而是 **結構**。

相對於 Chapter 05，這章真正新增的是：

1. `domain` 變成主角  
前幾章是從 use case、ports、adapters 的角度看系統。Chapter 06 改成從 domain 自己的邊界出發。

2. Java 版開始建立更完整的 topology inventory domain  
不是只處理 `Router + Network` 這種最小路徑，而是開始引入更完整的設備與拓樸語意。

3. `Router` 不再只是單一 concrete entity  
書裡明確出現：
- `Equipment` abstract entity
- `Router` abstract entity
- `CoreRouter`
- `EdgeRouter`

4. specifications 會比前幾章更多，而且和不同 router 類型綁得更緊  
也就是 business rules 不再只是「network 能不能加進去」，而是開始和設備型態、能力、關聯性一起表達。

5. domain services 會被明確分類  
書裡直接點出：
- `Router service`
- `Switch service`
- `Network service`

6. Java module / package organization 開始進場  
Java 版會用 module 來強化 Domain Hexagon 的封裝。

## Java -> Go 對照清單

目前依據 Chapter 06 的章節結構與你現有 Go repo，可以整理成下面這張對照表。

| Chapter 06 Java 概念 | 目前 Go 對應 | 狀態 | 備註 |
| --- | --- | --- | --- |
| Domain hexagon module | [internal/domain](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain) | 已有雛形 | Go 沒有 JPMS，但 `internal/domain` 已在扮演 domain hexagon |
| Value objects | [valueobject](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject) | 已有 | 已有 `RouterID`、`SwitchID`、`IP`、`Network`、`RouterType`、`SwitchType` 等 |
| Entities | [entity](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/entity) | 部分對齊 | 目前主要是 `Router`、`Switch`、`Event`，還沒有 `Equipment` / `CoreRouter` / `EdgeRouter` 分層 |
| Specifications | [specification](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/specification) | 已有基礎 | 已有 `CIDR`、`network amount`、`router type` 等，但還不是 Chapter 06 那種完整 equipment/router family 結構 |
| Domain services | [service](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/service) | 已有基礎 | 已有 `NetworkOperation`、`RouterSearch`、`EventSearch`，但還未明確收斂成 router/switch/network 三條 service 主線 |
| Equipment abstract entity | 無 | 未對齊 | Go 目前沒有這個抽象基底 |
| Router abstract entity | 無 | 未對齊 | Go 目前 `Router` 是單一 concrete entity |
| Core router entity | 無 | 未對齊 | Chapter 06 之後可能需要新增 |
| Edge router entity | 目前只有 `RouterType` value object | 部分對齊 | 現在是以 type value object 區分，不是獨立 entity |
| Switch entity and specs | [switch.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/entity/switch.go), [specification](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/specification) | 部分對齊 | entity 有了，但 spec 還未按 Chapter 06 重新建模 |
| Domain hexagon tests | domain tests | 已有基礎 | 目前 valueobject/entity/spec/service 都有測試，但不是依 Chapter 06 的拓樸模型展開 |

## 目前 Go 版已經有的 Domain 基礎

目前 `topologyinventory/internal/domain` 已經有這些可直接沿用的基礎：

- entities
  - [router.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/entity/router.go)
  - [switch.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/entity/switch.go)
  - [event.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/entity/event.go)
- value objects
  - [router_id.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject/router_id.go)
  - [switch_id.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject/switch_id.go)
  - [router_type.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject/router_type.go)
  - [switch_type.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject/switch_type.go)
  - [ip.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject/ip.go)
  - [network.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject/network.go)
- specifications
  - [cidr_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/specification/cidr_specification.go)
  - [network_amount_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/specification/network_amount_specification.go)
  - [network_availability_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/specification/network_availability_specification.go)
  - [router_type_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/specification/router_type_specification.go)
- services
  - [network_operation.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/service/network_operation.go)
  - [router_search.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/service/router_search.go)
  - [event_search.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/service/event_search.go)

這代表 Chapter 06 在 Go 版不是從零開始，而是要做一次 **domain-focused reorganization and expansion**。

## 和 Java Chapter 06 還沒對齊的點

目前最明確的差距有這些：

1. `Equipment` / `Router` abstract entity 層次還不存在  
這是 Chapter 06 很強的訊號。Go 版目前還沒有這層抽象。

2. `CoreRouter` / `EdgeRouter` 還沒變成獨立 entity  
現在只有 `RouterType` 這個 value object，這比較像 Chapter 02~05 的建模，不像 Chapter 06 的 domain hierarchy。

3. Domain 目前仍保留不少前面章節的教學型遺跡  
例如 `Event` 相關型別其實比較像 Chapter 05 驅動出的 domain artifact，不一定是 Chapter 06 的核心。

4. `service` 尚未以 router / switch / network 三條主線重組  
現在的 service 仍偏向前幾章功能導向，而不是 Chapter 06 這種 domain responsibility 導向。

5. `internal/domain` 的 package layout 還沒有明確對應 topology inventory 的 problem domain  
也就是 package 雖然有分層，但 domain language 還沒有完全升級到 Chapter 06。

## Go 版 Chapter 06 應怎麼對齊

我會建議 Go 版不要硬抄 Java module 長相，而是對齊這章真正的意圖。

### 1. 不做多 Go modules

Java Chapter 06 會開始用 module structure，但 Go 版沒必要拆成多個 `go.mod`。

原因：
- Go package 邊界已經足夠表達 domain/application/framework 的分離
- 多 module 只會增加開發 friction
- 這不是這章真正的價值

### 2. 把 Chapter 06 解讀成「重建 domain model」

Go 版這章應該優先做：

- 定義更完整的 topology inventory domain
- 決定是否引入：
  - `Equipment`
  - `Router`
  - `CoreRouter`
  - `EdgeRouter`
  - `Switch`
- 重新整理 specifications
- 重新整理 domain services

### 3. 暫時不要動 adapters

Chapter 06 最容易走偏的地方，就是又回去改：

- REST
- Kafka
- WebSocket
- sqlite

這些都不是這章的主線。

### 4. 先讓 domain 語言穩定，再考慮 application hexagon

因為 Chapter 07 本來就會進 Application Hexagon，所以 Chapter 06 最重要的是先把 domain 語言和模型站穩。

## 建議的實作順序

如果接下來真的要做 Chapter 06，我建議順序是：

1. 先盤點 Java Chapter 06 的 domain concepts
2. 決定 Go 版要不要引入 `Equipment` / `CoreRouter` / `EdgeRouter`
3. 重構 `internal/domain/entity`
4. 重構 `internal/domain/specification`
5. 重構 `internal/domain/service`
6. 補 Chapter 06 domain tests
7. 最後再看 Chapter 07 是否需要調整 application 邊界

## 總結

Chapter 06 的新增點，不是功能，而是 **結構化 domain**。

它相對 Chapter 05 的真正轉折是：

- 從「系統怎麼被呼叫、怎麼和外部溝通」
- 轉成「系統核心的 domain 應該怎麼被組織」

對目前這個 Go repo 來說，已經有不少 domain building blocks，但還沒有完全進入 Chapter 06 那種 **Domain Hexagon-first** 的型態。

所以 Go 版下一步最合理的方向不是加更多 adapter，而是：

- 重新梳理 domain hierarchy
- 補齊 topology inventory 語言
- 把 entity / specification / service 收成真正的 Domain Hexagon

## 問題

讀完 Chapter 06 後，可以先用這些問題確認方向：

1. Go 版要不要正式引入 `Equipment` 抽象？
2. `RouterType` 應該繼續只是 value object，還是要演化成 `CoreRouter` / `EdgeRouter` entity hierarchy？
3. `Event` 這個 domain artifact 在 Chapter 06 還應不應該留在 domain 核心？
4. `RouterSearch` / `NetworkOperation` 這些 service，哪些屬於 Chapter 06 的正式 domain service，哪些只是前面章節的過渡實作？
5. Go 版要怎麼在不引入多 module 的前提下，表達 Java Chapter 06 想要的封裝感？
