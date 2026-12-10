# Tasks

## 1. 同步核心（映射+upsert）

- [x] 1.1 新增 ECS 同步模型与映射（状态映射、实例->资源字段、凭证/配置读取）；用 `go test` 覆盖映射与配置缺失校验。
- [x] 1.2 实现按 `provider+external_id` upsert（新建/更新云侧字段、保留人工字段、空 external_id/名称冲突计失败）；用 `go test` 覆盖新增、更新保留人工字段、冲突不中断。

## 2. 阿里云拉取与触发入口

- [x] 2.1 接入阿里云 ECS DescribeInstances 拉取（SDK 客户端封装+接口注入）；用 fake client 的 `go test` 覆盖拉取到 upsert 的汇总结果。
- [x] 2.2 新增 `POST /sync/aliyun-ecs`（admin/ops+CSRF）与资源页同步按钮/结果反馈；用 `go test` 覆盖权限、成功反馈、凭证缺失错误。

## 3. 定时调度与验证

- [x] 3.1 启动定时同步（`OMNIX_ALIYUN_SYNC_INTERVAL_MINUTES` 默认 30，0 关闭）并用互斥避免重叠；用 `go test` 覆盖间隔为 0 不启动/执行逻辑可调用。
- [x] 3.2 更新 README（同步配置/权限/行为）；运行 `gofmt -l .`、`go vet ./...`、`go test ./...` 全通过。

## Workflow follow-up

- 归档 aliyun-ecs-sync 并同步新增主 spec。
