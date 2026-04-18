# Chapter 12

## 標題

Using RESTEasy Reactive to Implement Input Adapters

## 概述

Chapter 12 的主線不是再改 domain、application 或 output adapters，而是把 framework input adapters 正式收成 Quarkus 的 RESTEasy Reactive 風格。

這章目前可確認的重點是：

- 比較 imperative 與 reactive request handling
- 用 RESTEasy Reactive 實作 router/switch/network input adapters
- 補 OpenAPI 與 Swagger UI
- 測試 reactive input adapters

來源：
- O’Reilly 第二版 Chapter 12 目錄：<https://www.oreilly.com/library/view/designing-hexagonal-architecture/9781837635115/>
- Packt Chapter 12 技術需求頁：<https://www.packtpub.com/en-UA/product/designing-hexagonal-architecture-with-java-second-edition-9781837635115/chapter/chapter-12-using-resteasy-reactive-to-implement-input-adapters-15/section/technical-requirements-ch15lvl1sec04>

## 目前可確認的 Java Chapter 12 主線

目前可確認這章在 Java/Quarkus 會往這些地方走：

1. Reactive-style input adapters
2. router management reactive input adapter
3. switch management reactive input adapter
4. network management reactive input adapter
5. OpenAPI / Swagger UI
6. reactive input adapter tests

也就是說，Chapter 12 會把 Chapter 08 的 framework input adapters，從一般 REST adapter 再往 Quarkus reactive runtime 推進。

## 目前 Go 版對照

目前 Go 版已有：

- [router_management_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter.go)
- [switch_management_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/switch_management_rest_adapter.go)
- [network_management_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/network_management_rest_adapter.go)
- [converter/id_param_converter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/converter/id_param_converter.go)
- [deserializer/router_deserializer.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/deserializer/router_deserializer.go)
- [deserializer/switch_deserializer.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/deserializer/switch_deserializer.go)
- [deserializer/network_deserializer.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/deserializer/network_deserializer.go)
- [deserializer/location_deserializer.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/deserializer/location_deserializer.go)
- [request/router/create_router.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/request/router/create_router.go)
- [request/router/add_router.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/request/router/add_router.go)
- [request/aswitch/create_switch.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/request/aswitch/create_switch.go)
- [request/network/add_network.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/request/network/add_network.go)
- [app.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/app.go)
- [docs.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/docs/swagger/docs.go)

目前是：

- chi
- imperative request handling
- JSON body request DTO
- path-param converter
- deserializer / request split
- adapter 直接回 domain object
- JSON encoding
- OpenAPI spec generation
- Swagger UI route
- bootstrap integration tests
- adapter-level HTTP tests

## 和 Chapter 12 已接近的部分

1. 三條 management REST input adapters 已存在
2. runtime wiring 已集中在 bootstrap
3. 每個 adapter 已可自行 mount routes
4. `rest/converter`、`rest/deserializer`、`rest/request` 已建立
5. OpenAPI / Swagger UI 已補上
6. app-level route wiring 已可測
7. adapter-level HTTP tests 已存在
8. route surface 已接近 Java Chapter 12 REST adapter

目前 HTTP surface 是：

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

## 和 Chapter 12 還不同的部分

1. 沒有 reactive runtime  
Go 版目前是一般同步 HTTP handler，不是 RESTEasy Reactive 風格。

2. deserializer 機制雖然不是 Jackson，但角色已對齊  
Go 版保留：
- `LocationDeserializer`
- `NetworkDeserializer`
- `RouterDeserializer`
- `SwitchDeserializer`

並且分別回：
- `Location`
- `Network`
- `Router`
- `Switch`

3. converter 範圍較小  
目前 converter 主要負責 path param 的 `ID` 轉換，不像 Java 那樣走 JAX-RS `ParamConverterProvider`。

## 初步判斷

對 Go 版來說，Chapter 12 不應該硬模仿 RESTEasy Reactive。

比較合理的對齊方式是：

- 保留 imperative HTTP handlers
- 使用 `chi` 承接 framework-backed REST routing
- 讓 root adapter、converter、deserializer、request 形成和 Java 相近的 package structure
- 使用 `go tool swag init` 生成 OpenAPI spec
- 在 bootstrap 掛 Swagger UI route
- 把這章重點轉成：
  - input adapter HTTP 測試補齊
  - request/response contract 清楚化

## 下一步建議

我建議 Chapter 12 先做：

1. 更新 Chapter 12 consistency check 到目前實際結構
2. 補更完整的 body-based adapter tests

目前 code 對照情況可參考：

- [chapter-12-consistency-check.md](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/docs/chapter-12-consistency-check.md)
