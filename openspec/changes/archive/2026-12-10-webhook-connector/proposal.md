# Proposal

## Why

deep-link 连接器只能把用户跳到外部控制台，无法在 Omnix 内触发真实运维动作。项目方向是“统一入口/编排层”，因此需要一种可把操作委托给已有系统（流水线、脚本平台、ITSM 等）的连接器，让用户在 Omnix 发起操作并留下可追溯结果。

## What Changes

- 新增 `webhook` 连接器类型：操作触发时由服务端向配置的 HTTP endpoint 发送请求（v1 同步）。
- 扩展操作配置：支持 webhook 的 method、URL、headers、body 模板（沿用现有资源字段占位符白名单）。
- 执行结果写入操作审计：记录请求目标、HTTP 状态/成功失败、响应摘要或错误原因。
- 资源详情页复用现有操作入口；webhook 操作为 POST 触发，结果以页面反馈展示。
- v1 不做异步回调、重试队列、凭证管理 UI、通用工作流编排。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `resource-actions`: 扩展资源操作连接器，支持 webhook 触发与执行结果审计。

## Impact

- 代码：`actions.go`（配置/校验/渲染/执行）、`handlers.go`（触发分支）、`db.go`（审计字段复用，必要时扩展）、资源详情模板/测试。
- 配置：`actions.json` 增加 webhook 字段；现有 deep-link 配置保持兼容。
- 安全：仅允许 http/https 目标；请求由服务端发起（SSRF 风险需限制/提示）；headers 视为敏感配置；继续受登录+CSRF 保护。
- 依赖：无新增外部依赖（标准库 `net/http`）。

## Assumptions

- v1 仅同步请求：在一次触发请求内完成 HTTP 调用并记录结果，不接收入站回调。
- webhook 鉴权通过配置中的静态 headers 传递（如 token），配置文件由部署者保护。
- body 模板为文本/JSON 模板，仅允许白名单资源字段占位符；不执行任意脚本。
