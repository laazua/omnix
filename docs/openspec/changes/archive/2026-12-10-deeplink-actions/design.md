# Design

## Context

见 `proposal.md` 的 Why。当前 Omnix 是 Go 单二进制 + SQLite + 模板渲染的资源台账（`resource-ledger` / `resource-requests` / `web-security`）。资源已具备 `provider`、`external_id`、`region`、`type` 等云身份字段，但没有任何操作模型或外部跳转能力。用户已确认 v1 方向：统一入口/编排层，首个连接器为控制台深链跳转（不执行云 API）。

约束：
- 不引入云 SDK、不持有云凭证。
- 保持单二进制、SQLite、标准库风格。
- 所有写/触发操作受现有登录与 CSRF 防护约束。

## Goals / Non-Goals

**Goals:**
- 定义可扩展的“资源操作”模型：操作适用条件 + 连接器类型 + 目标生成。
- v1 落地 `deeplink` 连接器：从资源字段生成 http/https URL，302 跳转。
- 记录操作审计（成功与失败都可追溯）。
- 配置驱动新增操作/模板，不改代码即可扩展常见控制台链接。

**Non-Goals:**
- 不调用云 API、不管理 AK/SK、不做资源同步。
- 不做异步执行、回调、状态回写。
- 不做操作管理 UI（v1 用配置文件）。
- 不做参数预填表单（deep-link 仅跳转）。

## Decisions

### 1) 连接器模型：先抽象“操作”，v1 只实现 `deeplink`

- 决定：操作定义包含 `id/name/resource_type/connector_type/match` 等；v1 `connector_type=deeplink`，目标由 URL 模板生成。后续可新增 `webhook`/`pipeline` 而不改资源侧入口。
- 原因：用户目标是全量云资源操作，模型必须可扩展；但 v1 只需要跳转。
- 备选：只做硬编码链接按钮。否决：每加一种资源/云都要改代码，无法承载“全量操作”。

### 2) 配置落点：仓库/部署目录下的 JSON 配置文件

- 决定：使用 `config/actions.json`（或 `OMNIX_ACTIONS` 指定路径）加载操作与模板；进程启动时读取，格式错误则启动失败并报错。
- 原因：v1 无管理 UI，文件配置可版本化、易审查、零 DB 迁移复杂度。
- 备选：SQLite 表 + 管理页面。否决：v1 过重，且当前没有通用配置管理 UI。

配置形状（示意）：

```json
{
  "actions": [
    {
      "id": "aliyun-ecs-console",
      "name": "打开 ECS 控制台",
      "resource_type": "云主机",
      "provider": "阿里云",
      "connector": "deeplink",
      "url_template": "https://ecs.console.aliyun.com/server/{external_id}/detail?regionId={region}"
    }
  ]
}
```

匹配规则：`resource_type` 必须相等；`provider` 为空表示适用该类型所有厂商，否则必须相等。模板占位符仅允许资源白名单字段（`id,name,type,provider,external_id,region,ip,private_ip`）。

### 3) 触发方式：POST + CSRF，服务端 302

- 决定：详情页每个操作是一个 POST 表单（含 CSRF），后端校验、记录审计、返回 `302 Location`。
- 原因：触发会产生副作用（审计写入），应视为写操作；沿用现有 CSRF 机制。302 避免把目标 URL 暴露为可伪造的 GET 副作用。
- 备选：GET 链接直跳。否决：绕过 CSRF 语义且不利于统一审计入口。

### 4) 审计：独立 `action_log` 表

- 决定：记录 `actor, resource_id, action_id, action_name, provider, connector, target_url, status(success|failed), reason, created_at`。
- 原因：与现有 `resource_log`（字段变更）语义不同；独立表便于按资源查询与后续扩展到异步执行结果。
- 备选：复用 `resource_log`。否决：会把“字段变更”和“外部操作触发”混在一起。

### 5) URL 安全

- 决定：模板渲染后用 `url.Parse` 校验 scheme 仅 `http/https`，且 host 非空；不允许 `javascript:`/`data:` 等。占位符值做 URL Path/Query 级别转义（按位置）。
- 原因：防止配置错误或被篡改配置导致开放重定向/脚本协议跳转。
- 备选：不校验直接跳。否决：有开放重定向风险。

## Risks / Trade-offs

- [配置错误导致不可用] → 启动时校验模板语法与允许字段；触发时失败可见并记审计。
- [深链格式随云厂商变化] → 模板配置化，修复无需改代码；审计保留目标 URL 便于排查。
- [“跳转”不等于“完成操作”] → UI 文案明确为“打开控制台/跳转”；v1 spec 不承诺执行结果。
- [操作定义增多后文件变大] → v1 可接受；后续切 DB/管理 UI 不改变操作模型。

## Migration Plan

- 新增 `action_log` 表（`CREATE TABLE IF NOT EXISTS`），启动自动建表；无现有数据迁移。
- 无配置文件时视为“无操作”，页面不展示操作区块。
- 回滚：移除路由/入口并保留日志表（无破坏性）。

## Open Questions

- 首批要内置/提供哪些云厂商与资源类型的模板样例（不影响模型与任务拆分，可在实现时按实际环境补）。
