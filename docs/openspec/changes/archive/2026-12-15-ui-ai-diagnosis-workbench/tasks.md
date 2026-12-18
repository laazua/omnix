# Tasks

## 1. 诊断页结构化展示

- [x] 1.1 重构 `Assistant.vue` 结果区为状态摘要 + 报告 + 证据折叠列表，兼容 evidence JSON/文本回退；验证 `make web` 通过。
- [x] 1.2 优化敏感字段与诊断中状态提示（API Key/Kubeconfig/密钥输入说明、loading 状态）；验证 `make web` 通过。

## 2. 验证与收尾

- [x] 2.1 运行 `make web` 与项目门禁 `make fmt vet test`；记录结果。

## Workflow follow-up

- 审核本 change 规划后再进入实现（`/openspec-apply-change ui-ai-diagnosis-workbench`）。
- 实现完成后按项目流程归档 change。
