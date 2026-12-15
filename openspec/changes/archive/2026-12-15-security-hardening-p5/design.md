# Design

## Context

见 `proposal.md`（Why）。P1 已为主服务加超时，但 sandbox 入口未覆盖；P2 已让 sandbox 凭据空值 fail-closed，但默认密码/监听与随机数失败仍有缺口。

## Goals / Non-Goals

**Goals:**
- 移除仅凭 CI 成功自动合并 PR 的路径。
- 固定 workflow action 到 commit SHA。
- sandbox 默认本地监听、拒绝不安全默认密码、随机数失败 fail-closed。
- sandbox HTTP server 增加超时。

**Non-Goals:**
- 引入新的部署平台。
- 改造业务 CI 逻辑（仅安全门禁）。

## Decisions

### 1) 合并策略
- **选择**：删除或禁用 `pr-automation.yml` 的自动合并步骤；保留/不保留自动开 PR 视现有需求（本次倾向移除 auto-merge 行为，最小且明确）。
- **原因**：直接消除无人工审批合并路径。

### 2) Action pinning
- **选择**：将 `ci.yml`/`auto-pr.yml` 中 actions 固定到对应版本的 commit SHA，并在注释标注版本。
- **原因**：防止可变 tag 被替换。

### 3) Sandbox 默认安全
- **选择**：默认地址改为 `127.0.0.1:8793`；拒绝空密码和已知默认密码 `admin123`；会话 token 生成检查 `rand.Read` 错误，失败则不登录。
- **原因**：fail-closed，符合审计建议。

### 4) Sandbox 超时
- **选择**：sandbox main 使用 `http.Server` 设置超时。

## Risks / Trade-offs

- [移除自动合并后需要人工合并] → 这是期望行为。
- [默认地址变更] → 文档说明；需要远程访问时显式设置地址。

## Migration Plan

- 更新 README/示例。
- 验证：`go test ./internal/cloudsandbox -count=1`，`make fmt vet test`。

## Open Questions

- 无。
