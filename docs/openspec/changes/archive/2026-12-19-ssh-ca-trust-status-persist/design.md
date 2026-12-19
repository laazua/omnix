# Design

## Context

见 `proposal.md`。当前信任配置结果只在 `ReleaseAuth.vue` 的 `trustLast` 内存态中，后端不保存。

## Goals / Non-Goals

**Goals:**
- 持久化每个资源最近一次信任配置结果。
- 弹窗打开时回显状态，刷新/重启后仍可见。

**Non-Goals:**
- 不做实时 SSH 探测，不验证主机当前实际配置是否仍存在。
- 不改动信任安装逻辑（sshd 配置/回滚/权限）。

## Decisions

- **存储**：新增表 `release_ssh_ca_trust_status`（`resource_id` 唯一键，`status`、`message`、`host`、`name`、`updated_at`、`updated_by`），通过 store migration 创建（SQLite/PG）。
- **写入**：`POST /api/release/ssh-ca-trust` 每处理完一个目标主机即 upsert 该资源状态（成功/失败）；保持现有响应结构不变。
- **查询**：新增 `GET /api/release/ssh-ca-trust/status`（`system.credentials`）返回资源状态列表/映射，供前端标记展示。
- **前端**：`openTrust()` 并行加载公钥、资源列表、历史状态；`trustStatusMap` 由持久化状态初始化，执行后合并最新结果。
- **语义**：UI 文案保持“已配置/上次失败”记录语义，不宣称实时状态。

## Risks / Trade-offs

- [记录可能过期] → 明确为“上次配置结果”；后续可加时间展示/重新配置。
- [资源被删除后的孤儿记录] → 按 resource_id 记录即可；查询时前端仅对现有资源显示，可后续清理。

## Migration Plan

- 启动时自动建表/兼容已有库；无数据回填。

## Open Questions

<!-- None. -->
