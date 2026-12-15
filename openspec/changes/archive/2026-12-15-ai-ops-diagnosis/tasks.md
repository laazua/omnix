# Tasks

## 1. 数据模型与权限

- [x] 1.1 新增诊断连接/模型配置/诊断记录相关表与 store 方法（含凭据加密存储、脱敏读取），补 store 单测验证 `go test ./internal/store -run Diagnosis -count=1` 通过。
- [x] 1.2 新增 AI 诊断权限点与默认角色绑定/迁移（admin/ops），补 RBAC 迁移测试验证 `go test ./internal/store ./internal/httpapi -run AIDiagnosisRBAC -count=1` 通过。

## 2. 连接管理与只读采集

- [x] 2.1 实现诊断连接 CRUD API（SSH/K8s，关联资源，凭据不回显），补 API 测试验证 `go test ./internal/httpapi -run DiagnosisConnection -count=1` 通过。
- [x] 2.2 实现 SSH/K8s 预设只读白名单采集器（超时/输出上限/错误隔离），补单测验证 `go test ./internal/diagnosis/... -count=1` 通过。

## 3. AI 诊断执行

- [x] 3.1 实现 OpenAI-compatible 模型配置 API（密钥加密、脱敏）与调用适配，补测试验证 `go test ./internal/diagnosis/... -run Model -count=1` 通过。
- [x] 3.2 实现诊断发起/记录查询 API（采集+模型调用+报告落库+审计字段），补 API/集成测试验证 `go test ./internal/httpapi -run DiagnosisRun -count=1` 通过。

## 4. 前端与集成验证

- [x] 4.1 新增 AI 诊断页面（连接管理、发起诊断、记录查看）与路由/菜单权限控制，验证 `make web` 通过。
- [x] 4.2 运行项目门禁 `make fmt vet test`；对受影响包运行 `go test -race`；必要时补 e2e，记录结果。

## Workflow follow-up

- 审核本 change 规划后再进入实现（`/openspec-apply-change ai-ops-diagnosis`）。
- 实现完成后按项目流程创建新分支、提交并推送，再归档 change。
