# Design

## Context

当前发布任务模型与执行链路均按单目标主机实现：`release_task.resource_id`（单列）、API `resource_id`、`ReleaseTasks.vue` 单选、`releaseexec.runAnsible` 读取单个资源并生成 1 行 inventory。见 proposal.md - Why。约束：同一任务共用同一 SSH 凭据；一次 ansible-playbook 执行；兼容历史单主机任务；不改变 Kubernetes 任务行为。

## Goals / Non-Goals

**Goals:**
- Ansible 任务支持多目标主机（`resource_ids`）并一次执行。
- 兼容旧 `resource_id` 数据与请求。
- 前端可多选主机并正确回填/展示。

**Non-Goals:**
- 不支持“每台主机不同凭据/不同 playbook”。
- 不改变 Kubernetes 发布模型。
- 不引入新的发布类型或任务编排系统。

## Decisions

### 1) 数据模型：新增 `resource_ids`，保留 `resource_id` 兼容
- **选择**：`release_task` 新增 `resource_ids TEXT NOT NULL DEFAULT '[]'`（JSON int64 数组）。写入时规范化（去重、去 0、保序）；`resource_id` 写入首个元素（无则 0）以兼容旧列/旧读取路径。读取时优先 `resource_ids`，为空则回退 `[resource_id]`（>0）。
- **理由**：最小迁移；旧数据无需回填；旧代码路径/外部消费者仍可读到 `resource_id`。
- **备选**：仅用 `resource_id` 逗号串（语义弱、易误解析）；新关联表（对当前规模过重）。

### 2) API：双字段兼容
- **选择**：create/update 接受 `resource_ids`，同时接受 legacy `resource_id`（合并为 `resource_ids`）。detail/list 返回 `resource_ids` 与兼容 `resource_id`（首个）。
- **理由**：平滑前后端/旧客户端兼容。

### 3) 执行：一次 playbook + 多行 inventory
- **选择**：`runAnsible` 解析全部目标资源，校验每台主机存在且有可用 IP（否则报错并标识主机）；为每台主机生成一行 inventory（同组、同凭据变量），执行一次 `ansible-playbook`。
- **理由**：符合 Ansible 原生模型；日志与状态仍对应单次任务执行。
- **备选**：逐台循环执行（会变成多次执行、语义与日志复杂，不符合确认方案）。

### 4) 前端：Ansible 目标主机多选
- **选择**：Ansible 类型时展示主机多选（复选框列表，带已选数量/滚动容器）；Kubernetes 保持现状。提交发送 `resource_ids`；编辑回填 `resource_ids`（兼容 `resource_id`）。
- **理由**：交互明确，最小改动，不引入新依赖。

### 5) 校验
- **选择**：Ansible 创建/更新要求 `resource_ids` 非空；资源 ID 必须为正整数。资源存在性与 IP 有效性由执行期校验（保持现有模式），但 API 层做基础形态校验。
- **理由**：与现有任务校验风格一致，避免扩大范围。

## Risks / Trade-offs

- [旧客户端只传 `resource_id`] → API 兼容读取并归一化为 `resource_ids`。
- [部分主机缺少 IP/执行失败] → 执行前检查缺失 IP 并报错；Ansible 运行时失败按现有 failed 状态记录完整日志。
- [SQLite/PG 迁移差异] → 按现有 `MigrateRelease` 风格做幂等 `ADD COLUMN`。
- [大列表多选可用性一般] → 先用简单滚动复选框；数量增长后再优化搜索/穿梭框（非本次范围）。

## Migration Plan

- 启动时自动迁移新增 `resource_ids` 列（默认 `[]`）；不回填历史数据，读取时回退 `resource_id`。
- 回滚：回滚代码后旧版本仅读 `resource_id`；已创建的多主机任务可能仅首个主机被旧版本识别（风险可接受，发布前说明）。
