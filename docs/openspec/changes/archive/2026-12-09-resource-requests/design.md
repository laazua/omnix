# Design

## Context

v0.1 的资源台账已归档（见 `openspec/specs/resource-ledger/spec.md`）。本次在现有单体 FastAPI + SQLite 应用上做工单，复用已有的登录、会话和 append-only 日志模式。约束：运维自用、单实例、无通知系统。

## Goals / Non-Goals

**Goals:**

- 用一条工单链路把"申请 → 审批 → 分配 → 回收"串起来
- 工单完成时原子地更新资源状态，避免工单与台账不一致
- 引入最小角色集，让研发能用但不能改台账

**Non-Goals:**

- 故障/变更工单、多级审批、SLA、通知
- 独立"主管"审批角色（首版由 admin 兼任）
- 在工单里内联新建资源（运维先建台账再分配）

## Decisions

**角色与权限**

- 角色扩展为 `admin` / `ops` / `requester`。
- `requester`：看资源（只读）、提交申请、看/取消自己的工单。
- `ops`：资源 CRUD、处理工单。
- `admin`：审批、用户管理、资源 CRUD。
- 实现上用 `is_staff(user)` 判定资源写权限，`require_admin` 判定审批与用户管理。

**数据模型**

```
ticket
  id, type(申请|回收), title, requester, department
  resource_type, spec, quantity, purpose, due_date
  status(待审批|已驳回|待处理|处理中|已完成|已取消)
  reject_reason, assignee, resource_id
  created_at, updated_at

ticket_log
  id, ticket_id, actor, action, changes(JSON), created_at
```

- `resource_type` 与资源台账的类型枚举保持一致，避免两套词汇。
- 回收工单复用同一张表，`type=回收`，`resource_id` 必填。

**状态机**

- 申请：`待审批 --通过--> 待处理 --开始--> 处理中 --完成--> 已完成`；`待审批 --驳回--> 已驳回`；`待审批/待处理 --取消--> 已取消`。
- 回收：创建即 `待处理 --开始--> 处理中 --完成--> 已完成`；`待处理 --取消--> 已取消`。
- 所有状态迁移集中在 db 函数里校验，路由不直接写状态。

**原子更新资源状态**

- 完成申请：在同一 SQLite 事务里 `UPDATE ticket ... resource_id, status=已完成` 和 `UPDATE resource ... status=在用`。
- 完成回收：同事务 `UPDATE ticket ... 已完成` 和 `UPDATE resource ... status=空闲`。
- 分配前校验目标资源当前为"空闲"，否则拒绝。

**回收入口**

- 资源详情页放"申请回收"按钮，任意已登录用户可点；服务端校验资源状态为"在用"才创建工单。
- 回收不经过审批，直接进入"待处理"，由运维处理。

**user 表角色约束迁移**

- 现有表有 `CHECK (role IN ('admin','ops'))`，SQLite 不能直接改约束。
- 启动时检查 `sqlite_master` 中 user 表定义是否包含 `requester`；不包含则重命名旧表、按新定义建表、回填数据、删旧表。新表约束为 `CHECK (role IN ('admin','ops','requester'))`。
- 迁移幂等：已是新结构则跳过。

**日志**

- 复用 `resource_log` 的写法新增 `ticket_log`，记录 action 与变更快照，不提供修改/删除入口。

## Risks / Trade-offs

- [角色迁移重建 user 表] → 迁移包在事务里，先建新表再复制；失败则整体回滚，旧表保留。
- [资源 `owner` 是自由文本，无法可靠绑定申请人身份] → 回收工单通过资源详情页发起并显式带 `resource_id`，不依赖 owner 匹配。
- [工单与资源状态并发修改] → 单进程 + 单事务，冲突面很小；必要时用 SQLite 写锁。
- [无通知，研发不知道审批结果] → 首版靠登录后查看工单列表；后续可加通知。

## Migration Plan

- 部署后启动自动执行 user 表迁移，新增 ticket 两张表。
- 管理员把研发账号创建为 `requester`；现有 admin/ops 不受影响。
- 回滚：工单表可整体删除；user 表迁移无破坏性（只放宽约束）。

## Open Questions

- 审批是否要独立"主管"角色（当前 admin 兼任）。
- 回收是否允许申请人在资源列表直接发起（当前在详情页）。
- 是否需要工单通知（当前不做）。
