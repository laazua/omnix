# Proposal

## Why

当前主机凭证仅支持手工录入密码/私钥/已签名证书（`ssh_cert`），不支持由 CA 自动签发与短期轮换。根/签发私钥若放在 Omnix（外网）侧会扩大泄露面；同时 CA 签发服务部署在内网、Omnix 在外网，无法直连调用。

## What Changes

- 新增 SSH 凭证认证方式 `ssh_ca_agent`（保留现有 `password`/`private_key`/`ssh_cert` 手工模式不变）：凭据保存 CA 签发元数据（模式 user/host、principals、TTL 等），不保存 CA 私钥、不手填证书。
- 发布任务执行 Ansible（`ansible_host`）时，若凭据为 `ssh_ca_agent`：Omnix 生成临时 SSH 密钥对，创建签发请求并等待内网 CA agent 出站拉取后回传签名证书；校验通过后使用临时证书执行，任务结束清理临时材料。
- 新增签发请求记录与内部接口：内网 CA agent 通过出站 HTTPS（独立 token 鉴权）`pull` 待签请求、`result` 回传证书/失败；请求幂等、可审计、超时失败不降级。
- 前端认证管理支持配置 `ssh_ca_agent`（模式/主体/TTL 等），不展示/不要求录入 CA 私钥或证书内容。
- 约束：Omnix 不持有 CA 私钥；CA 服务（含持有 Intermediate CA 的签发与出站 worker）为独立内网服务，本变更仅定义 Omnix 侧契约与集成。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `release-management`: 新增 `ssh_ca_agent` 凭证模式与“内网 agent 出站拉取签发”执行流程（签发请求生命周期、超时/失败/审计约束）；保持现有凭证与执行行为兼容。
- `web-frontend`: 认证管理页面支持创建/编辑 `ssh_ca_agent` 凭证并展示其元数据（不回显敏感信息）。

## Impact

- 后端：`internal/domain/release.go`（凭证类型/字段）、`internal/store/release.go` 与迁移（凭证 meta/签发请求表）、`internal/httpapi/release.go`/`internal/httpapi/handlers.go`（凭证校验、内部 agent pull/result API）、`internal/releaseexec/exec.go`（签发等待+临时证书执行）、测试（store/httpapi/releaseexec，含竞态/超时）。
- 前端：`web/src/api/client.ts`、`web/src/views/ReleaseAuth.vue`（表单与展示）。
- 外部依赖/系统：独立内网 CA 签发服务（本仓库不实现）；需约定 agent token 配置与网络可达（内网可出站访问 Omnix）。
- 安全：CA Root 离线、Intermediate 在内网 CA；Omnix 不落 CA 私钥；签发短 TTL、幂等、审计、超时失败。
