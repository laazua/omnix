# Proposal

## Why

Omnix 目前只有资源台账与工单流，运维人员查看资源后仍需手工切换到各云控制台执行操作，入口分散。项目目标是演进为“云无感”的统一运维入口/编排层；第一步先在资源上提供可配置的控制台深链跳转与审计，把统一入口立住，同时不触碰云凭证与云 API。

## What Changes

- 新增“资源操作”能力：按资源类型展示可用操作，按资源的 `provider`/`external_id` 等字段生成目标链接并跳转。
- 新增操作与深链模板的配置模型（首版配置驱动，不做管理 UI）。
- 点击操作时记录审计日志（谁、何时、对哪个资源、触发了什么操作、目标）。
- 资源详情页展示操作入口；无匹配模板时明确降级（不可用/提示），不产生错误跳转。
- v1 仅支持 `deeplink` 连接器；不执行云 API、不做凭证管理、不做异步任务/回调、不做资源同步。

## Capabilities

### New Capabilities

- `resource-actions`: 资源可用操作的定义、按 provider/type 匹配深链模板、跳转与操作审计。

### Modified Capabilities

（无。现有 resource-ledger/resource-requests/web-security 的需求不变；实现阶段会在资源详情页增加入口，但不改变既有需求语义。）

## Impact

- 代码：新增操作/模板模型与存储（SQLite 表或配置文件）、处理器与路由、资源详情页模板；复用现有 `resource.provider/type/external_id/region` 字段与审计/角色机制。
- 数据：新增操作定义/模板/操作日志存储；不修改现有资源表结构。
- 安全：跳转目标必须由服务端模板生成并校验（仅允许 http/https），避免开放重定向；操作触发仍受登录与 CSRF 保护。
- 依赖：无新增外部依赖。
