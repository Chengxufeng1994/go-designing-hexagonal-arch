# Chapter 07

## 標題

Building the Application Hexagon

## 概述

Chapter 07 的重點是把 Chapter 06 已整理好的 domain model，往上收成正式的 application hexagon。

這章目前在 Go 版已經完成的主線是：

- 以書中的 application contract 重建 use cases
- 以 input ports 實作 use cases
- 僅保留書中需要的 `RouterManagementOutputPort`
- 刪除前幾章遺留的 `router_view` / `router_network` application API
- 讓既有 REST / CLI network 入口維持 compile-through

來源：
- O’Reilly 第一版 Chapter 7 目錄：<https://www.oreilly.com/library/view/designing-hexagonal-architecture/9781801816489/B17571_07_Final_ASB_ePub.xhtml>
- O’Reilly 第二版 Chapter 7 章節：<https://www.oreilly.com/library/view/designing-hexagonal-architecture/9781837635115/B19777_07.xhtml>
- Packt Chapter 7 頁面：<https://www.packtpub.com/en-MX/product/designing-hexagonal-architecture-with-java-second-edition-9781837635115/chapter/chapter-7-building-the-application-hexagon-9/section/defining-use-cases-ch09lvl1sec64>

## 書中的 Chapter 07 contract

目前依照 Java Chapter 07 收成的 application contract 是：

### Router Management

- [router_management_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/router_management_use_case.go)
- [router_management_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/router_management_input_port.go)
- [router_management_output_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/output/router_management_output_port.go)

包含：
- `CreateRouter(...)`
- `AddRouterToCoreRouter(...)`
- `RemoveRouterFromCoreRouter(...)`
- `RetrieveRouter(...)`
- `PersistRouter(...)`

### Switch Management

- [switch_management_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/switch_management_use_case.go)
- [switch_management_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/switch_management_input_port.go)

包含：
- `CreateSwitch(...)`
- `AddSwitchToEdgeRouter(...)`
- `RemoveSwitchFromEdgeRouter(...)`

### Network Management

- [network_management_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/network_management_use_case.go)
- [network_management_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/network_management_input_port.go)

包含：
- `CreateNetwork(...)`
- `AddNetworkToSwitch(...)`
- `RemoveNetworkFromSwitch(...)`

## 目前 Go 版 application 結構

目前 `internal/application` 的主線是：

- [internal/application/usecases](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases)
- [internal/application/ports/input](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input)
- [internal/application/ports/output](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/output)

目前存在的 application artifacts：

### Use Cases

- [router_management_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/router_management_use_case.go)
- [switch_management_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/switch_management_use_case.go)
- [network_management_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/network_management_use_case.go)
- [notify_event_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/notify_event_use_case.go)

### Input Ports

- [router_management_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/router_management_input_port.go)
- [switch_management_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/switch_management_input_port.go)
- [network_management_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/network_management_input_port.go)

### Output Ports

- [router_management_output_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/output/router_management_output_port.go)
- [notify_event_output_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/output/notify_event_output_port.go)

## 已完成的 Chapter 07 重構

這一章已完成的重點有：

1. 舊 application API 已移除  
已刪除：
- `RouterNetworkUseCase`
- `RouterViewUseCase`
- `router_network_input_port.go`
- `router_view_input_port.go`
- `router_network_output_port.go`
- `router_view_output_port.go`

2. `router_view` 這條舊 CLI / file sample 線已退出主線  
已移除：
- `cmd/routercli`
- `router_view_cli_adapter`
- `router_view_file_adapter`

3. `network` adapter 已改接新 application 語言  
目前既有 network 入口仍保留：
- [router_network_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/router_network_rest_adapter.go)
- [router_network_cli_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/stdin/router_network_cli_adapter.go)

但它們現在不是依賴舊的 `RouterNetworkUseCase`，而是：
- 直接使用 [network_management_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/network_management_input_port.go)
- 配合既有 edge-router persistence adapter
- 在 base adapter 內完成 fetch -> create network -> domain service -> persist -> notify orchestration

4. application tests 已補齊第一輪主線  
目前已存在：
- [router_management_input_port_test.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/router_management_input_port_test.go)
- [switch_management_input_port_test.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/switch_management_input_port_test.go)
- [network_management_input_port_test.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/network_management_input_port_test.go)

## 刻意保留的差異

目前和書相比，仍有幾個刻意保留的差異：

1. `notify_event` 仍留在 application tree  
這是 Chapter 05 messaging 線的殘留，不是 Chapter 07 主線。現在仍保留：
- [notify_event_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/notify_event_use_case.go)
- [notify_event_output_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/output/notify_event_output_port.go)

2. `network/add` 舊入口仍以 router-centered adapter 命名存在  
像：
- `BaseRouterNetworkAdapter`
- `RouterNetworkRESTAdapter`
- `RouterNetworkCLIAdapter`

這是為了讓既有 adapter surface compile-through，不代表 application contract 仍是 `RouterNetworkUseCase`。

3. `RouterManagementOutputPort` 已定義，但尚未有 production adapter 真正對齊這組抽象  
目前 router management contract 與 input port 已存在，但 repo 中還沒有對應的正式 output adapter 實作。

## 目前狀態判斷

如果只看 Chapter 07 application hexagon 主線，目前狀態是：

- 新的 application contracts 已建立
- 舊的 `router_view` / `router_network` application API 已移除
- network 的既有 CLI / REST 入口仍可運作
- Chapter 07 的 application boundary 已大致成形

但還沒到完全收尾，因為：

- `RouterManagementOutputPort` 仍缺 production implementation
- 部分舊章節文件仍引用已被刪除的 application artifacts

## 參考設計稿

這一章目前以設計稿為準：

- [2026-04-05-chapter-07-application-hexagon-design.md](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/docs/plans/2026-04-05-chapter-07-application-hexagon-design.md)

