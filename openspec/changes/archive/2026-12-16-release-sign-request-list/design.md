# Design

## Context

见 `proposal.md` - Why。现状：`release_sign_request` 已落库（`internal/store/release_sign.go`），仅有 agent pull/result 接口与 Get/Pull/Submit 方法；无列表查询、无 HTTP 查询 API、无前端页面。证书与公钥属于敏感材料，不应出现在排障列表中。

## Goals / Non-Goals

**Goals:**
- 提供只读签发记录查询 API（按状态/可选任务过滤，分页/限量）。
- 提供前端只读查看入口（系统管理/发版管理内），展示状态与排障信息。
- 响应/页面不暴露 `certificate`、`public_key`。

**Non-Goals:**
- 不提供证书下载、重签、手工审批/重试。
- 不改变 agent pull/result 契约与签发流程。
- 不做复杂审计报表。

## Decisions

- **API 形态**：`GET /api/release/sign-requests?status=&task_id=&limit=`，复用 `system.credentials` 权限（与凭证管理一致）。返回字段不含 `certificate`/`public_key`（DTO/显式清空）。
  - 备选：挂到任务详情下。单独列表更便于全局排障，任务过滤作为参数。
- **Store**：新增 `ListReleaseSignRequests(filter)`，按 `id desc`，默认 limit（如 100）上限保护；SQL 只选元数据字段或查询后不暴露敏感字段。
  - 备选：复用 PullPending 语义（不合适，Pull 会改状态/用途不同）。
- **前端**：在“认证管理”页增加签发记录区块/抽屉列表（最小改动，不新造复杂路由）；展示状态、模式、关联 task/run/credential、主体摘要（数量或脱敏显示）、TTL、请求人、错误、时间。
  - 备选：独立菜单页（范围偏大）。后续可升级。
- **敏感信息**：`cert_pem`/`public_key` 永不进入列表响应 JSON；主体显示可只显示数量+前几项或完整 principal（principal 非密钥，按现有需求属元数据；公钥原文不展示）。

## Risks / Trade-offs

- [误暴露敏感字段] → API 使用独立响应结构/显式置空；测试断言无 `certificate`/`public_key`。
- [记录增长] → limit + 按时间倒序；后续再加分页。
- [权限过宽/过窄] → 复用 `system.credentials`（已有管理凭证权限的人可排障）。
