# Tasks

## 1. 云账号 endpoint
- [x] 1.1 CloudAccount 模型/DB/存储/API 增加可选 `endpoint` 字段（兼容迁移）。验证：`go test ./internal/store/... ./internal/httpapi/...`。
- [x] 1.2 前端云账号页支持 endpoint 输入/展示。验证：`npm -C web run build`。

## 2. endpoint 同步
- [x] 2.1 provider 在 endpoint 非空时通过 HTTP JSON 获取实例（aliyun/tencent/aws 通用）。验证：`go test ./internal/cloud/...`。
- [x] 2.2 接入同步链路并补测试。验证：`go test ./...`。

## 3. 独立云平台沙盒
- [x] 3.1 新增 `cmd/cloud-sandbox`：登录、三平台切换、实例 CRUD Web 页面与存储。
- [x] 3.2 提供 mock API 供 Omnix 同步；新增启动脚本/Make 目标与 README。

## 4. 验证
- [x] 4.1 端到端手工 smoke：沙盒建数据 -> Omnix 配置 endpoint 账号 -> 同步 -> 资源/工单/动作操作。
- [x] 4.2 运行 `make fmt vet test web`（必要时 e2e）。

## Workflow follow-up
- 归档时同步 `mock-cloud-console`、`cloud-accounts`、`cloud-resource-sync` 主 spec。
