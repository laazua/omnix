# Tasks

## 1. 模型配置测试

- [x] 1.1 在 `internal/httpapi/diagnosis.go`（及必要的 `internal/diagnosis`）新增模型配置测试接口：复用现有权限/配置读取，执行受控超时的最小 OpenAI-compatible 探测，返回可理解结果且不泄露 `api_key`；补 handler/service 测试覆盖成功、鉴权失败、未配置。
- [x] 1.2 在 `web/src/api/client.ts` 与 `web/src/views/Assistant.vue` 增加“测试模型配置”按钮与状态/错误反馈；手工验证页面不回显明文密钥，`cd web && npm run build` 通过。

## 2. 诊断连接测试

- [x] 2.1 在后端新增诊断连接测试接口：按 SSH/K8s 执行只读受限探测，复用凭证解析与 `ssh_ca_agent` 签发规则，错误脱敏；补测试覆盖 SSH/K8s 成功失败、签发失败不降级、无权限拒绝。
- [x] 2.2 在 `web/src/views/Assistant.vue` 为连接列表增加“测试连接”动作与结果反馈（含执行中/成功/失败）；手工验证不展示凭据明文，`cd web && npm run build` 通过。

## 3. 同步诊断执行体验

- [x] 3.1 调整 `web/src/views/Assistant.vue` 诊断提交交互：执行中禁用重复提交并显示明确状态；失败时展示可理解错误并保留已返回证据/报告；补充/更新前端相关测试（如有）并验证 `cd web && npm run build` 通过。
- [x] 3.2 若后端需补充结构化错误信息（不改同步模型），以最小兼容方式调整并补 Go 测试；验证 `go test ./internal/httpapi ./internal/diagnosis -count=1` 通过。

## 4. 验证与交付

- [x] 4.1 按 AGENTS/本 change 运行 `make fmt vet test race e2e`（及涉及范围的 fuzz/bench 如适用），记录结果；确认无密钥/证书/敏感日志泄露。
- [x] 4.2 运行 `cd docs/openspec && openspec validate --all --strict` 通过；提交 PR 前确认 OpenSpec change 与实现/测试一致。

## Workflow follow-up

- 实现完成并评审后，归档本 change 并按 delta 同步 `ai-ops-diagnosis`、`web-frontend` 主规范。
- A2（诊断异步化/轮询状态机）如需推进，另开独立 OpenSpec change。
