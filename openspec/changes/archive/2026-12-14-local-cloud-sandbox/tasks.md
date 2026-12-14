# Tasks

## 1. 沙盒云同步

- [x] 1.1 在 `internal/cloud` 实现 sandbox mock provider/registry（aliyun/tencent/aws 各返回稳定样例实例）。验证：`go test ./internal/cloud/...`。
- [x] 1.2 在应用启动/同步器构造中支持 `OMNIX_CLOUD_MODE=sandbox` 启用 mock registry，默认保持真实 provider。验证：`go test ./internal/app/... ./internal/httpapi/...`。

## 2. 沙盒启动与数据

- [x] 2.1 新增 sandbox 启动脚本与 `make sandbox`：独立 `.sandbox-cloud/`、DB、端口、actions 配置。验证：本地启动后可登录。
- [x] 2.2 预置/文档化三家云账号与演示步骤（同步、指定账号同步、导入、工单、动作）。验证：README/脚本说明完整。

## 3. 验证

- [x] 3.1 新增测试覆盖 sandbox registry 三 provider 与指定账号同步。验证：`go test ./...`。
- [x] 3.2 运行 `make fmt vet test web`；如有 e2e 影响则跑 `make e2e`。

## Workflow follow-up

- 归档时同步 `local-cloud-sandbox` 与 `cloud-resource-sync` 主 spec，并补 README 说明。
