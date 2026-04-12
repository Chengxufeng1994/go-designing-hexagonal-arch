# Chapter 11 Consistency Check

## 結論

目前 Go 版 **已經對齊 Chapter 11 的大部分架構意圖**，但 **沒有也不應該硬模仿 CDI container**。

也就是：

- CDI lifecycle intent：大致對齊
- Quarkus/CDI 機制本身：不對齊，也不需要對齊

## 對照基準

Chapter 11 的核心是：

- 用 CDI beans 管理 ports / use cases
- 讓 framework adapters 透過 container 注入
- 往更高層 runtime / acceptance testing 推進

對 Go 版而言，這章真正要對照的是：

- dependency graph 是否集中
- constructors 是否清楚
- lifecycle 是否由最外層控制
- integration test 是否足夠接近「整個 app 被組起來後再測」

## 已對齊

### 1. ports / use cases / adapters 的 constructor boundary 已清楚

目前主要 constructor 邊界已存在：

- application input ports
- framework output adapters
- framework input adapters
- bootstrap app builder

這代表 Chapter 11 想交給 CDI 管理的對象，在 Go 版裡已經有明確可組裝的單位。

### 2. lifecycle 已由 bootstrap 集中管理

[app.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/app.go) 現在已經集中處理：

- sqlite store
- router/switch sqlite adapters
- input ports
- rest/websocket/kafka adapters
- router assembly

這在 Go 版就是 Chapter 11 CDI wiring 的對應物。

### 3. `main.go` 已經變成薄 entrypoint

[main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/app/main.go) 現在只做：

- `bootstrap.NewApp(...)`
- `http.ListenAndServe(...)`

這表示 runtime composition 已不再散落在 entrypoint 中。

### 4. 已有 app-level bootstrap integration tests

[app_test.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/app_test.go) 已經開始測：

- app 能不能被建起來
- routes 是否被註冊
- network route 是否真的經過 bootstrap wiring

這已經比單純 unit test 更接近 Chapter 11 的 runtime 驗證方向。

## 刻意差異

### 1. 沒有 CDI / bean scope

Go 版目前沒有：

- `@ApplicationScoped`
- `@Inject`
- producer methods
- bean lifecycle annotations

這不是漏做，而是語言與 framework 差異。

### 2. 沒有 container-managed provider discovery

Java/Quarkus 會讓 container 自動找到 beans。

Go 版目前還是：

- explicit constructor wiring
- bootstrap 明確 new 出每個 dependency

這是刻意保留的 Go 風格。

### 3. acceptance testing 還沒到 Cucumber 那個層級

目前有 bootstrap integration tests，但還沒有：

- scenario-style acceptance tests
- BDD/Cucumber 對應物

所以 Chapter 11 的測試面向還沒有完全展開。

## 尚未完全對齊

### 1. bootstrap 仍是單一 builder function

[app.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/app.go) 目前是集中式 `NewApp(...)`。

這已經夠對應 Chapter 11 主旨，但如果要更進一步，可以再拆成：

- provider-style helper
- router builder
- adapter factory

不過這是可選的，不是目前的明顯缺口。

### 2. configuration injection 還很薄

[config.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/config.go) 目前只有：

- `SQLitePath`
- `HTTPAddr`

如果要再往 Chapter 11 後半段靠，可以考慮：

- environment-based config loading
- test config variants
- adapter-specific config injection

### 3. `notify_event` 仍是支線

目前 bootstrap 還會組：

- websocket adapter
- kafka adapter

這些不是 Chapter 11 CDI 主線，但因為它們存在於 app graph 裡，會讓 bootstrap 看起來比書中的主線更寬。

## 判斷

如果標準是：

- lifecycle control 是否集中
- ports/use cases/adapters 是否可被一致地組裝
- app 是否能被整體建起來再驗證

那目前 Go 版 **已經大致對齊 Chapter 11 主旨**。

如果標準是：

- 真正的 CDI beans
- annotation-driven injection
- container-managed scopes
- Cucumber-style acceptance tests

那目前 Go 版 **沒有對齊，但也不應該為了模仿而硬引入**。

## 建議

Chapter 11 對 Go 版目前最合理的處理方式是：

1. 把這章視為「已在 Chapter 10 bootstrap 基礎上大致完成」
2. 如需再補，只優先考慮：
   - 更高層 integration tests
   - 更清楚的 config/provider 切分
3. 不引入 DI container，不做 CDI 形式模仿
