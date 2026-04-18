# Chapter 12 Consistency Check

## 結論

目前 Go 版 **已經對齊 Chapter 12 的大部分 input adapter 主線**，但 **沒有也不應該硬模仿 RESTEasy Reactive runtime**。

也就是：

- REST input adapter intent：大致對齊
- RESTEasy Reactive / Quarkus reactive 機制：不對齊，也不需要對齊

## 對照基準

Chapter 12 的核心是：

- 用 RESTEasy Reactive 實作 input adapters
- 補 router / switch / network 三條 input adapter
- 強化 OpenAPI / Swagger UI
- 補 reactive input adapter tests

對 Go 版而言，這章真正要對照的是：

- 三條 REST input adapter 是否已完整存在
- HTTP request / response flow 是否清楚
- route wiring 是否可驗證
- package structure 是否已收成 framework concern

## 已對齊

### 1. 三條 management REST input adapters 已存在

目前 Go 版已有：

- [router_management_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter.go)
- [switch_management_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/switch_management_rest_adapter.go)
- [network_management_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/network_management_rest_adapter.go)

這和 Chapter 12 要處理的三條 input adapter 主線一致。

### 2. management routes 已透過 bootstrap 集中註冊

[app.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/app.go) 現在已經集中註冊：

- router routes
- switch routes
- network routes
- events route

這代表 input adapter 的 runtime 接線已經可被統一管理。

### 3. 每個 adapter 已可自行 mount routes

目前三個 REST adapter 都有自己的 `MountRoutes(...)`，由 bootstrap 負責 mount：

- router management
- switch management
- network management

這比把所有 route 都硬寫在 bootstrap 裡，更接近 framework-backed input adapter 的責任分工。

### 4. `rest/converter`、`rest/deserializer`、`rest/request` 已建立

目前 Go 版已建立：

- [converter/id_param_converter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/converter/id_param_converter.go)
- [deserializer/location_deserializer.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/deserializer/location_deserializer.go)
- [deserializer/router_deserializer.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/deserializer/router_deserializer.go)
- [deserializer/switch_deserializer.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/deserializer/switch_deserializer.go)
- [deserializer/network_deserializer.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/deserializer/network_deserializer.go)
- [request/router/create_router.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/request/router/create_router.go)
- [request/router/add_router.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/request/router/add_router.go)
- [request/aswitch/create_switch.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/request/aswitch/create_switch.go)
- [request/network/add_network.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/request/network/add_network.go)

這和 Java Chapter 12 `framework/adapters/input/rest` 的分層已經接近。

### 5. OpenAPI / Swagger UI 已補上

- [docs.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/docs/swagger/docs.go) 已由 `go tool swag init` 生成
- [app.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/app.go) 已掛 `/swagger/*`
- [app_test.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/app_test.go) 已驗 route wiring

### 6. request handling 與 response encoding 已清楚落在 input adapter

目前每個 REST adapter 都負責：

- 讀 path params
- 讀 JSON body request DTO
- 呼叫 use case
- 直接將 domain object encode 成 JSON response

這就是 Chapter 12 input adapter 要扮演的責任。

### 7. bootstrap-level route wiring tests 已存在

[app_test.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/app_test.go) 目前已經驗證：

- app 能被建起來
- routes 被註冊
- network route 真的經過 bootstrap wiring

這代表 input adapter 不是只有存在檔案，實際 route surface 也有被測到。

### 8. route surface 已接近 Java Chapter 12

目前 Go 版路由是：

- `GET /router/{id}`
- `DELETE /router/{id}`
- `POST /router/`
- `POST /router/{routerId}/to/{coreRouterId}`
- `DELETE /router/{routerId}/from/{coreRouterId}`
- `GET /switch/{id}`
- `POST /switch/create/{edgeRouterId}`
- `DELETE /switch/{switchId}/from/{edgeRouterId}`
- `POST /network/add/{switchId}`
- `DELETE /network/{networkName}/from/{switchId}`
- `GET /swagger/*`

這已經和 Java Chapter 12 adapter 的 path/method 集合大致一致。

## 刻意差異

### 1. 沒有 RESTEasy Reactive

Go 版目前是：

- `chi`
- `net/http`
- 同步 handler

不是：

- Quarkus RESTEasy Reactive
- non-blocking/reactive pipeline

這是技術差異，不是主線缺口。

### 2. deserializer 機制不是 Jackson custom deserializer

Go 版目前是：

- `encoding/json`
- concrete deserializer types
- helper decode functions

不是：

- Jackson custom deserializer
- Quarkus/JAX-RS binding pipeline

這是技術差異，不是主線缺口。

### 3. converter 範圍較小

Java 版有 `IdParamConverter` / `IdParamConverterProvider` 這套 JAX-RS 機制。

Go 版目前只有：

- [id_param_converter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/converter/id_param_converter.go)

也就是 helper-based path param conversion，而不是 framework-level provider registration。

## 尚未完全對齊

### 1. adapter-level tests 還偏最小 smoke

目前已有 route registration / invalid input 測試，但還不是完整的 request-body success/failure matrix。

### 2. 直接回 domain object，而不是 framework `Response`

Java 版回的是 `Uni<Response>`。

Go 版目前是直接：
- `json.NewEncoder(w).Encode(...)`
- 由 `chi` / `net/http` 輸出 JSON

這是 framework 差異，不是 application/input adapter 邏輯差異。

## 判斷

如果標準是：

- 三條 REST input adapter 是否存在
- route wiring 是否存在
- handlers 是否清楚扮演 input adapter 角色
- adapter-level HTTP tests 是否存在
- package structure 是否接近 Java Chapter 12

那目前 Go 版 **已大致對齊 Chapter 12 主線**。

如果標準是：

- reactive runtime
- 更完整 body-based HTTP adapter tests

那目前 Go 版 **還沒完全對齊**。

## 建議

Chapter 12 對 Go 版目前最合理的下一步是：

1. 補更完整的 body-based HTTP adapter tests
2. 不引入 reactive framework，只保留 Go 的同步 handler 模式
