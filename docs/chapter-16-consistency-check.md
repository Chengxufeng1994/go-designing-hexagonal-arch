# Chapter 16 Consistency Check

## 結論

目前 Go 版 **已大致對齊 Chapter 16 的新主線行為**，但還沒有完全對齊書中的 acceptance testing 形狀。

也就是：

- 既有 hexagonal structure：已存在
- Chapter 16 新增的 `changeLocation` behavior：已實作

## 對照基準

這次對照的 Chapter 16 主線是：

- `changeLocation`
- `AllowedCountrySpec`
- `AllowedCitySpec`
- REST adapter endpoint for location change
- application acceptance tests
- framework REST tests

來源：
- [Chapter 16 README](/tmp/packt-hex-13/Chapter16/README.md)
- [RouterManagementUseCase.java](/tmp/packt-hex-13/Chapter16/application/src/main/java/dev/davivieira/topologyinventory/application/usecases/RouterManagementUseCase.java)
- [RouterManagementAdapter.java](/tmp/packt-hex-13/Chapter16/framework/src/main/java/dev/davivieira/topologyinventory/framework/adapters/input/rest/RouterManagementAdapter.java)
- [AllowedCountrySpec.java](/tmp/packt-hex-13/Chapter16/domain/src/main/java/dev/davivieira/topologyinventory/domain/specification/AllowedCountrySpec.java)
- [AllowedCitySpec.java](/tmp/packt-hex-13/Chapter16/domain/src/main/java/dev/davivieira/topologyinventory/domain/specification/AllowedCitySpec.java)

對照的 Go 版主要是：

- [router.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/entity/router.go)
- [core_router.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/entity/core_router.go)
- [edge_router.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/entity/edge_router.go)
- [allowed_country_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification/allowed_country_specification.go)
- [allowed_city_specification.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/specification/allowed_city_specification.go)
- [router_management_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/router_management_use_case.go)
- [router_management_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/router_management_input_port.go)
- [router_management_rest_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/router_management_rest_adapter.go)
- [location_change.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/rest/request/router/location_change.go)

## 已對齊

### 1. Chapter 16 依賴的 hexagonal structure 已存在

Go 版目前已經有：

- domain
- application
- framework
- bootstrap

所以這章新增行為不需要再重構整個架構地基。

### 2. router management 主線已存在

目前 Go 版已有 router management 的：

- use case
- input port
- REST adapter
- sqlite output adapter

所以 `changeLocation` 有明確可掛接的位置。

### 3. `changeLocation` 已經存在於 domain/application/framework

目前 Go 版已補上：

- `CoreRouter.ChangeLocation(...)`
- `EdgeRouter.ChangeLocation(...)`
- `RouterManagementUseCase.ChangeLocation(...)`
- `RouterManagementInputPort.ChangeLocation(...)`
- `POST /router/changeLocation/{routerId}`

這代表 Chapter 16 的新主線行為已經打通。

### 4. location-based specifications 已存在

目前 Go 版已補上：

- `AllowedCountrySpecification`
- `AllowedCitySpecification`

而且 concrete router type rule 也已照書拆開：

- core router 只看 country
- edge router 同時看 country 與 city

### 5. domain/application/REST tests 已補上

目前 Go 版已補上：

- domain specification tests
- router location domain behavior tests
- input port tests
- REST adapter tests

## 尚未完全對齊

### 1. 還沒有 Chapter 16 那條 acceptance/integration testing 主線的工具形狀

Java Chapter 16 有：

- Cucumber-based application tests
- REST adapter integration tests covering `changeLocation`

目前 Go 版雖然已有對應的 domain/application/REST tests，但沒有：

- Cucumber-style feature tests
- Java 那種 acceptance test tooling

## 判斷

如果標準是：

- hexagonal structure 是否已經足夠承接新行為
- `changeLocation` 是否已存在
- specs 是否已存在
- REST route 是否已存在

那目前 Go 版 **已大致對齊 Chapter 16 主線**。

如果標準是：

- Cucumber/acceptance testing shape 是否也一樣
- Java testing toolchain 是否也一樣

那目前 Go 版 **還沒完全一模一樣**。

## 建議

Chapter 16 對 Go 版目前最合理的下一步是：

1. 決定要不要補更高層 acceptance/BDD-style tests
2. 如果不補，這章已接近可收束
