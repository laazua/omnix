# Design

## Context

云同步已通过 `ProviderRegistry` 抽象了三家 provider；测试已可注入 fake registry。生产入口 `app.Run()` 固定使用默认真实 provider。资源动作通过 actions.json 配置 deep_link/webhook。

## Goals / Non-Goals

**Goals:**

- 本机无真实云凭证也能演示三家云同步与资源管理全流程。
- 沙盒与现有数据隔离，可重复启动。
- 复用现有同步/权限/工单/动作逻辑，不复制业务代码。

**Non-Goals:**

- 不模拟真实云 API 签名、分页、限流、错误码全量行为。
- 不实现云侧真实开关机，只模拟 Omnix 侧动作触发。
- 不引入新的持久化表结构。

## Decisions

- **用 env 启用 sandbox registry**：`OMNIX_CLOUD_MODE=sandbox`（或等价变量）时构造内置 mock registry；默认不设置则走真实 provider。这样改动集中在构造层。
- **Mock provider 返回稳定样例**：每家 provider 返回 2-3 条实例，覆盖 running/stopped、不同 region、可重复同步（同 external_id）以验证 upsert。
- **沙盒启动脚本独立目录**：参考 `e2e/start-server.sh`，使用 `.sandbox-cloud/`、独立 DB/端口/secret/actions。提供 `make sandbox`。
- **预置数据用 seed 脚本或启动后 SQL/Go 子命令**：最小预置 admin + 三个云账号 + 一条本地动作配置；资源可通过同步产生，避免硬编码大量数据。
- **动作模拟用本地 webhook receiver**：sandbox actions 指向本机可达 endpoint；deep_link 指向本地资源页/示例地址。

## Risks / Trade-offs

- [固定样例不覆盖真实异常] → 满足演示与回归；真实云问题仍需真实环境验证。
- [sandbox 开关误开] → 仅在显式 env 下启用，默认真实模式。
- [预置 secret/密码仅本地演示] → 脚本仅写入沙盒目录并在文档标注“仅本地”。
