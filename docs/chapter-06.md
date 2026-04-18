# Chapter 06

## 標題

Building the Domain Hexagon

## 概述

Chapter 06 是這本書第二部分的起點。

如果 Chapter 05 的重點是讓 application 透過 REST、Kafka、WebSocket 與外界互動，那 Chapter 06 的重點就是把注意力拉回系統核心，正式整理 `Domain Hexagon`。

這一章真正新增的不是新的 adapter，而是：

- 重新定義 topology inventory domain
- 重新整理 entity / value object / specification / service
- 讓 domain model 不再只是前幾章的教學型最小範例

來源：
- O’Reilly 章節目錄：<https://www.oreilly.com/library/view/designing-hexagonal-architecture/9781801816489/B17571_06_Final_ASB_ePub.xhtml>
- Packt Chapter 06 頁面：<https://subscription.packtpub.com/book/programming/9781837635115/8/ch08lvl1sec50/chapter-6-building-the-domain-hexagon>
- 原始碼位置：<https://github.com/PacktPublishing/Designing-Hexagonal-Architecture-with-Java/tree/main/Chapter06>

## 這章真正新增的是什麼

Chapter 06 的核心不是功能，而是 **結構**。

相對於 Chapter 05，這章真正新增的是：

1. `domain` 變成主角  
前幾章比較偏 use case、ports、adapters。Chapter 06 改成從 domain 自己的語言與結構出發。

2. 更完整的 topology inventory model  
不再只停在 `Router + Network` 的最小路徑，而是引入設備、位置、型別、關聯規則。

3. abstract entity hierarchy  
書裡會明確出現：
- `Equipment`
- `Router`
- `CoreRouter`
- `EdgeRouter`
- `Switch`

4. specification 變成重要主體  
business rule 不再只是「network 可不可以加進去」，而是和不同 router / switch 關係綁在一起。

5. domain services 會被清楚命名  
書裡直接點出：
- `Router service`
- `Switch service`
- `Network service`

## 目前 Go 版對照

目前 Go 版已經把 Chapter 06 的主要 domain 主幹建起來了。

### Entities

- [equipment.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/entity/equipment.go)
- [router.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/entity/router.go)
- [core_router.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/entity/core_router.go)
- [edge_router.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/entity/edge_router.go)
- [switch.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/entity/switch.go)

目前 hierarchy 可理解成：

```text
Equipment
├── Router
│   ├── CoreRouter
│   └── EdgeRouter
└── Switch
```

### Value Objects

目前 Chapter 06 主線會用到的 VO 包括：

- [id.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject/id.go)
- [vendor.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject/vendor.go)
- [model.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject/model.go)
- [ip.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject/ip.go)
- [location.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject/location.go)
- [router_type.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject/router_type.go)
- [switch_type.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject/switch_type.go)
- [network.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject/network.go)

`Network` 在 Go 版與書中一樣，仍維持 value object。

### Specifications

目前已補齊的 specification 包括：

- [specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification/specification.go)
- [abstract_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification/abstract_specification.go)
- [and_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification/and_specification.go)
- [cidr_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification/cidr_specification.go)
- [network_amount_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification/network_amount_specification.go)
- [network_availability_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification/network_availability_specification.go)
- [router_type_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification/router_type_specification.go)
- [same_country_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification/same_country_specification.go)
- [same_ip_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification/same_ip_specification.go)
- [empty_network_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification/empty_network_specification.go)
- [empty_router_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification/empty_router_specification.go)
- [empty_switch_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification/empty_switch_specification.go)

而且 `CoreRouter` / `EdgeRouter` 的 entity methods 已經開始直接用 specification，不再只是 local helper 判斷。

### Services

目前 domain services 已經重組成：

- [router_service.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/service/router_service.go)
- [switch_service.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/service/switch_service.go)
- [network_service.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/service/network_service.go)

目前這三條主線已經對齊 Chapter 06 的 naming 與責任方向。

## 和書中的差異

雖然目前主幹已經很接近書，但 Go 版仍保留幾個刻意差異：

1. 不做 Java module 對應物  
Go 版不拆多個 `go.mod`，用 package 邊界表達 domain/application/framework 分離。

2. `RouterService` predicate 仍保留 `Predicate[Router]`  
沒有硬做成 Java 版那種 `Predicate<Equipment>`，這是因為 Go 函式型別不適合直接照搬那種泛型外形。

3. `specification` 為了避免 package cycle，使用了 Go 版的 reflection accessor  
這是本地化調整，不是書中的 Java 外形。

## 還沒完全對齊的點

目前最主要的未完全對齊點有兩個：

1. [network_service.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/service/network_service.go) 還保留 `primarySwitch(...)`  
這是 Chapter 05 遺留的單一 switch 假設。  
你前面已經判斷這比較像 Chapter 07 再處理，所以目前先接受它作為過渡實作。

2. `Event` 相關 artifact 仍在 domain tree 裡  
- [event.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/entity/event.go)
- [event_search.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/service/event_search.go)

這不代表 Chapter 06 設計錯，而是代表 repo 裡仍保留 Chapter 05 遺留物。

## 一致性檢查

目前 Chapter 06 實作後的對齊狀態，請直接參考：

- [chapter-06-consistency-check.md](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/docs/chapter-06-consistency-check.md)

那份文件會列出：

- 已對齊
- 刻意差異
- 尚未完全對齊
- 下一步建議

## 總結

目前 Go 版的 Chapter 06 已經不是「準備開始做」，而是已經完成大半的 domain 重構。

如果只看 domain 主軸，目前已經大致建立起：

- `Equipment` family
- abstract `Router`
- `CoreRouter` / `EdgeRouter`
- `Switch`
- specification framework
- router / switch / network services

也就是說，Chapter 06 的主要價值現在已經落地到 code 了。

剩下的工作比較像：

- 收尾 Chapter 06 文件
- 接受少量 Go 版刻意差異
- 把 `primarySwitch(...)` 這種過渡假設留到 Chapter 07 再處理
