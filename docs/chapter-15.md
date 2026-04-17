# Chapter 15

## 標題

Comparing Hexagonal Architecture with Layered Architecture

## 概述

Chapter 15 的主線不是繼續在 `topologyinventory` 上新增新的 domain/application/framework artifact，而是把兩種架構風格放在一起比較：

- hexagonal architecture
- layered architecture

這章目前可確認的重點是：

- 提供一個 hexagonal sample
- 提供一個 layered sample
- 以相同技術基底比較兩種架構風格
- 比較兩種架構在依賴方向、測試方式、耦合度上的差異

來源：
- [Chapter 15 README](/tmp/packt-hex-13/Chapter15/README.md)
- O’Reilly 第二版 Chapter 15 目錄：<https://www.oreilly.com/library/view/designing-hexagonal-architecture/9781837635115/B19777_FM.xhtml>

## 目前可確認的 Java Chapter 15 主線

目前可確認這章在 Java/Quarkus 會往這些地方走：

1. 準備 `hexagonal` sample
2. 準備 `layered` sample
3. 用相同的 runtime/testing 基礎比較兩種架構

也就是說，Chapter 15 是一章 **架構比較章節**，不是前面 `topologyinventory` 逐步演化線的延長。

## 目前 Go 版對照

目前 Go 版已有：

- [topologyinventory](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory)

而且這個 repo 明確是沿著：

- domain
- application
- framework
- bootstrap

這條 hexagonal 路線演進。

目前 repo 內沒有：

- `layered/` 對照 sample
- 第二套和 hexagonal 並列的架構實驗專案

## 初步判斷

對 Go 版來說，Chapter 15 不應該直接改壞現在的 `topologyinventory` 結構，因為這章不是在要求把現有 hexagonal sample 改成 layered。

比較合理的對齊方式是：

- 先承認目前 repo 對應的是 Chapter 15 裡的 `hexagonal` 那一邊
- 先做 comparison note
- 再決定要不要另外補一個最小的 `layered` sample

## 下一步建議

我建議 Chapter 15 先做：

1. Chapter 15 consistency check
2. 明確寫出目前 Go repo 對應的是 `hexagonal` side
3. 再決定這章是否要另外新增 `layered` comparison sample

目前 code 對照情況可參考：

- [chapter-15-consistency-check.md](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/docs/chapter-15-consistency-check.md)
