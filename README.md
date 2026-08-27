# 实验仪器校准协同服务

该服务帮助实验室管理员登记仪器、编排校准计划，并让维护工程师确认维护事件。服务使用内存存储，适合本地开发与流程验证。

## 运行

go run ./cmd/labd 启动服务。go build ./... 构建，go test ./... 执行测试。

## 接口

GET /health 返回健康状态。POST /instruments 登记仪器。POST /calibration-plans 创建计划。POST /maintenance-events 确认维护事件。
