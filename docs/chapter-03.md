# Chapter 03

## 標題

Handling Behavior with Ports and Use Cases

## 概述

Chapter 03 的重點，不再是繼續把 domain model 變厚，而是把 application hexagon 的行為邊界整理清楚。這一章關注的是：

- 如何用 use case 表達應用程式行為
- 如何用 input port 實作 use case
- 如何用 output port 描述對外部資料的需求
- 如何在 application hexagon 中完成 wiring 與自動化

對目前這個 Go 專案來說，Chapter 03 的主線其實已經先做出來了。這份文件的目的，是把目前的 Go 實作和 Java repo 的 Chapter 03 對起來，並說明有哪些是刻意保留的 Go 差異。

## 技術需求

Chapter 03 在 Go 版中的技術需求可以整理成：

- 用 use case interface 表達 application behavior
- 用 input port implementation 承接 use case
- 用 output port interface 描述外部資料需求
- 讓 framework adapter 只做輸入轉換或資料供應
- 保持 application layer 不依賴 concrete infrastructure
- 在程式入口處完成 wiring

這一章的核心不是增加更多 domain 類型，而是讓行為與依賴方向更清楚。

## 用 Use Case 表達行為

在 Chapter 03，use case 是 application layer 對外宣告「這個系統可以做什麼」的方式。

目前 Go 專案對應檔案：

- [router_view_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/router_view_use_case.go)

目前定義是：

```go
type RouterViewUseCase interface {
	GetRouters(predicate entity.RouterPredicate) ([]entity.Router, error)
}
```

這個設計表達了幾件事：

- application layer 暴露的是「取得 routers」這個行為
- use case 本身不在乎輸入來自 CLI、HTTP 還是 test
- use case 回傳的是 domain entity，而不是 framework DTO
- Go 版多了一個 `error` 回傳，這是很自然的 Go 慣例

對照 Java repo：

- `RouterViewUseCase.java` 用 `List<Router> getRouters(Predicate<Router> filter);`

Go 版目前的差異只有兩點：

- Java 用 `Predicate<Router>`，Go 用 `entity.RouterPredicate`
- Java 不回傳 error，Go 會回傳 `([]entity.Router, error)`

這兩點都屬於合理的語言層差異，不影響章節概念。

## 用 Input Port 實作 Use Case

在這一章裡，input port 不是 interface，而是 use case 的具體實作。它位於 application layer，負責協調 domain 與 output port。

目前 Go 專案對應檔案：

- [router_view_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/router_view_input_port.go)

目前結構：

- `RouterViewInputPort` 持有 `RouterViewOutputPort`
- 同時持有 `RouterSearch`
- 在 `GetRouters(...)` 中：
  - 先呼叫 output port 取得 routers
  - 再交給 domain service `RouterSearch` 做篩選

對照 Java repo：

- `RouterViewInputPort.java` 也同樣實作 `RouterViewUseCase`
- 並依賴 `RouterViewOutputPort`
- 然後呼叫 `RouterSearch.retrieveRouter(...)`

Go 版和 Java 版的主要差異是：

- Java 版直接呼叫 static-style 的 `RouterSearch`
- Go 版把 `RouterSearch` 變成明確的依賴並注入進來

這是目前 Go 版的刻意調整。好處是：

- 依賴更明確
- 未來若 `RouterSearch` 變複雜，比較容易測試與替換

## 用 Output Port 處理外部資料

output port 描述的是 application 對外部資料來源的需求，而不是外部系統如何實作。

目前 Go 專案對應檔案：

- [router_view_output_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/output/router_view_output_port.go)

目前定義：

```go
type RouterViewOutputPort interface {
	FetchRouters() ([]entity.Router, error)
}
```

這個介面的重點在於：

- application 只知道自己需要 routers
- application 不知道資料來自 file、database、API 還是 mock
- concrete output adapter 留在 framework edge

對照 Java repo：

- `RouterViewOutputPort.java` 定義 `List<Router> fetchRouters();`

Go 版差異仍然是標準的：

- 增加 `error` 回傳

這使得 output adapter 在讀檔、連線、查詢失敗時有明確錯誤路徑。

## 用 Adapter 處理外部輸入與輸出

Chapter 03 雖然主軸是 application hexagon，但仍需要一個最小可運行例子來展示 ports 與 use cases 是如何被使用。

### Input Adapter

目前 Go 專案的 input adapter 是：

- [router_view_cli_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/stdin/router_view_cli_adapter.go)

它的責任是：

- 接收外部傳入的 router type
- 轉成 `RouterType`
- 再透過 `entity.FilterRouterByType(...)` 轉成 `RouterPredicate`
- 呼叫 `RouterViewUseCase`

這很符合 Chapter 03 的精神：

- adapter 負責輸入轉換
- use case 不處理 CLI 字串細節
- domain predicate 只在進到核心後才被使用

### Output Adapter

目前 Go 專案的 output adapter 是：

- [router_view_file_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/file/router_view_file_adapter.go)

它的責任是：

- 實作 `RouterViewOutputPort`
- 提供 routers 作為資料來源

