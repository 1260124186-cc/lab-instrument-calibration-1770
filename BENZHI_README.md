# lab-instrument-calibration__004 Docker 交付说明

基于 Go 实现的实验仪器校准后端服务，一款后端服务，处理实验仪器登记、校准计划编排与维护事件确认。

## 项目概览
- 该服务帮助实验室管理员登记仪器、编排校准计划，并让维护工程师确认维护事件。服务使用内存存储，适合本地开发与流程验证。
- Go module: `lab-instrument-calibration`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/labd
```

## Docker 构建

```bash
./build_benzhi_docker.sh lab-instrument-calibration__004-benzhi linux/amd64
docker run --rm -it lab-instrument-calibration__004-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `18094`
