# Chapter 14 Consistency Check

## 結論

目前 Go 版 **已大致對齊 Chapter 14 的 cloud deployment 主線**，但還保留少數和書中 deployment shape 有意識的差異。

也就是：

- application/runtime entrypoint：已有基礎
- containerization / Kubernetes deployment：已成形

## 對照基準

這次對照的 Chapter 14 主線是：

- 準備 Docker image
- 建立 Dockerfile
- 建立 Kubernetes objects
- 在 minikube 部署

來源：
- [O’Reilly Chapter 14 TOC](https://www.oreilly.com/library/view/designing-hexagonal-architecture/9781837635115/B19777_FM.xhtml)
- [Packt Chapter 14 chapter page](https://subscription.packtpub.com/book/programming/9781837635115/17/ch17lvl1sec20/chapter-14-setting-up-dockerfile-and-kubernetes-objects-for-cloud-deployment)

對照的 Go 版主要是：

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

## 已對齊

### 1. 有明確 app entrypoint

目前 Go 版已有：

- [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/app/main.go)

這代表系統已經有單一可啟動的 server entrypoint，可作為 container runtime 的 process。

### 2. 有 bootstrap/composition root

目前 Go 版已有：

- [app.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/app.go)
- [config.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/config.go)

這代表 deployment config 至少有明確注入點，不需要把 container/deploy concerns 混進 application 或 framework adapters。

### 3. 預設 runtime port 已明確

[config.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/config.go) 目前預設：

- `HTTPAddr = ":8080"`

這和 container / k8s service wiring 已經有基本對齊點。

### 4. 已有正式 Dockerfile

目前 Go 版已有：

- [Dockerfile](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/Dockerfile)

而且已驗證可 build 成 production image。

### 5. 已有最小必要的 Kubernetes objects

目前 Go 版已有：

- [configmap.yaml](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/k8s/configmap.yaml)
- [secret.yaml](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/k8s/secret.yaml)
- [deployment.yaml](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/k8s/deployment.yaml)
- [service.yaml](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/k8s/service.yaml)

這和書中 Chapter 14 的 deployment 主線已對齊大半。

### 6. ConfigMap / Secret 真的接到 runtime config

目前：

- [config.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/internal/bootstrap/config.go)
- [main.go](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/topologyinventory/cmd/app/main.go)

已改成：

- 先讀 `config/config.yaml`
- 再用 env override

目前 env override 包含：

- `TOPOLOGYINVENTORY_HTTP_ADDR`
- `TOPOLOGYINVENTORY_SQLITE_PATH`
- `TOPOLOGYINVENTORY_APP_SECRET`

所以 k8s config objects 不是擺設。

## 刻意差異

### 1. Go 不會有 uber `.jar` / native executable 雙軌

Java Chapter 14 會處理：

- uber `.jar`
- native executable

Go 版不需要這兩條並行 artifact 路徑，因為編譯後的 Go binary 已經天然更接近 executable artifact。

### 2. `secret.yaml` 是最小 placeholder

Go 版目前保留：

- `TOPOLOGYINVENTORY_APP_SECRET`

它主要是對齊 deployment artifact shape，不代表系統目前已有重度 secret-driven runtime behavior。

## 尚未完全對齊

### 1. 現有 `docker-compose.yml` 不是 Chapter 14 主線

[docker-compose.yml](/Users/bennycheng/Code/SideProjects/go-designning-hexagonal-arch/docker-compose.yml) 目前只是在管理：

- Kafka
- Kafka UI

它不是 topologyinventory app 的 deploy artifact，也不能替代 Dockerfile / k8s manifests。

### 2. `database.yaml` 刻意缺席

書裡有：

- `k8s/database.yaml`

Go 版目前沒有，因為這章 deployment choice 已鎖定：

- SQLite
- `emptyDir`

也就是說，Go 版沒有獨立 database workload。

### 3. 還沒有 deploy smoke path

目前沒有：

- local run via image
- minikube deployment docs
- deployment verification flow

## 判斷

如果標準是：

- app 是否已可作為單一 server process 啟動
- bootstrap/config 是否已可承接 deployment wiring
- Dockerfile / k8s artifact 是否存在

那目前 Go 版 **已大致對齊 Chapter 14 主線**。

如果標準是：

- Dockerfile
- Kubernetes objects
- cloud deployment artifact
- deploy verification path
- `database.yaml` 也必須存在
- Java artifact shape 也要完全照搬

那目前 Go 版 **還沒完全一模一樣**。

## 建議

Chapter 14 對 Go 版目前最合理的下一步是：

1. 決定要不要補 local image run smoke path
2. 決定要不要補 minikube deploy docs
3. 在文件中明確記錄 `database.yaml` 缺席是刻意差異