目前是 file-style seeded data，而不是真的去讀 `testdata/routers.txt`。這表示：

- 概念上它已經是 output adapter
- 但在 Chapter 03 的「使用 output port 面對外部資料」這一點上，還可以再往真正 file-based 的版本前進

這也是目前 Go 版與完整章節實踐之間的一個可見 gap。

## 在 Application Hexagon 中自動化行為

Chapter 03 的另一個重點，是把 wiring 放回應該放的位置，也就是 application boundary 之外的組裝點。

目前 Go 專案的組裝在：

- [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/networkcli/main.go)

目前 wiring 流程是：

1. 建立 file output adapter
2. 建立 `RouterSearch`
3. 建立 `RouterViewInputPort`
4. 建立 stdin CLI adapter
5. 呼叫 adapter 的 `ObtainRelatedRouters("edge")`

這一段非常符合 Chapter 03 的 application hexagon 精神：

- 組裝發生在最外層
- application 內部不自己 new framework adapter
- framework adapter 也不主導 use case

換句話說，目前 Go 版雖然還是最小範例，但 wiring 的方向已經正確。

## 和 Java Repository 的完整對照

在完整掃描 Chapter 03 Java 目錄後，可以確認這一章不只有 `RouterView` 這條線，還包含一條更重要的 `RouterNetwork` use case。也就是說，Java 版 Chapter 03 實際上同時展示了：

- 查詢 routers 的行為
- 替 router 新增 network 的行為

### Chapter 03 Java 類別清單

已確認存在的 Java classes 包括：

- `dev.topologyinventory.App`
- `application.usecases.RouterViewUseCase`
- `application.usecases.RouterNetworkUseCase`
- `application.ports.input.RouterViewInputPort`
- `application.ports.input.RouterNetworkInputPort`
- `application.ports.output.RouterViewOutputPort`
- `application.ports.output.RouterNetworkOutputPort`
- `framework.adapters.input.stdin.RouterNetworkCLIAdapter`
- `framework.adapters.output.file.RouterViewFileAdapter`
- `framework.adapters.output.file.RouterNetworkFileAdapter`
- `domain.entity.Router`
- `domain.entity.Switch`
- `domain.service.RouterSearch`
- `domain.vo.RouterType`

另外，Chapter 03 也延續使用前一章已存在的 domain model 與 value objects，例如：

- `Network`
- `IP`
- `RouterId`
- `SwitchType`
- `SwitchId`

### Java -> Go 對照表

| Java class | 目前 Go 對應 | 狀態 | 備註 |
| --- | --- | --- | --- |
| `App` | [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/networkcli/main.go) | 已有 | Go 版目前以 `networkcli` 展示 router network 主流程 |
| `RouterViewUseCase` | [router_view_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/router_view_use_case.go) | 已有 | 主責任一致 |
| `RouterNetworkUseCase` | [router_network_use_case.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/usecases/router_network_use_case.go) | 已有 | add-network 行為邊界已建立 |
| `RouterViewInputPort` | [router_view_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/router_view_input_port.go) | 已有 | 主責任一致 |
| `RouterNetworkInputPort` | [router_network_input_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/input/router_network_input_port.go) | 已有 | add-network orchestration 已建立 |
| `RouterViewOutputPort` | [router_view_output_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/output/router_view_output_port.go) | 已有 | Go 版額外回傳 `error` |
| `RouterNetworkOutputPort` | [router_network_output_port.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/application/ports/output/router_network_output_port.go) | 已有 | fetch-by-id / save 邊界已建立 |
| `RouterNetworkCLIAdapter` | [router_network_cli_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/input/stdin/router_network_cli_adapter.go) | 已有 | 以四參數方式轉換 raw input |
| `RouterViewFileAdapter` | [router_view_file_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/file/router_view_file_adapter.go) | 部分對齊 | Go 版目前用 seeded data，不是真讀 `routers.txt` |
| `RouterNetworkFileAdapter` | [router_network_file_adapter.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/framework/adapters/output/file/router_network_file_adapter.go) | 已有 | 採獨立 in-memory sample store |
| `Router` | [router.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/entity/router.go) | 已有 | 已對齊大部分責任 |
| `Switch` | [switch.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/entity/switch.go) | 已有 | 已對齊大部分責任 |
| `RouterSearch` | [router_search.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/inventorycore/service/router_search.go) | 已有 | Go 版採注入用法 |
| `RouterType` | [router_type.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/domain/valueobject/router_type.go) | 已有 | typed string 版本 |

## 已一致的部分

目前和 Java repo 已經對齊的部分包括：

- `RouterViewUseCase` 作為 application behavior 邊界
- `RouterViewInputPort` 作為 use case implementation
- `RouterViewOutputPort` 作為外部資料需求 abstraction
- `RouterNetworkUseCase` 作為 add-network 行為邊界
- `RouterNetworkInputPort` 作為 add-network use case implementation
- `RouterNetworkOutputPort` 作為 fetch / save boundary
- `RouterNetworkCLIAdapter` 作為 raw input 轉換層
- `RouterNetworkFileAdapter` 作為 Chapter 03 的 sample output adapter
- `RouterSearch` 作為 application 與 domain 之間使用的 domain service
- input adapter 呼叫 use case，而不是直接碰 domain service
- output adapter 實作 output port，而不是被 application 綁死

