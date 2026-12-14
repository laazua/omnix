# Tasks

## 1. 后端运行记录与实时日志

- [x] 1.1 新增 `release_task_run` 表与 store 方法（创建 run、追加/更新日志、结束 run、查询 runs、按 N 清理）。验证：`go test ./internal/store/...`。
- [x] 1.2 执行器改为流式输出：执行中节流写入 run/task 日志，结束后写最终状态并清理超出 N 的历史记录。验证：`go test ./internal/releaseexec/...`（fake command）。
- [x] 1.3 任务详情 API 返回 runs（最近 N 次）；保持现有列表/执行接口兼容。验证：`go test ./internal/httpapi/...`。

## 2. 前端实时状态与日志

- [x] 2.1 `ReleaseTasks.vue` 支持轮询：有 running 任务或查看运行中详情时自动刷新。
- [x] 2.2 任务详情显示运行记录列表，可切换查看某次运行日志；运行中日志自动刷新。验证：`npm -C web run build`。

## 3. 验证

- [x] 3.1 新增/更新测试覆盖 run 保留 N 条、日志追加、状态流转。验证：`go test ./...`。
- [x] 3.2 运行 `make fmt vet test web`（必要时 e2e）。

## Workflow follow-up

- 归档时同步 `release-management` 主 spec。
