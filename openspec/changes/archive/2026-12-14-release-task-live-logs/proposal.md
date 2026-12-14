# Proposal

## Why

发布任务执行时前端只能看到最终结果：状态不会实时刷新，日志要等命令结束后才写入，且每次执行覆盖旧日志。发布/排障时需要看到运行中状态、实时输出，并保留最近几次执行记录。

## What Changes

- 发布任务执行时，前端状态实时刷新（轮询），运行中任务显示 running 状态。
- 执行日志改为流式追加写入，任务运行中可实时查看日志。
- 新增发布任务运行记录：每次执行生成一条 run 记录，保留最近 N 次（默认 10，可通过 `OMNIX_RELEASE_KEEP_RUNS` 配置）。
- 任务详情展示最近运行记录，可切换查看某次运行日志。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `release-management`：发布任务支持实时状态/日志与运行记录保留。

## Impact

- 后端：`release_task_run` 表、store/API、执行器流式日志写入。
- 前端：`ReleaseTasks.vue` 轮询与运行记录 UI。
- 配置：新增 `OMNIX_RELEASE_KEEP_RUNS`（默认 10）。
