# Chapter 09 Consistency Check

## 結論

目前 Go 版 **已經對齊 Chapter 09 的依賴反轉語意**，但 **不可能語法上一比一對齊 Java modules**。

也就是：

- architecture intent：大致對齊
- JPMS syntax：不對齊，也不需要硬模仿

## 對照基準

Java Chapter 09 的核心是三個 `module-info.java`：

- `domain/module-info.java`
- `application/module-info.java`
- `framework/module-info.java`

重點在：

- `exports`
- `requires`
- `provides`
- `uses`

## 已對齊

### 1. 層次切分已對齊

目前 Go 版已經清楚分成：

- [internal/domain](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain)
- [internal/application](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application)
- [internal/framework](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework)

這和 Java `domain` / `application` / `framework` modules 的架構切法一致。

### 2. 依賴方向已對齊

目前依賴方向是：

- `domain` 不依賴外層
- `application` 依賴 `domain`
- `framework` 依賴 `application` 和 `domain` abstraction

這就是 Chapter 09 真正想要強化的 dependency inversion。

### 3. application contracts 已對齊

目前 Go 版已有：

- [router_management_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/router_management_use_case.go)
- [switch_management_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/switch_management_use_case.go)
- [network_management_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/network_management_use_case.go)

以及對應的：

- input ports
- output ports

這和 Java `application` module 匯出與提供的主體一致。

### 4. framework composition root 已存在

[main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/app/main.go) 目前已經扮演 Go 版 composition root：

- 建立 sqlite store
- 建立 output adapters
- 建立 application input ports
- 建立 REST / websocket / kafka adapters
- 綁路由

這在 Go 版就是 Chapter 09 `uses` / `provides` 的 runtime 對應物。

## 刻意差異

### 1. 沒有 `module-info.java`

Go 沒有 JPMS，所以不會有：

- `module domain`
- `module application`
- `module framework`

這不是漏做，而是語言差異。

### 2. 沒有 `provides/uses`

Java 版會寫：

- `provides ... with ...`
- `uses ...`

Go 版目前改用手動 DI：

- `main.go` 直接 new dependencies
- 再把 dependency graph 組起來

### 3. 沒有 module-level export control

Java modules 可以精準限制 package export。

Go 版只能靠：

- package 路徑
- `internal/`
- exported / unexported identifiers

來維持邊界。

## 尚未完全對齊

### 1. `notify_event` 仍存在於 application/framework tree

目前還有：

- [notify_event_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/notify_event_use_case.go)
- [notify_event_output_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/output/notify_event_output_port.go)
- websocket / kafka adapters

這條線不是 Chapter 09 module 主線。

### 2. 文件與 repo 狀態還需要一起維護

Chapter 09 對 Go 版目前比較像 architecture verification，不像 Chapter 07/08 那樣需要大規模重構。

所以這章最重要的是：

- 文件說明清楚目前如何對應 JPMS intent
- 不要把 Go 版描述成真的有 Java module feature

## 判斷

如果標準是：

- 依賴方向
- composition root
- use case / port / adapter 分層

那目前 Go 版 **已對齊 Chapter 09 主旨**。

如果標準是：

- JPMS 語法
- `provides/uses`
- module descriptor

那目前 Go 版 **不對齊，而且也不應該硬模仿**。

## 建議

Chapter 09 對 Go 版目前最合理的做法是：

1. 以文件明確說明 Go 與 Java module system 的對應關係
2. 把這章當成 architecture validation
3. 除非真的看到 dependency direction 有問題，否則不必為了 Chapter 09 再大改 code
