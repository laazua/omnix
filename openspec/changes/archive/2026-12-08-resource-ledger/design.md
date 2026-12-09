# Design

## Context

见 proposal.md — Why。仓库为空，没有既有技术栈约束；规模是运维自用，5~20 人、几百条资源，单机部署。首要目标是"比 Excel 快"，而不是架构先进。

## Goals / Non-Goals

**Goals:**

- 用最少的运行组件交付一个能搜、能筛、能导入导出的台账
- 单进程、单文件数据库、无前端构建步骤，运维组自己能部署和备份
- 数据模型为后续只读云同步预留扩展字段

**Non-Goals:**

- 不引入前后端分离、Node 构建、容器编排
- 不做云 API 对接、工单、审批、告警
- 不做多租户与细粒度 RBAC

## Decisions

**单体 Web 应用：Python + FastAPI + Jinja2 服务端渲染 + SQLite**

- 理由：资源台账是典型 CRUD，服务端渲染即可满足搜索、筛选、分页；省掉 Node 构建、API 契约和跨端调试。
- 备选：Vue3 + Element Plus SPA。表格体验更好，但引入构建链和双端成本，对首版不划算。后续若交互变复杂，可只替换前端，数据层不用动。
- 备选：Go 单体。部署同样简单，但团队若更熟 Python，迭代更快。

**数据模型：单表 `resource` + JSON 扩展列**

- 列：`id, name(unique), type, provider, external_id, spec, ip, private_ip, region, status, owner, department, business_system, cost_center, tags(JSON), attributes(JSON), notes, created_at, updated_at`
- `provider/external_id/attributes` 为 v0.2 只读云同步预留，手动录入时可为空。
- `spec` 用字符串（如 `2C4G`），不提前拆 CPU/内存列；需要统计时再加。
- `tags` 存 JSON 数组，搜索用 LIKE 匹配序列化文本。

**检索：SQL LIKE + 组合 WHERE**

- 几百到几千条数据，`name/ip/owner` 建普通索引即可；标签用 LIKE。
- 不做全文检索（SQLite FTS），等数据量和需求真的需要时再加。

**CSV 导入：先全量校验，再单事务写入**

- 用标准库 `csv`，兼容 UTF-8 BOM。
- 任何一行校验失败则整体不导入，返回行号与原因，避免半成功状态。
- 导入按名称 upsert 还是仅新增？首版**仅新增**，重复名称即报错，行为可预测。

**操作日志：append-only 表 `resource_log`**

- 字段：`id, resource_id, actor, action, changes(JSON), created_at`。
- 不提供更新/删除日志的入口；删除资源时保留其日志。

**认证：会话 Cookie + PBKDF2 密码哈希**

- `user` 表：`id, username(unique), password_hash, role(admin|ops)`。
- 角色仅两种；`admin` 才能进用户管理。资源 CRUD 两种角色都可。
- 首个管理员通过初始化命令创建，避免默认弱口令。

**部署：单个 uvicorn 进程 + SQLite 文件**

- 启动时自动建表并执行轻量迁移（`CREATE TABLE IF NOT EXISTS`）。
- 备份 = 复制 `.db` 文件。

## Risks / Trade-offs

- [手动台账会过期，痛点只解决一半] → 文档与界面明确标注"最后更新人/时间"；v0.2 紧接只读云同步。
- [SQLite 并发写有限] → 单进程 + 低写入量足够；若将来多实例，再迁 Postgres。
- [CSV 编码/超大文件] → 强制 UTF-8（兼容 BOM），限制单次导入行数并在超限时报错。
- [服务端渲染搜索体验略逊于 SPA] → 用查询参数 + 简单 JS 防抖刷新，足够快。

## Migration Plan

- 首版无历史数据。上线步骤：初始化管理员 → 用 CSV 模板导入现有台账 → 通知运维组试用。
- 回滚：单体无状态，删应用目录即可；数据在单个 SQLite 文件里，可随时替换。

## Open Questions

- 现有台账的具体列名与格式（导入映射按模板调整）。
- 云主机与物理机占比（影响 v0.2 同步优先级，不影响本变更）。
- 研发是否也会登录查看（决定是否需要在 v0.1 增加只读角色）。
