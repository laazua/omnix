# Proposal

## Why

“下载导入模板”占用台账页菜单项和一个后端下载接口，但实际使用频率低：导入本身接受任意合法列头的 CSV，模板只是可选的格式参考，用户明确表示不需要这个功能。移除后减少一处需要维护的入口与接口。

## What Changes

- 移除资源台账页“更多”菜单中的“下载导入模板”入口。
- 移除前端 `importTemplateUrl` 客户端方法。
- 移除后端 `GET /api/import/template`、`GET /import/template` 路由与 `importTemplate` 处理函数。
- **BREAKING**：模板下载 URL 不再可用（返回 404）。
- 删除对应 Go 测试与 e2e 模板下载断言；CSV 导入、导出、手动新增、云同步均保持不变。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `web-frontend`：资源台账录入入口聚合中不再包含“模板下载”，次级菜单只保留导入 CSV 与同步云资源。
- `resource-ledger`：CSV 导入与导出拆分为独立需求，不再要求提供可下载的导入模板。

## Impact

- 后端：`internal/httpapi/handlers.go`（路由与 handler）、`internal/httpapi/app_test.go`（模板测试）。
- 前端：`web/src/views/Resources.vue`、`web/src/api/client.ts`。
- 测试/文档：`e2e/specs.spec.js`、`e2e/README.md`。
- API、数据库、权限模型：仅删除模板下载接口，无数据结构变更。
