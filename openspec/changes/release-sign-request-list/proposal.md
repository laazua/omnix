# Proposal

## Why

SSH CA 签发请求目前只有内部 agent pull/result 接口与数据库记录，运维无法在 Omnix 界面查看签发状态（pending/signed/denied/error/expired）与失败原因，排障需要直接查库。需要补一个只读查看入口，但不能暴露证书内容。

## What Changes

- 新增发布管理只读 API：列出 SSH CA 签发请求（支持按状态/任务等基本筛选），响应不包含 `certificate`/`public_key` 等敏感材料，仅返回状态与审计元数据。
- 系统管理/发版管理页面新增“签发记录”只读视图（抽屉或列表页内区块），展示请求状态、模式、principal 数量/TTL、关联任务/凭证、时间与错误原因。
- 不新增签发、重试或证书下载能力；不改变现有 agent pull/result 契约。

## Capabilities

### New Capabilities
<!-- none -->

### Modified Capabilities
- `release-management`: 增加 SSH CA 签发请求只读查询行为（不暴露证书内容）。
- `web-frontend`: 增加签发记录只读查看界面。

## Impact

- 后端：`internal/store/release_sign.go`（列表查询）、`internal/httpapi`（只读 API + 路由/权限复用）、测试。
- 前端：发布/系统管理相关视图与 API 调用、测试（如有）。
- 安全：列表响应显式脱敏，不返回 `cert_pem`/`public_key`。
