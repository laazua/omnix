# Tasks

## 1. 删除模板下载

- [x] 1.1 删除 `internal/httpapi/handlers.go` 中 `GET /api/import/template` 与 `GET /import/template` 路由及 `importTemplate` 处理函数；删除 `internal/httpapi/app_test.go` 的 `TestTemplateColumns`。验证：`go build ./...` 通过，全仓无 `importTemplate`/`import/template` 引用。
- [x] 1.2 删除 `web/src/api/client.ts` 的 `importTemplateUrl`，移除 `Resources.vue` 菜单中的“下载导入模板”项，并调整导入弹窗提示文案。验证：`npm -C web run build` 通过，菜单只剩“导入 CSV”“同步云资源”。
- [x] 1.3 更新 `e2e/specs.spec.js`：移除模板下载请求与菜单断言，保留并复核 CSV 导入成功/失败流程；同步更新 `e2e/README.md` 的用例说明。

## 2. 验证

- [x] 2.1 运行 `make fmt vet test`，确认删除后无编译或导入回归。
- [x] 2.2 运行 `make e2e`，确认资源台账录入、CSV 导入与权限用例全部通过。

## Workflow follow-up

- 归档时把两份 delta 同步到主 specs：`web-frontend` 与 `resource-ledger` 不再包含模板下载。
