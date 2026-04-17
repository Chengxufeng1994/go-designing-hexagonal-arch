# Chapter 15 Consistency Check

## 結論

目前 Go 版 **只對齊 Chapter 15 的 hexagonal side**，**還沒有 layered side 的對照 sample**。

也就是：

- hexagonal architecture side：已存在
- layered architecture side：尚未實作

## 對照基準

這次對照的 Chapter 15 主線是：

- `hexagonal` sample
- `layered` sample
- 比較兩者差異

來源：
- [Chapter 15 README](/tmp/packt-hex-13/Chapter15/README.md)
- [hexagonal application.properties](/tmp/packt-hex-13/Chapter15/hexagonal/src/main/resources/application.properties)
- [layered application.properties](/tmp/packt-hex-13/Chapter15/layered/src/main/resources/application.properties)

對照的 Go 版主要是：

- [topologyinventory](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory)

## 已對齊

### 1. 已有完整 hexagonal sample

目前 Go 版已有：

- domain
- application
- framework
- bootstrap

而且前面 Chapter 06 到 Chapter 14 已經把這條 hexagonal 主線完整收出來。

### 2. hexagonal side 已具備可運行、可測試、可部署的基礎

目前 Go 版已有：

- app bootstrap
- REST input adapters
- sqlite output adapters
- Dockerfile
- k8s manifests

所以如果只看 Chapter 15 的 `hexagonal` sample，Go 版已經有足夠成熟的對應物。

## 尚未完全對齊

### 1. 還沒有 layered side sample

書裡 Chapter 15 不是只有 hexagonal sample，還有：

- `layered`

目前 Go repo 沒有第二套 layered 對照專案。

### 2. 還沒有 comparison artifact

目前 Go repo 沒有：

- hexagonal vs layered 的對照文件
- layered sample 的測試與比較

所以這章目前還不能說「完全對齊」，只能說：

- 已經擁有 hexagonal half
- 尚未實作 layered half

## 判斷

如果標準是：

- Go repo 是否有一套成熟的 hexagonal system

那目前 Go 版 **已對齊 Chapter 15 的一半**。

如果標準是：

- 是否同時有 hexagonal 與 layered 兩套 sample 可比較

那目前 Go 版 **還沒完全對齊**。

## 建議

Chapter 15 對 Go 版目前最合理的下一步是：

1. 先決定這章要不要另外補一個最小 layered sample
2. 如果不補 code，至少保留 comparison note，明確說明目前 repo 對應的是 `hexagonal` side
