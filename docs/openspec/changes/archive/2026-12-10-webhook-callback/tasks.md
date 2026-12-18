# Tasks

## 1. 数据与状态更新

- [x] 1.1 扩展 `action_log`（callback_token/updated_at，自动迁移）并新增插入返回ID/按ID更新状态/按token查校函数；用 `go test` 覆盖写入、更新与 token 校验。
- [x] 1.2 调整 webhook 执行：插入 `running` 记录后异步执行并更新为 `success/failed`；用 `go test` 覆盖成功与失败最终状态。

## 2. 回调接口与页面

- [x] 2.1 新增 `POST /action-callbacks/{id}` token 回写接口（CSRF 豁免、仅允许 success/failed）；用 `go test` 覆盖合法回写、非法 token、非法状态。
- [x] 2.2 资源详情操作审计展示更新时间（有值时）；用 `go test` 覆盖展示。

## 3. 验证

- [x] 3.1 更新 README（webhook 异步与回写说明）；运行 `gofmt -l .`、`go vet ./...`、`go test ./...` 全通过。

## Workflow follow-up

- 人工审核方案，确认后再往后走。
- 归档 webhook-callback 并同步 resource-actions 主 spec。
