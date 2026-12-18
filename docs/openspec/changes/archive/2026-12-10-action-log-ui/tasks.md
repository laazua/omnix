# Tasks

## 1. 详情页展示操作审计

- [x] 1.1 在资源详情 handler 查询 `action_log` 并传入模板；用 `go test` 覆盖有记录/无记录两种场景。
- [x] 1.2 在 `resource_detail.html` 增加“操作审计”区块（时间/操作人/操作/状态/目标或失败原因），无记录显示空状态；用 `go test` 断言页面输出。

## 2. 集成验证

- [x] 2.1 补充 Playwright 场景：触发操作后资源详情页可见审计记录；运行 `cd e2e && npm test` 全绿。
- [x] 2.2 运行 `gofmt -l .`、`go vet ./...`、`go test ./...` 确认通过。

## Workflow follow-up

- 归档 action-log-ui 并同步 resource-actions 主 spec。
