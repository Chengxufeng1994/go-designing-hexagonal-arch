# Chapter 10

## 標題

Implementing Dependency Injection with Quarkus

## 概述

Chapter 10 的主線不是再改 domain model，也不是重新切 application ports，而是把前面幾章已經建立的 modularized hexagon，交給 Quarkus 做 runtime bootstrapping 與 dependency injection。

這章目前可確認的重點是：

- 引入 Quarkus
- 引入 bootstrap module
- 用 DI 管理 ports / adapters 生命週期
- 補上 Quarkus 測試與 framework runtime integration

來源：
- Java repo Chapter 10：<https://github.com/PacktPublishing/Designing-Hexagonal-Architecture-with-Java/tree/main/Chapter10>
- [Chapter10/pom.xml](https://github.com/PacktPublishing/-Designing-Hexagonal-Architecture-with-Java---Second-Edition/blob/main/Chapter10/pom.xml)

## 目前可確認的 Java Chapter 10 特徵

從 `Chapter10/pom.xml` 可以確認：

1. 專案拆成四個 modules
   - `domain`
   - `application`
   - `framework`
   - `bootstrap`

2. 引入 Quarkus 相關依賴
   - `quarkus-arc`
   - `quarkus-junit5`
   - `quarkus-hibernate-validator`
   - `quarkus-smallrye-openapi`

3. 這章開始正式把：
   - DI container
   - validation
   - OpenAPI
   - runtime wiring
   收進主線

## 目前 Go 版對照

目前 Go 版已有：

- [internal/domain](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain)
- [internal/application](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application)
- [internal/framework](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework)
- [cmd/app/main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/app/main.go)

目前的 bootstrapping 是：

- [internal/bootstrap/app.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/app.go) 負責建立：
  - sqlite store
  - output adapters
  - input ports
  - REST / websocket / kafka adapters
  - HTTP router
- [cmd/app/main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/app/main.go) 只負責：
  - 呼叫 `bootstrap.NewApp(...)`
  - 啟動 HTTP server

也就是說，Go 版現在已經有一個明確的 bootstrap layer，只是它不是 Quarkus container，而是 explicit constructor wiring。

## 和 Chapter 10 已接近的部分

1. 已有明確 bootstrap layer
   - [internal/bootstrap/app.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/app.go)
2. framework/application/domain 分層已存在
3. REST runtime 已存在
4. sqlite / websocket / kafka adapters 已可被注入
5. bootstrap integration-style tests 已存在
   - [internal/bootstrap/app_test.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/app_test.go)

## 和 Chapter 10 還不同的部分

1. 沒有 DI container  
目前全部是手動 wiring，不是 container-managed lifecycle。

2. 沒有 validation / OpenAPI integration 主線  
目前 REST adapter 直接 parse query params，沒有像 Quarkus 那樣的 bean validation / OpenAPI 整合。

3. 仍沒有 Quarkus 風格的 framework features  
目前沒有：
  - CDI / lifecycle annotations
  - bean validation integration
  - OpenAPI generation
  - Quarkus-style runtime container

## 初步判斷

對 Go 版來說，Chapter 10 不會是「照抄 Quarkus」。

比較合理的對齊方式是：

- 用 `internal/bootstrap` 對應 Java `bootstrap` module
- 用 explicit constructor wiring 對應 Quarkus DI
- 用 `app_test.go` 對應這章的 runtime/integration 驗證

## 下一步建議

我建議 Chapter 10 先做兩件事：

1. 補一份 Chapter 10 consistency check
2. 決定這章是否只收 bootstrap/DI 對照，還是繼續補 validation / OpenAPI 對應