## RouterNetwork 線

這條線的價值，不只是多一個功能，而是讓 Chapter 03 從只有 read path 的示範，變成同時有 read path 與 write path 的 application hexagon。現在 Go 版已經把這條線補起來，因此這一章能完整展示：

- use case 如何驅動會改變 state 的 domain service
- output port 如何同時承接 fetch 與 save
- input adapter 如何只做輸入轉換，而不碰 business rule

Go 版目前的落地方式是：

- `RouterNetworkUseCase` 直接暴露 `AddNetworkToRouter(routerID, network)`
- `RouterNetworkInputPort` 專心做 fetch -> operate -> save 的 orchestration
- `RouterNetworkOutputPort` 提供 `FetchRouterByID` 與 `SaveRouter`
- `RouterNetworkCLIAdapter` 負責把 raw string 轉成 `RouterID`、`IP`、`Network`
- `RouterNetworkFileAdapter` 在 Chapter 03 保留 `file` 命名，但實作上採 in-memory sample store，不急著做真實 file write
- [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/networkcli/main.go) 作為 Chapter 03 主入口
- [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/routercli/main.go) 保留 `RouterView` 基線

這樣做的好處是：

- 章節語意仍然對齊 Java repo
- Go 邊界比 Java sample 更清楚
- 後續 Chapter 04 之後要接 persistence 或其他 adapter 時，不需要把 Chapter 03 重做一次

## 刻意差異

目前和 Java repo 相比，保留的 Go 版差異包括：

1. `RouterViewOutputPort` 會回 `error`
   這是 Go 版合理差異，因為輸出邊界通常需要明確表示失敗路徑。

2. `RouterSearch` 採依賴注入方式進入 `RouterViewInputPort`
   Java 版較接近 static-style 呼叫，Go 版則保留明確依賴。

3. `RouterViewFileAdapter` 目前是 seeded data，不是真讀檔
   Java Chapter 03 的 `RouterViewFileAdapter` 已經會讀 `routers.txt`。

4. `RouterNetworkCLIAdapter` 保持四參數方法
   這是 Go 版為了 minimal diff 採用的簡化，沒有再包一層 request struct。

5. Go 版目前用 `cmd/networkcli` 展示 `RouterNetwork`，`cmd/routercli` 保留 `RouterView`
   這讓 `RouterNetwork` 與 `RouterView` 仍然是兩條清楚分離的示範線。

6. `RouterNetworkFileAdapter` 與 `RouterViewFileAdapter` 不共享 state
   這是刻意接受的教學取捨，兩者只共用 sample builder，不共用執行期資料。

## 已完成 / 待完成

### 已完成

- `RouterViewUseCase` 已建立
- `RouterViewInputPort` 已建立並實作 use case
- `RouterViewOutputPort` 已建立
- `RouterNetworkUseCase` 已建立
- `RouterNetworkInputPort` 已建立並實作 add-network use case
- `RouterNetworkOutputPort` 已建立
- `RouterNetworkCLIAdapter` 已建立
- `RouterNetworkFileAdapter` 已建立
- stdin adapter 已能呼叫 use case
- file-style output adapter 已能提供 routers
- `cmd/networkcli` 與 `cmd/routercli` 已完成目前專案的對外入口 wiring
- application 到 domain 的依賴方向已清楚
- `RouterView` 與 `RouterNetwork` 兩條 Chapter 03 主線都已存在於 Go 專案中
- `RouterNetworkCLIAdapter` 已補輸入驗證測試
- `RouterNetworkInputPort` 已補 orchestration 測試

### 待完成

- `RouterViewFileAdapter` 尚未真正從 `routers.txt` 讀資料
- 尚未補上更完整的 command-level smoke test，目前驗證基線仍是 `go test ./...`

## 總結

Chapter 03 的重點是：用 use case 表達系統行為，並用 ports 把 application core 和外界互動切開。

對目前這個 Go 專案來說，最大的好消息是：

- Chapter 03 的主線已經完整了
- 架構方向沒有偏
- 真正剩下的，不是重構 application layer，而是決定 demo 與 persistence 要不要再往下一章延伸

也就是說，這一章在 Go 版裡現在已經不只是「整理與對齊」，而是完成了書中想強調的 read path + write path application hexagon。

## 問題

讀完這一章後，可以用這些問題做回顧：

1. 為什麼 use case 應該先表達行為，再去決定 input/output adapter？
2. 為什麼 input port 是 use case 的實作，而不是 adapter 的一部分？
3. 為什麼 output port 不應該知道資料來自 file、database 還是 API？
4. Go 版在 output port 加上 `error`，這是語言差異，還是設計差異？
5. 如果下一章要加入更多 use case，現有 application structure 是否足夠承接？
