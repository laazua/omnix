# Tasks

## 1. 后端存储与接口

- [ ] 1.1 `internal/store/diagnosis.go` 增加 `credential_id`（nullable）及读写兼容：旧连接无 credential_id 时仍可读旧 secret；新绑定不写 secret 副本。验证：store 测试覆盖新建绑定、旧连接兼容、凭证缺失/类型不匹配错误。
- [ ] 1.2 `internal/httpapi` 增加诊断凭证选项接口（`assistant.connection` 权限，仅元数据不含 secret，按类型过滤）；诊断连接创建/更新/执行按 A1/B1/C1 校验并取凭证。验证：API 测试覆盖权限、过滤、不泄露 secret、ssh_ca_agent/ssh_cert 拒绝、旧连接执行兼容。

## 2. 前端

- [ ] 2.1 `web/src/views/Assistant.vue` 连接表单改为选择认证管理凭证（按类型过滤），移除密钥手填；兼容展示旧连接。验证：`make web` 通过。

## 3. 验证

- [ ] 3.1 运行 `make fmt vet test`（必要时相关包 race）。验证：全部通过。

## Workflow follow-up

- 实现完成后归档本 change，并同步主 spec（`release-management`、`web-frontend`）。
