# Tasks

## 1. 数据层与加密

- [x] 1.1 新增 `cloud_account` 表迁移（CREATE TABLE IF NOT EXISTS）与模型/CRUD（含 regions JSON、enabled）
- [x] 1.2 实现 secret 加密/解密（AES-256-GCM，密钥由 `OMNIX_ENCRYPTION_KEY` 经 SHA-256 派生）；未配置密钥时写入报明确错误
- [x] 1.3 实现 access_key_id 掩码与响应脱敏（不返回 secret/nonce/ciphertext）

## 2. Provider 抽象与阿里云适配器

- [x] 2.1 定义 `CloudProvider` 接口、`CloudInstance` 归一化结构与 provider 注册表；未知/未实现 provider 返回明确错误
- [x] 2.2 实现阿里云 ECS 适配器（按账号凭证+区域拉取实例并归一化），复用现有状态映射

## 3. API 与前端

- [x] 3.1 新增 `/api/cloud-accounts` CRUD 接口（admin only），校验 provider/regions/必填项；编辑时 secret 为空=不更新
- [x] 3.2 新增前端云账号管理页（列表/新建/编辑/删除/启停），secret 不回显，区域支持逗号或换行输入
- [x] 3.3 在导航与路由中挂载页面（仅 admin 可见）

## 4. 测试与验证

- [x] 4.1 后端测试：加密解密 round-trip、未配置密钥拒绝、脱敏、CRUD 权限、provider 注册表/未实现 provider 错误
- [x] 4.2 运行 `go test ./...`、`make fmt vet test`、`make web`；按需补最小 E2E（admin 可创建账号、非 admin 被拒绝）
- [x] 4.3 运行 `make e2e`（或等价 CI 序列）确认回归通过

## Workflow follow-up

- 按项目流程人工审核 proposal/spec/design/tasks 后再 apply。
- 实现合并后归档本 change，同步主 spec。
