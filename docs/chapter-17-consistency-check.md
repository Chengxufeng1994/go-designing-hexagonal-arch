# Chapter 17 Consistency Check

## 結論

目前 Go 版 **已大致對齊 Chapter 17**。

這章新增的 status sub-domain 主線，現在 Go repo 裡已經有對應實作。

## 書中的主線

Chapter 17 Java sample 新增：

- `domain/status-sub-domain/.../RouterInfo.java`
- `RouterManagementUseCase.getRouterStatus()`
- `RouterManagementInputPort.getRouterStatus()`
- `RouterManagementAdapter.getRouterStatus()`
- `GET /router/get-router-status`

具體來說：

- [RouterInfo.java](/tmp/packt-hex-13/Chapter17/domain/status-sub-domain/src/main/java/dev/davivieira/topologyinventory/status/RouterInfo.java)
- [RouterManagementUseCase.java](/tmp/packt-hex-13/Chapter17/application/src/main/java/dev/davivieira/topologyinventory/application/usecases/RouterManagementUseCase.java)
- [RouterManagementInputPort.java](/tmp/packt-hex-13/Chapter17/application/src/main/java/dev/davivieira/topologyinventory/application/ports/input/RouterManagementInputPort.java)
- [RouterManagementAdapter.java](/tmp/packt-hex-13/Chapter17/framework/src/main/java/dev/davivieira/topologyinventory/framework/adapters/input/rest/RouterManagementAdapter.java)

## 已對齊的部分

### 1. 已有 status sub-domain 對應

目前 Go 版已有：

- [router_info.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/status/router_info.go)

雖然不是獨立 module，但角色已對應書中的：

- `status-sub-domain/.../RouterInfo.java`

### 2. `RouterManagementUseCase` 已有 `GetRouterStatus()`

- [router_management_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/router_management_use_case.go)

### 3. `RouterManagementInputPort` 已有 `GetRouterStatus()`

- [router_management_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/router_management_input_port.go)

### 4. REST adapter 已有 `GET /router/get-router-status`

- [router_management_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter.go)

### 5. 測試已補

- [router_info_test.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/status/router_info_test.go)
- [router_management_input_port_test.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/router_management_input_port_test.go)
- [router_management_rest_adapter_test.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter_test.go)

## 刻意差異

### 1. Go 沒有獨立 module system

Java 是：

- `domain/inventory-core-domain`
- `domain/status-sub-domain`

Go 目前是：

- `internal/domain/inventorycore/...`
- `internal/domain/status`

這是語言與模組系統差異，不是 chapter 主線缺失。

### 2. `RouterInfo` 輸出字串是手動格式化

Java 版依賴 Lombok `toString()` 形狀。  
Go 版因為現有 `IP.String()` 格式不同，所以在 `RouterInfo` 內手動組：

- `Router with IP(ipAddress=55.0.0.1, protocol=IPV4) is alive!`

這是為了對齊書中的最終輸出，而不是直接重用既有 `String()`。
