# Proposal

## Why

AI 助手当前诊断执行为同步请求（前端等待后端采集与模型调用完成），且缺少模型配置/诊断连接的独立测试入口，导致配置错误只能在真实诊断时暴露、失败时排查成本高、长时间执行时用户感知不清晰。A1 先在不引入异步任务模型的前提下提升可靠性与交互可诊断性。

## What Changes

- 新增“测试模型配置”能力：在不落库敏感明文、不泄露密钥的前提下，对已保存/当前输入的 OpenAI-compatible 配置做可理解的连通性与鉴权测试反馈。
- 新增“测试诊断连接”能力：按连接类型执行只读、受限的连通性/鉴权探测（复用现有 SSH/K8s 认证与脱敏约束），返回可理解的成功/失败原因，不执行修复动作。
- 优化诊断执行交互：保持同步执行模型不变，但前端明确展示执行中状态、耗时/超时类失败提示，并在失败时保留并展示已采集证据与错误信息，避免“空白等待/失败无上下文”。
- 不做异步化（A2，后台任务+轮询状态机）与对话式追问；本次不改变诊断只读白名单与密钥安全约束。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `ai-ops-diagnosis`: 增加模型配置测试与诊断连接测试的只读探测要求；明确测试/失败反馈不泄露凭据。
- `web-frontend`: AI 助手页面提供模型测试、连接测试与同步诊断执行中的状态/错误/证据反馈。

## Impact

- 后端：`internal/httpapi/diagnosis.go`、`internal/diagnosis/*`（新增测试探测逻辑/接口处理，复用现有鉴权与脱敏）。
- 前端：`web/src/views/Assistant.vue`（测试按钮、执行状态与结果反馈）、`web/src/api/client.ts`（如新增接口）。
- 规范：`docs/openspec/specs/ai-ops-diagnosis/spec.md`、`docs/openspec/specs/web-frontend/spec.md` 通过 delta 更新。
- 安全：测试与诊断继续遵守只读、超时/输出限制、脱敏、密钥不回显；不新增写入类操作。
