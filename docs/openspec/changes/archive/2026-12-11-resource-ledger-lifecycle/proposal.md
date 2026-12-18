# Proposal

## Why

当前资源台账只能描述“这是什么机器”，不能回答“这笔云资源什么时候买的、何时到期、花了多少钱、现在还在不在持有”。随着云同步与多账号接入，名称不再是稳定唯一键；同时已释放资源若直接消失，台账就失去历史审计价值。需要把台账从“资产描述”升级为“资产生命周期记录”。

## What Changes

- 资源模型新增生命周期与成本字段：`purchased_on`（购买/开通日）、`expires_on`（到期日，可空）、`billing_cycle`（计费周期）、`cost_amount`（金额）、`currency`（币种，默认 CNY）、`released_at`（退出持有时间，可空）
- 资源新增 `cloud_account_id`（可空）作为云账号归属，为后续多账号/多平台同步预留关联；手工补录资源该字段为空
- 唯一性规则调整：不再要求 `name` 全局唯一；当 `external_id` 非空时，以 `(cloud_account_id, external_id)` 作为云资源唯一键；手工新增/编辑时名称重复仅给出软提示，不阻断保存
- 列表默认展示“当前持有”（`released_at` 为空）的资源，支持切换查看含历史留档的记录；历史记录可查看不可误判为在用
- 列表与详情展示购买/到期/成本信息；列表支持“30 天内到期”筛选，并对即将到期/已过期记录做高亮
- CSV 模板与导入/导出增加上述字段及 `provider`、`external_id`、`cloud_account_id` 分类列；导入按新的唯一键与校验规则执行
- 本变更**不**实现云账号管理、云同步收敛、通知发送；也不改变既有登录/权限/API 鉴权规则

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `resource-ledger`: 资源模型从资产描述扩展到生命周期与成本记录；唯一键从名称改为云实例身份；列表/详情/CSV 支持历史视图与到期筛选高亮

## Impact

- 修改：`internal/app/db.go`（schema/迁移/查询/校验/导入导出）、`internal/app/api.go`（字段与筛选参数）、`web/src/`（列表/详情/表单/筛选/高亮）、`internal/app/*_test.go`、E2E
- 数据迁移：为现有 `resource` 表补列并回填默认值；重建唯一约束（SQLite 需要迁移表结构）
- 兼容性：现有资源保留，`name` 重复历史数据不丢失；已有 API 消费方需兼容新增字段
