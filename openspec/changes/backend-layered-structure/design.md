# Design

## Context

见 proposal.md。当前 `internal/app` 单包 20 文件（~6716 行），`db.go` 1852 行。入口为 `cmd/omnix` -> `internal/app.Run()`。

## Goals / Non-Goals

**Goals:**
- 建立清晰分层与单向依赖
- 降低 `db.go`/`app` 包耦合
- 保持行为与 API 不变，小步可回滚

**Non-Goals:**
- 不改业务功能/接口/DB 语义
- 不引入新框架（不换 web 框架/ORM/DI 容器）
- 不做“大而全”抽象接口层

## Decisions

1. **目标包结构**
   - `internal/app`：启动装配（Run/InitAdminCmd），只做 wire
   - `internal/httpapi`：mux 路由、session、请求响应、handler
   - `internal/service`：用例编排（动作执行、导入导出编排、跨仓储流程）
   - `internal/store`：SQLite open/init/migrate、资源/用户/工单/云账号/日志 CRUD
   - `internal/domain`：模型、常量、校验、错误、纯规则
   - `internal/cloud`：Provider 接口/注册表/aliyun/tencent/aws/同步
   - `internal/notify`：到期汇总、通道、去重、调度

2. **依赖方向**
   - `httpapi -> service/store/domain/cloud/notify`（仅按需）
   - `service -> store/domain/cloud/notify`
   - `cloud -> store/domain`；`notify -> store/domain`
   - `store -> domain`；`domain` 无内部依赖
   - 禁止反向依赖与循环

3. **迁移顺序（每步可编译/可测试）**
   - Step A：抽 `domain`（类型/常量/错误/validate/clean），再抽 `store`（db open/migrate/query）；`app` 暂时薄封装兼容
   - Step B：抽 `cloud`、`notify`
   - Step C：抽 `httpapi`/`service`，`internal/app` 收敛为装配
   - 每步后运行 `make fmt vet test race`（行为不变）

4. **测试策略**
   - 迁移时测试随包移动，优先保持原断言语义
   - 避免同时改“包位置 + 测试风格”（白盒变黑盒）导致噪音
   - 以现有 E2E/单测作为行为基线

## Risks / Trade-offs

- [循环依赖] → 先拆 domain/store 再拆上层；必要时把共享类型留在 domain。
- [大 diff 难评审] → 按 Step A/B/C 分提交/分 PR。
- [导出标识符膨胀] → 仅导出跨包必需符号，其余保持小写。
