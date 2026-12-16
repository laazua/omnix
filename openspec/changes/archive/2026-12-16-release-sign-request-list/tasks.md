# Tasks

## 1. 后端查询与 API

- [x] 1.1 在 `internal/store` 增加 SSH CA 签发请求只读列表查询（支持 status/task_id/limit 过滤，按 id 倒序）；验证：store 测试覆盖过滤、排序、空结果，且不依赖证书内容字段。
- [x] 1.2 在 `internal/httpapi` 增加 `GET /api/release/sign-requests`（复用 `system.credentials` 权限），响应 DTO 不包含 `certificate`/`public_key`；验证：API 测试覆盖鉴权、状态过滤、响应不含敏感字段。

## 2. 前端只读查看

- [x] 2.1 在发布管理/认证管理页面增加签发记录只读列表（状态/关联任务/凭证/模式/TTL/主体摘要/请求人/错误/时间），不展示证书与公钥；验证：`make web` 通过，手工检查列表渲染与空状态。

## 3. 验证

- [x] 3.1 运行 `make fmt vet test`（必要时补相关包 race）；验证：全部通过。

## Workflow follow-up

- 实现完成后按 OpenSpec 流程归档本 change，并同步主 spec（`release-management`、`web-frontend`）。
