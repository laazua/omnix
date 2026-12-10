# Design

## Context

见 `proposal.md`。现有 `resource-actions` 已有操作模型/配置加载/匹配/审计/详情页入口（`actions.go`、`handlers.go`、`action_log`）。当前仅支持 `connector=deeplink`，触发后 302 跳转；配置校验拒绝其他 connector。约束：Go 标准库、无云凭证、配置文件驱动、登录+CSRF 保护。

## Goals / Non-Goals

**Goals:**
- 支持 `connector=webhook` 的同步触发，复用现有操作入口与审计。
- 配置可声明 webhook 请求（URL/方法/headers/body 模板），模板复用白名单资源字段占位符。
- 记录执行结果（成功/失败、HTTP 状态、响应摘要/错误）。

**Non-Goals:**
- 不做异步回调、队列、重试编排。
- 不做凭证管理 UI；不引入新的密钥存储。
- 不做通用脚本执行器（仅 HTTP webhook）。

## Decisions

### 1) 配置形状：按 connector 扩展 Action

- 决定：`Action` 增加 webhook 字段：`method`（默认 POST）、`url_template`（复用字段名，作为请求 URL）、`headers`（map[string]string）、`body_template`（字符串）。`deeplink` 继续只要求 `url_template`。
- 原因：保持现有 deep-link 配置兼容；同一模型承载两类 connector。
- 备选：拆成两种配置对象。否决：增加加载/匹配复杂度，v1 不值得。

示例：

```json
{
  "id": "gitlab-deploy",
  "name": "触发部署",
  "resource_type": "云主机",
  "provider": "",
  "connector": "webhook",
  "method": "POST",
  "url_template": "https://gitlab.example.com/api/v4/projects/1/trigger/pipeline",
  "headers": {"PRIVATE-TOKEN": "xxx"},
  "body_template": "{\"ref\":\"main\",\"variables[RESOURCE]\":\"{name}\"}"
}
```

### 2) 渲染与校验

- 决定：URL/body/headers value 均可使用 `{field}` 占位符，字段白名单沿用现有 `actionFields`。URL 渲染后必须 `http/https` 且有 host。method 仅允许 `GET/POST/PUT/PATCH/DELETE`。
- 原因：复用已有安全边界；避免任意字段泄露。
- 备选：允许任意模板表达式。否决：超出 v1，且有注入风险。

### 3) 执行与超时

- 决定：服务端用 `net/http` 客户端同步调用，超时 10s；响应体仅读取前 4KB 作为摘要。2xx 视为成功，其余视为失败。
- 原因：v1 简单可控；避免大响应占内存。
- 备选：异步任务+回调。否决：需要队列/状态机，超出 v1。

### 4) 审计与反馈

- 决定：复用 `action_log`。`target_url` 记录请求 URL；`reason` 记录 `HTTP <code>` + 响应摘要或错误。成功/失败都写入。页面通过现有 flash/error 展示结果。
- 原因：不改表结构，满足可追溯。
- 备选：新增响应字段/表。可后续再做。

### 5) 安全边界

- 决定：继续登录+CSRF；仅 http/https；不跟随跨协议跳转；headers 来自受信配置不在页面回显。SSRF 风险在文档中标注（目标应为受信内部系统）。
- 原因：该连接器本质是服务端代发请求，必须限制协议并提示部署者。
- 备选：阻断内网地址。否决：编排目标通常就是内网系统，会误伤；v1 先文档约束。

## Risks / Trade-offs

- [SSRF/内网探测] → 仅 http/https、超时、配置由管理员控制；后续可加 allowlist。
- [配置含敏感 token] → 文件权限由部署者管理；不回显 headers。
- [同步调用阻塞请求] → 10s 超时；后续可升级异步。
- [目标系统非幂等] → 审计记录请求；v1 文档提示操作者。

## Migration Plan

- 现有 deep-link 配置无需修改。
- 新增 webhook 配置后重启生效（与现有一致）。
- 回滚：移除 webhook action 配置或回退版本。

## Open Questions

- 是否需要按部署环境增加目标地址 allowlist（不影响 v1 契约，可后续加固）。
