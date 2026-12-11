# Tasks

## 1. 数据层与迁移

- [x] 1.1 在 `internal/app/db.go` 实现 `resource` 表迁移：新增 `cloud_account_id/purchased_on/expires_on/billing_cycle/cost_amount/currency/released_at` 列，移除 `name` UNIQUE，添加 `IFNULL(cloud_account_id,0),external_id` 表达式唯一索引；迁移幂等且保留现有数据
- [x] 1.2 更新 `Columns/clean/validate` 与 Resource 结构：支持新字段、`billing_cycle` 枚举校验、日期/金额格式校验、`currency` 默认 `CNY`
- [x] 1.3 调整写入逻辑：`create/update` 遇到名称重复返回软提示（不阻断），遇到云资源身份冲突返回校验错误；`importCSV` 按新唯一键预检，兼容缺少新增列的旧 CSV

## 2. 查询与 API

- [x] 2.1 `listResources` 支持 `holding=current|all|released`（默认 current）与 `expiring=30` 筛选；列表/详情 API 返回新字段与 `warnings`
- [x] 2.2 CSV 模板/导出/导入包含新列（含 `cloud_account_id/provider/external_id` 与生命周期/成本字段）；导出遵循当前筛选条件
- [x] 2.3 更新 `internal/app/*_test.go`：覆盖迁移、名称重复软提示、云身份冲突、holding/expiring 筛选、CSV 往返与旧 CSV 兼容

## 3. 前端

- [x] 3.1 资源列表：展示到期/成本摘要，支持“含历史”切换与“30 天内到期”筛选，对即将到期/已过期当前持有资源高亮
- [x] 3.2 资源详情/表单：展示与编辑生命周期/成本字段；保存成功时展示名称重复软提示
- [x] 3.3 类型与 API 客户端同步新增字段与筛选参数

## 4. 验证

- [x] 4.1 运行 `go test ./...`（含 race：`go test -race ./...` 若环境支持）与 `web` 构建
- [x] 4.2 更新并通过 E2E：新增/编辑生命周期字段、历史视图切换、30 天内到期筛选与高亮、CSV 导入导出含新列
- [x] 4.3 运行 `make fmt vet test` 与 `make e2e`（或等价 CI 序列）确认回归通过

## Workflow follow-up

- 按项目流程人工审核 proposal/spec/design/tasks 后再 apply。
- 实现合并后归档本 change，同步主 spec。
