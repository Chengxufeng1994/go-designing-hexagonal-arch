# Chapter 14

## 標題

Setting Up Dockerfile and Kubernetes Objects for Cloud Deployment

## 概述

Chapter 14 的主線不是再改 domain、application、input adapters 或 output adapters，而是把系統包成可部署到雲端環境的 artifact。

這章目前可確認的重點是：

- 準備 Docker image
- 建立 Dockerfile
- 準備 uber `.jar` 與 native executable 兩種 image 路徑
- 建立 Kubernetes objects
- 檢查 Kubernetes 的主要物件
- 配置系統所需的 deployment/service/config
- 在 minikube 上部署

來源：
- O’Reilly 第二版 Chapter 14 目錄：<https://www.oreilly.com/library/view/designing-hexagonal-architecture/9781837635115/B19777_FM.xhtml>
- Packt Chapter 14 章節頁：<https://subscription.packtpub.com/book/programming/9781837635115/17/ch17lvl1sec20/chapter-14-setting-up-dockerfile-and-kubernetes-objects-for-cloud-deployment>

## 目前可確認的 Java Chapter 14 主線

目前可確認這章在 Java/Quarkus 會往這些地方走：

1. 準備 Docker image
2. 建立 uber `.jar` image
3. 建立 native executable image
4. 建立 Kubernetes objects
5. 檢查 Deployment / Service / ConfigMap 等主要物件
6. 在 minikube 上部署

也就是說，Chapter 14 會把前面 Chapter 10 到 Chapter 13 已完成的 hexagonal system，進一步收成可 containerize、可 cluster deploy 的 cloud deployment artifact。

## 目前 Go 版對照

目前 Go 版已有：

- [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/app/main.go)
- [app.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/app.go)
- [config.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/config.go)
- [config.yaml](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/config/config.yaml)
- [Makefile](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/Makefile)
- [Dockerfile](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/Dockerfile)
- [configmap.yaml](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/k8s/configmap.yaml)
- [secret.yaml](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/k8s/secret.yaml)
- [deployment.yaml](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/k8s/deployment.yaml)
- [service.yaml](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/k8s/service.yaml)
- [docker-compose.yml](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/docker-compose.yml)

目前是：

- 有 app entrypoint
- 有 bootstrap layer
- 預設 HTTP port 是 `:8080`
- runtime config 走 `config.yaml + env override`
- 有 multi-stage production Dockerfile
- 有最小必要的 k8s objects
- SQLite 在 deployment 內走 `emptyDir`
- repo root 有 Kafka 的 `docker-compose.yml`

但目前還沒有：

- minikube deploy docs 或 smoke path
- `database.yaml`

## 初步判斷

對 Go 版來說，Chapter 14 不應該硬模仿 Quarkus 的 uber `.jar` / native executable 產物形式。

比較合理的對齊方式是：

- 用 Go binary 對應 Java 的 executable artifact
- 建立一份正式的 `Dockerfile`
- 建立最小必要的 Kubernetes manifests
- 讓 bootstrap/config 走 `config.yaml + env override`
- 補 deployment-level 文件與 smoke path

## 下一步建議

我建議 Chapter 14 先做：

1. 補 Chapter 14 consistency check
2. 在文件中明確記錄 `database.yaml` 缺席是刻意差異
3. 視需要補本地 image run / minikube smoke path
4. 再決定是否要補部署操作說明

目前 code 對照情況可參考：

- [chapter-14-consistency-check.md](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/docs/chapter-14-consistency-check.md)
