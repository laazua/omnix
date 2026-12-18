# Tasks

## 1. 状态记录

- [x] 1.1 在 `Syncer` 中记录最近一次同步状态（时间/成功/失败/摘要或错误/来源），手动与定时调用都写入；用 `go test` 覆盖成功与失败状态记录。

## 2. 页面展示

- [x] 2.1 资源列表 handler 向模板传入同步状态，资源页对 staff 展示最近同步状态/无记录提示；用 `go test` 覆盖有状态与无状态渲染。

## 3. 验证

- [x] 3.1 运行 `gofmt -l .`、`go vet ./...`、`go test ./...` 全通过。

## Workflow follow-up

- 人工审核方案，确认后再实现。
- 归档 sync-status-ui 并同步 aliyun-ecs-sync 主 spec。
