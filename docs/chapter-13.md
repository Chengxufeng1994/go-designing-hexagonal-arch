# Chapter 13

## 標題

Persisting Data with Output Adapters and Hibernate Reactive

## 概述

Chapter 13 的主線不是再改 domain、application 或 input adapters，而是把 framework output adapters 正式收成 Quarkus 的 Hibernate Reactive / Panache 風格。

這章目前可確認的重點是：

- 介紹 Hibernate Reactive 與 Panache
- 啟用 output adapter 的 reactive behavior
- 設定 reactive data source
- 設定 persistence entities
- 實作 reactive repository classes
- 實作 reactive output adapters
- 測試 reactive output adapters

來源：
- O’Reilly 第二版 Chapter 13 目錄：<https://www.oreilly.com/library/view/designing-hexagonal-architecture/9781837635115/>
- O’Reilly TOC：<https://www.oreilly.com/library/view/designing-hexagonal-architecture/9781837635115/B19777_TOC_ePub.xhtml>
- Packt 書頁：<https://www.packtpub.com/en-us/product/designing-hexagonal-architecture-with-java-9781837635115?type=print>

## 目前可確認的 Java Chapter 13 主線

目前可確認這章在 Java/Quarkus 會往這些地方走：

1. Hibernate Reactive 與 Panache
2. reactive data source configuration
3. reactive persistence entities
4. reactive repository classes
5. router management reactive output adapter
6. switch management reactive output adapter
7. reactive output adapter tests

也就是說，Chapter 13 會把前面 Chapter 08 的 output adapters，從一般 persistence adapter 再往 Quarkus reactive persistence runtime 推進。

## 目前 Go 版對照

目前 Go 版已有：

- [router_management_sqlite_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/router_management_sqlite_adapter.go)
- [switch_management_sqlite_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/switch_management_sqlite_adapter.go)
- [router_management_dao.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/dao/router_management_dao.go)
- [switch_management_dao.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/dao/switch_management_dao.go)
- [sqlite_store.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/sqlite_store.go)
- [router_sqlite_mapper.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/mappers/router_sqlite_mapper.go)
- [router_record.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/data/router_record.go)
- [switch_record.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/data/switch_record.go)
- [network_record.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/sqlite/data/network_record.go)

目前是：

- sqlite
- imperative persistence
- adapter + dao + mapper + data record split
- router management output adapter
- switch management output adapter
- adapter-level sqlite tests

## 初步判斷

對 Go 版來說，Chapter 13 不應該硬模仿 Hibernate Reactive 或 Panache API。

比較合理的對齊方式是：

- 保留 sqlite 作為 persistence backend
- 保留 `application/ports/output` 當 repository-like contract
- 在 framework sqlite 內用 `dao` 承接 SQL/query/write 細節
- 檢查 output adapter、dao、mapper、data record 的責任是否夠清楚
- 確認 router/switch 兩條 output adapter 的 method 集合、順序、責任是否貼近書
- 補齊 output adapter 測試
- 如果要對應 reactive 章節精神，優先考慮 async boundary / persistence abstraction，而不是硬做假的 reactive API

## 下一步建議

我建議 Chapter 13 先做：

1. Chapter 13 consistency check
2. 逐檔比對 Java 的 reactive output adapter / repository / entity 結構
3. 讓 Go 版 sqlite output 明確收成 `adapter -> dao -> mapper/data`
4. 再決定這章剩下的是測試/文件收尾，還是還有 method semantics 要修

目前 code 對照情況可參考：

- [chapter-13-consistency-check.md](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/docs/chapter-13-consistency-check.md)
