# Chapter 16

## 標題

Using SOLID Principles with Hexagonal Architecture for Cloud Deployment

## 概述

Chapter 16 的主線不是再補新的 deployment artifact，而是把既有的 hexagonal system 往更完整的 SOLID/behavior/testability 方向推進。

這章目前可確認的重點是：

- 引入新的 location change behavior
- 在 domain 內加入新的 location-based specifications
- 讓 router 支援 `changeLocation(...)`
- 擴充 REST input adapter 對應新的 location change endpoint
- 補 application-level acceptance tests
- 補 framework adapter integration tests

來源：
- [Chapter 16 README](/tmp/packt-hex-13/Chapter16/README.md)
- O’Reilly 第二版 Chapter 16 目錄：<https://www.oreilly.com/library/view/designing-hexagonal-architecture/9781837635115/B19777_FM.xhtml>

## 目前可確認的 Java Chapter 16 主線

目前可確認這章在 Java/Quarkus 會往這些地方走：

1. `RouterManagementUseCase.changeLocation(...)`
2. `RouterManagementInputPort.changeLocation(...)`
3. router entity 的 `changeLocation(...)`
4. `AllowedCountrySpec`
5. `AllowedCitySpec`
6. REST endpoint `/router/changeLocation/{routerId}`
7. Cucumber-based application tests
8. REST adapter integration tests

也就是說，Chapter 16 會在既有 topologyinventory 主線上，再補一個新的 domain behavior，並強化 acceptance/integration test coverage。

## 目前 Go 版對照

目前 Go 版已有：

- [router.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/entity/router.go)
- [core_router.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/entity/core_router.go)
- [edge_router.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/entity/edge_router.go)
- [allowed_country_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification/allowed_country_specification.go)
- [allowed_city_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification/allowed_city_specification.go)
- [router_management_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/router_management_use_case.go)
- [router_management_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/router_management_input_port.go)
- [router_management_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter.go)
- [location_change.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/request/router/location_change.go)

目前是：

- 已有 `AllowedCountrySpecification`
- 已有 `AllowedCitySpecification`
- `CoreRouter.ChangeLocation(...)` 已存在
- `EdgeRouter.ChangeLocation(...)` 已存在
- `RouterManagementUseCase.ChangeLocation(...)` 已存在
- `POST /router/changeLocation/{routerId}` 已存在
- 已有 domain / application / REST tests 覆蓋這條主線

目前 repo 還沒有：

- Java 那種 Cucumber-based application acceptance tests

## 初步判斷

對 Go 版來說，Chapter 16 不是純文件章，因為它有明確新行為：

- change location

而且這個行為會穿過：

- domain
- application
- framework input adapter
- tests

目前比較合理的判斷是：

- `changeLocation` 主線已經落地
- 剩下的差異主要在 acceptance testing toolchain

## 下一步建議

我建議 Chapter 16 先做：

1. 更新 Chapter 16 consistency check
2. 決定要不要補更高層 acceptance/BDD-style tests
3. 如果不補，這章已接近可收束

目前 code 對照情況可參考：

- [chapter-16-consistency-check.md](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/docs/chapter-16-consistency-check.md)
