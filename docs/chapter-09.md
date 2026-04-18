# Chapter 09

## 標題

Applying Dependency Inversion with Java Modules

## 概述

Chapter 09 的重點不是再新增 domain、application、framework 功能，而是把 Chapter 08 已經成形的 hexagon，用 Java Platform Module System 明確化。

這章在 Java repo 裡真正新增的是：

- `module-info.java`
- `exports`
- `requires`
- `provides`
- `uses`

也就是把原本已經存在的 architecture boundary，提升成語言層級的 module boundary。

來源：
- Java repo Chapter 09：<https://github.com/PacktPublishing/Designing-Hexagonal-Architecture-with-Java/tree/main/Chapter09>
- `domain/module-info.java`
- `application/module-info.java`
- `framework/module-info.java`

## 書中的 Chapter 09 主線

目前可確認的三個 Java modules 是：

### `domain`

匯出：

- `domain.entity`
- `domain.entity.factory`
- `domain.service`
- `domain.specification`
- `domain.vo`

### `application`

依賴：

- `requires domain`

匯出：

- `application.ports.input`
- `application.ports.output`
- `application.usecases`

提供：

- `RouterManagementUseCase` -> `RouterManagementInputPort`
- `SwitchManagementUseCase` -> `SwitchManagementInputPort`
- `NetworkManagementUseCase` -> `NetworkManagementInputPort`

### `framework`

依賴：

- `requires domain`
- `requires application`

提供：

- `RouterManagementOutputPort` -> `RouterManagementH2Adapter`
- `SwitchManagementOutputPort` -> `SwitchManagementH2Adapter`

使用：

- `RouterManagementUseCase`
- `SwitchManagementUseCase`
- `NetworkManagementUseCase`
- `RouterManagementOutputPort`
- `SwitchManagementOutputPort`

## 目前 Go 版對照

### `domain`

目前 Go 版對應在：

- [internal/domain/entity](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/entity)
- [internal/domain/service](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/service)
- [internal/domain/specification](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification)
- [internal/domain/valueobject](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject)

### `application`

目前 Go 版對應在：

- [internal/application/ports/input](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input)
- [internal/application/ports/output](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/output)
- [internal/application/usecases](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases)

### `framework`

目前 Go 版對應在：

- [internal/framework/adapters/input](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input)
- [internal/framework/adapters/output](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output)
- [cmd/app/main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/app/main.go)

## 已對齊的部分

### 1. 模組邊界語意已存在

雖然 Go 沒有 Java module system，但目前 repo 已經有清楚的 package boundary：

- `domain`
- `application`
- `framework`

也就是 Chapter 09 想強化的 architectural split，在 Go 版其實已經存在。

### 2. application contract 分層已對齊

目前 Go 版已經有：

- `RouterManagementUseCase`
- `SwitchManagementUseCase`
- `NetworkManagementUseCase`

以及對應的 input / output ports。

這等同於 Java `application` module 中 export + provide 的主體。

### 3. framework 依賴 application abstractions 已對齊

目前 framework 不直接依賴 domain orchestration 細節，而是透過：

- application use cases
- application output ports

來驅動系統。

這等同於 Java `framework` module 的 `uses` / `provides` 意圖。

### 4. bootstrapping 已集中

[main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/app/main.go) 現在扮演的角色，就是 Go 版的 runtime composition root。

Java 版用 module system + service loader 表達 dependency inversion。
Go 版目前用手動 DI wiring 表達同一件事。

## 和 Chapter 09 不同的地方

### 1. Go 沒有 `module-info.java`

這是最根本的差異。

Java Chapter 09 的核心交付物是：

- `domain/module-info.java`
- `application/module-info.java`
- `framework/module-info.java`

Go 沒有對等機制，所以不可能一比一實作：

- `exports`
- `requires`
- `provides`
- `uses`

### 2. Go 目前沒有 service-loader 風格的 runtime discovery

Java `application` / `framework` modules 透過：

- `provides ... with ...`
- `uses ...`

來做 module-level dependency inversion。

Go 版目前不是這種模式，而是：

- `main.go` 明確 new 出 store / adapters / ports
- 再手動注入

這是最明顯的 Chapter 09 差異。

### 3. `notify_event` 仍是旁支

Chapter 09 主線仍是：

- domain
- application
- framework

但目前 Go repo 還保留：

- [notify_event_output_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/output/notify_event_output_port.go)
- websocket / kafka adapters

這些不是 Chapter 09 主軸。

### 4. Go 沒有 module-level export control

Java 可以精確宣告哪些 package 被 export。

Go 目前只能靠：

- package 路徑
- identifier 大小寫
- repo 結構

來維持 boundary，不能像 Java modules 一樣做更強的 visibility control。

## 目前判斷

如果只看 architecture intent：

- domain 不依賴外層
- application 依賴 domain
- framework 依賴 application 與 domain abstraction
- dependency wiring 從最外層組起來

那 Go 版目前已經大致具備 Chapter 09 想表達的 dependency inversion。

如果標準是要和 Java Chapter 09 一樣：

- 明確 module declaration
- `provides/uses`
- service loader 風格組裝

那 Go 版目前還沒有對等機制，只能做「語意對齊」，不能做「語法對齊」。

## 下一步建議

如果要繼續對照 Chapter 09，最值得先做的是：

1. 盤點目前哪些 dependency inversion 已經靠 `main.go` 完成
2. 判斷是否要在文件中明確標示：
   - Go 版以 composition root 取代 JPMS `provides/uses`
3. 決定是否要補一份 `chapter-09-consistency-check.md`

目前最合理的解讀是：

- Chapter 08 完成了 framework adapters
- Chapter 09 對 Go 版不太像是大規模改 code
- 更像是確認：
  - 目前的 package boundary
  - composition root
  - dependency direction
  是否已經符合書中的依賴反轉精神

目前 code 對照情況可參考：

- [chapter-09-consistency-check.md](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/docs/chapter-09-consistency-check.md)
