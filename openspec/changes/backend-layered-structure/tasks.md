# Tasks

## 1. domain/store 拆分

- [x] 1.1 抽离 `domain` 包：模型、常量、校验、错误、纯规则（从 `db.go`/相关文件迁移）
- [x] 1.2 抽离 `store` 包：SQLite open/init/migrate 与资源/用户/工单/云账号/日志仓储函数
- [x] 1.3 调整调用方与测试，保持行为不变并通过 `make fmt vet test race`

## 2. cloud/notify 拆分

- [x] 2.1 抽离 `cloud` 包：Provider 接口/注册表/aliyun/tencent/aws 适配器与同步逻辑
- [x] 2.2 抽离 `notify` 包：到期汇总、通道发送、去重与调度
- [x] 2.3 迁移相关测试并通过 `make fmt vet test race`

## 3. httpapi/service 与装配收敛

- [ ] 3.1 抽离 `httpapi`（路由/session/handlers）与必要的 `service` 编排
- [ ] 3.2 收敛 `internal/app` 为启动装配，更新 `cmd/omnix` 引用
- [ ] 3.3 全量验证：`make fmt vet test race bench fuzz web e2e` 通过

## Workflow follow-up

- 按项目流程人工审核 proposal/spec/design/tasks 后再 apply。
- 实现合并后归档本 change，同步主 spec（backend-layered-structure）。
