# Chapter 11

## 標題

Leveraging CDI Beans to Manage Ports and Use Cases

## 概述

Chapter 11 的主線不是新增新的 domain 或 application 行為，而是進一步利用 Quarkus CDI，把前面幾章已經建立好的：

- use cases
- input ports
- output ports
- framework adapters

交給 container 管理生命週期與注入。

這章的重點比較像是：

- 讓 Chapter 10 的 bootstrap / DI 更 framework-native
- 降低手動 wiring
- 補更完整的 runtime / acceptance-style tests

來源：
- O’Reilly Chapter 11：<https://www.oreilly.com/library/view/designing-hexagonal-architecture/9781837635115/B19777_11.xhtml>
- O’Reilly TOC：<https://www.oreilly.com/library/view/designing-hexagonal-architecture/9781837635115/B19777_TOC_ePub.xhtml>
- Packt 書頁：<https://www.packtpub.com/en-us/product/designing-hexagonal-architecture-with-java-9781837630714>

## 目前可確認的 Chapter 11 方向

目前可確認這章在 Java/Quarkus 的主線會往這些地方走：

1. 用 CDI beans 管理 ports / use cases
2. 讓 framework adapters 透過 container 注入，不再完全靠手動 bootstrapping
3. 補 Quarkus + Cucumber 一類的更高層 integration / acceptance testing

也就是說，Chapter 11 是把 Chapter 10 的 runtime wiring，再往 framework-native lifecycle 推進。

## 目前 Go 版對照

目前 Go 版已有：

- [internal/domain](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain)
- [internal/application](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application)
- [internal/framework](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework)
- [internal/bootstrap](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap)
- [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/app/main.go)

目前 lifecycle 與注入方式是：

- bootstrap package 負責手動 constructor wiring
- `main.go` 只負責啟動
- 沒有 DI container

## 和 Chapter 11 已接近的部分

1. ports / use cases / adapters 已經有清楚 constructor boundary
2. bootstrap layer 已經集中 runtime composition
3. 主要 runtime dependency graph 已經不是散落在各處

## 和 Chapter 11 不同的部分

1. 沒有 CDI / container-managed lifecycle  
Go 版目前還是 explicit constructor wiring。

2. 沒有 bean scope / framework-managed provider 機制  
目前沒有像 Quarkus 那樣的：
- application-scoped beans
- injectable providers
- annotation-based assembly

3. 還沒有 acceptance-style app tests 主線  
目前有 bootstrap integration tests，但還沒有像書中那樣明確往 Cucumber/acceptance 測試推進。

## 初步判斷

對 Go 版來說，Chapter 11 不應該硬引入 DI container 來模仿 CDI。

比較合理的對齊方式是：

- 保留 explicit wiring
- 檢查 bootstrap 是否已經足以扮演「container 替代物」
- 讓 Chapter 11 的主要價值轉成：
  - 更清楚的 provider/builder 切分
  - 更高層 integration tests

## 下一步建議

我建議 Chapter 11 先做：

1. consistency check
   - 判斷目前 bootstrap + constructors 是否已足夠對應 CDI intent
2. 再決定是否要補：
   - provider-style helper
   - app-level acceptance tests
   - configuration injection 的更清楚分層

目前 code 對照情況可參考：

- [chapter-11-consistency-check.md](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/docs/chapter-11-consistency-check.md)
