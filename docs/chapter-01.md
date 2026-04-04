# Chapter 01

## 概述

Chapter 01 介紹六角架構最核心的承諾：business logic 不應該依賴 delivery mechanism 或 persistence detail。書裡用三個主要區域來說明這件事：

- `domain`
- `application`
- `framework`

這個 Go 版本直接沿用章節中的術語，但將它們放在 `internal/` 底下，讓整體也符合一般 Go 專案的邊界習慣。

## 為什麼要 Hexagonal Architecture？

六角架構存在的目的，是避免 business rules 被框架、transport layer 或 persistence code 綁死。當一個系統的核心行為被 HTTP handler、ORM model 或 infrastructure class 包住時，真正的商業邏輯就會變得難測試、難重用，也難修改。

在這一章的範例裡，重要行為其實很簡單：找出符合特定 router type 的 routers。即使 use case 很小，架構仍然重要：

- domain 應該定義 router 是什麼
- application 應該定義 router 如何被查詢
- framework 只應該負責和外界互動

這樣的分離帶來三個實際好處：

- business logic 可以不依賴 stdin 或 file I/O 來測試
- adapter 可以被替換，而不用改核心邏輯
- 程式碼能清楚表達依賴方向是從外往內

## 技術需求

這個 Go 版 Chapter 01 的技術需求刻意保持很小：

- 在 domain 中建模 `Router`、`RouterType` 與 router selection rule
- 在 application layer 暴露 `RouterViewUseCase` 邊界
- 實作 input port，透過 output port 取得 routers
- 提供一個 stdin 形式的 input adapter
- 提供一個 file-style seeded data 的 output adapter
- 支援依照 router type 篩選 routers
- 全程保持依賴方向向內

## 回看軟體架構

當我們檢查這份實作是否真的符合 hexagonal architecture，重點不是命名，而是結構：

- domain 是否依賴 framework code
- use case 是否依賴 concrete adapter
- adapter 是否可以被替換而不用改 domain logic
- 依賴方向是否從 adapter -> application -> domain

在目前專案中，答案是符合預期的：

- domain 定義 router concepts 與 selection rules
- application boundary 以 use case interface 表達
- input port implementation 依賴 output port abstraction
- stdin 與 file adapter 都停留在 framework 邊界

## 理解 Hexagonal Architecture

理解這個架構最簡單的方法，就是沿著一個 request 流程走一次：

1. stdin adapter 從外界收到一個 router type
2. 它把這個輸入轉成 domain predicate
3. use case 接收這個 predicate 當作邊界輸入
4. input port 透過 output port 取得可用 routers
5. domain 負責篩出符合條件的 routers
6. 結果再透過 adapter 回傳出去

這就是 chapter 01 最核心的訊息：application core 不應該在乎輸入是來自 stdin、HTTP、message queue 還是 test，也不應該在乎 routers 是來自 file、database 還是 API。

## 架構對照

這本書在 chapter 01 的核心概念，對應到目前專案如下：

- `internal/domain/entity` 放 `Router` entity 與 router 相關 selection helpers
- `internal/domain/valueobject` 放 `RouterType`
- `internal/domain/service` 放跨 entity 的 domain behavior，例如 `RouterSearch`
- `internal/domain/policy` 先保留給後續章節使用
- `internal/application/usecases` 放 `RouterViewUseCase` interface
- `internal/application/ports/input` 放 `RouterViewInputPort` implementation
- `internal/application/ports/output` 放 `RouterViewOutputPort` interface
- `internal/framework/adapters/input/stdin` 放 stdin-oriented CLI adapter
- `internal/framework/adapters/output/file` 放提供 router data 的 file-style adapter
- `cmd/routercli` 負責在邊界處組裝這個最小 chapter 01 範例

依賴方向仍然是向內：

- input adapter 依賴 use case interface
- output adapter 實作 output port
- input port implementation 依賴 output port 與 domain logic
- domain 不依賴其他外層

## 專案結構

```text
go-designning-hexagonal-arch/
├── docs/chapter-01.md
├── docs/chapter-02.md
└── topologyinventory
    ├── cmd/routercli
    └── internal
        ├── application
        │   ├── ports
        │   │   ├── input
        │   │   └── output
        │   └── usecases
        ├── domain
        │   ├── entity
        │   ├── policy
        │   ├── service
        │   └── valueobject
        └── framework
            └── adapters
                ├── input
                │   └── stdin
                └── output
                    └── file
```

## 最小範例

這一章的範例，是透過 application use case 查詢特定 type 的 routers，並透過 output port 取得可用 routers。output adapter 採用 file-style seeded data，讓範例可以專注在 chapter 01 的邊界，而不是外部基礎設施。

可以把它理解成這條清楚的執行路徑：

1. `main` 將 CLI adapter、`RouterViewInputPort`、file adapter 組裝起來
2. CLI adapter 透過 `RouterViewUseCase` interface 傳入想查詢的 router type
3. `RouterViewInputPort` 透過 output port 取得 routers，再交給 domain 做篩選
4. file adapter 回傳目前可用的 routers

## 為什麼這樣的形狀適合 Go

這個結構避免了過度分層，但仍清楚表達架構：

- `internal/domain` 分開 entity、value object、policy、service
- `internal/application/usecases` 暴露 application boundary
- `internal/application/ports` 明確表達 inbound / outbound implementation point
- `internal/framework/adapters` 讓外部互動保持可替換
- `internal/` 讓這些 chapter-specific implementation package 不會變成 public API

對 chapter 01 來說，這個結構已經足夠接近書本，又不需要硬搬 Java packaging 到 Go。

## 總結

Chapter 01 的任務，是先把整個系統未來的邊界畫清楚。在這個 Go 版本中：

- domain 擁有 router concepts 與 selection rules
- application layer 定義 use-case boundary 與 port contracts
- framework layer 提供 stdin 與 file adapters
- `cmd/routercli` 負責最外層組裝

這份實作刻意很小，但已經足夠展示六角架構最重要的原則：infrastructure 應該支援 application，而不是反過來。

## 問題

讀完 chapter 01 後，可以用這些問題回顧：

1. 為什麼 router selection logic 應該放在 domain，而不是 framework layer？
2. 為什麼 stdin adapter 要先轉換輸入，再呼叫 use case？
3. 為什麼 input port 依賴 output port interface，而不是直接依賴 file adapter？
4. 如果未來把 output adapter 換成 PostgreSQL，哪些地方應該不需要改？
5. `RouterType` 是 business knowledge，還是 infrastructure detail？

## 延伸閱讀答案

一些 chapter 01 後常見的延伸回答如下：

- 如果之後加入 HTTP，它應該是一個新的 input adapter，而不是重寫 use case
- 如果之後加入 database persistence，它應該是同一個 output port 後面的另一個 output adapter
- 如果未來 filtering rule 變得更複雜，這些規則仍應留在 domain，因為它們描述的是 business selection logic
- 如果多種 delivery mechanism 需要共用同一個 use case，那 use-case interface 應該保持穩定，而 adapter 則可以變化

## 執行

```bash
cd topologyinventory
go run ./cmd/routercli
```

如果本地 sandbox 阻擋了 Go 預設 build cache，可以改用：

```bash
cd topologyinventory
GOCACHE=$(pwd)/.gocache go run ./cmd/routercli
```

## 測試

```bash
cd topologyinventory
go test ./...
```
