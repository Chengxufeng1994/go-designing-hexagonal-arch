# Chapter 17

## 主題

Chapter 17 的主題是 `Good Designing Practices for your Hexagonal Application`。

這章不是把 `topologyinventory` 再往既有 inventory CRUD 主線延伸，而是額外引入一個新的 status sub-domain，然後由 router management 暴露一條新的 user-facing route：

- `GET /router/get-router-status`

README 的 smoke path 也是打這條：

```bash
curl -X GET http://localhost:8080/router/get-router-status
```

預期回應是類似：

```text
Router with IP(ipAddress=55.0.0.1, protocol=IPV4) is alive!
```

## 書中的新增重點

從 Chapter 17 sample 可以確認這章新增了：

- `domain/status-sub-domain/.../RouterInfo.java`
- `RouterManagementUseCase.getRouterStatus()`
- `RouterManagementInputPort.getRouterStatus()`
- `RouterManagementAdapter.getRouterStatus()`
- `GET /router/get-router-status`

其中 `RouterInfo` 不依賴既有 inventory persistence，而是自己建立一個 router sample，回傳 status 字串。

## 目前 Go 版對照

目前 Go 版已新增：

- [router_info.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/status/router_info.go)
- [router_management_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/router_management_use_case.go)
- [router_management_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/router_management_input_port.go)
- [router_management_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter.go)

對應新增：

- `internal/domain/inventorycore/...`
- `internal/domain/status`
- `RouterInfo.GetRouterStatus()`
- `RouterManagementUseCase.GetRouterStatus()`
- `RouterManagementInputPort.GetRouterStatus()`
- `GET /router/get-router-status`

## 測試

目前已補：

- [router_info_test.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/status/router_info_test.go)
- [router_management_input_port_test.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/router_management_input_port_test.go)
- [router_management_rest_adapter_test.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter_test.go)

## 目前判斷

Chapter 17 的主線現在已經落地。

Go 版和書的主要差異不在功能，而是在技術手法：

- Java 用獨立 `status-sub-domain` module
- Go 用：
  - `internal/domain/inventorycore/...`
  - `internal/domain/status`
- Java 用 Quarkus / `Uni<Response>`
- Go 用 `chi` + `net/http`

但就 chapter 主線來看：

- sub-domain boundary
- application contract 擴充
- framework route

都已對齊。
