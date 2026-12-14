# Design

## Context

发布任务当前将输出缓冲到命令结束后一次性写入 `release_task.log_text`，并覆盖上次执行日志。前端无轮询。

## Goals / Non-Goals

**Goals:**

- 运行中可见状态与日志。
- 保存最近 N 次执行记录。
- 不引入 WebSocket/SSE，保持现有架构简单。

**Non-Goals:**

- 不做分布式任务队列/多实例抢占。
- 不做日志全文检索。

## Decisions

- **运行记录表**：新增 `release_task_run`（id, task_id, task_name, status, log_text, created_by, started_at, finished_at, created_at）。任务表继续保存最新状态/最近日志，兼容现有列表。
- **流式日志**：执行器通过 pipe 读取 stdout/stderr，维护缓冲并每 1s 或 4KB 刷新到当前 run 和 task.log_text；结束时写最终状态。
- **保留策略**：`OMNIX_RELEASE_KEEP_RUNS` 默认 10；run 完成后删除该 task_id 超出 N 的旧记录。
- **前端轮询**：任务列表/详情在存在 running 时 2s 轮询；详情页显示 run 列表，默认选中最新 run。
- **API**：`GET /api/release/tasks/{id}` 返回 task + runs；`GET /api/release/tasks/{id}/runs/{runId}`（可选）或直接在 detail 中返回 runs。

## Risks / Trade-offs

- [DB 写入频率] → 节流刷新。
- [进程异常中断导致 running 卡住] → v1 仅在进程返回时落状态；后续可加超时/恢复。
- [日志过大] → 继续 256KB 截断。
