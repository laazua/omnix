# Proposal

## Why

Omnix 已具备资源台账、工单、发布与动作审计能力，但当受管主机或 K8s 集群上的业务出现线上故障时，运维仍需在平台外手工登录环境排查。需要在平台内提供 AI 辅助诊断能力，基于受信任连接采集证据并输出可执行的修复步骤建议。

## What Changes

- 新增独立“诊断连接”管理：支持 SSH 主机与 K8s（kubeconfig）连接，凭据加密存储，可关联资源并复用。
- 新增 AI 诊断流程（首版只诊断不执行修复）：用户输入故障现象后，系统按连接类型执行预设只读白名单采集，采集结果脱敏/截断后调用 OpenAI-compatible 模型生成诊断报告（结论、证据、可能原因、分步修复建议、风险提示）。
- 新增诊断记录与审计：记录发起人、目标连接、时间、模型、采集摘要与报告结果。
- 新增 AI 模型通用配置（OpenAI-compatible `base_url/api_key/model`），密钥加密存储。
- 新增前端诊断入口/页面与对应权限控制。

## Capabilities

### New Capabilities

- `ai-ops-diagnosis`: 诊断连接管理、只读证据采集、AI 诊断报告生成与诊断记录审计。

### Modified Capabilities

- `rbac-access-control`: 新增 AI 诊断相关权限点并纳入默认角色/迁移策略。
- `web-frontend`: 新增 AI 诊断连接/诊断页面入口与按权限展示。

## Impact

- 后端：新增诊断连接/模型配置/诊断执行存储与 API；SSH/K8s 只读采集器；OpenAI-compatible 调用适配；审计与脱敏。
- 前端：`web/src` 新增诊断连接与诊断页面、路由、导航。
- 安全：凭据加密、命令白名单、超时/输出大小限制、日志脱敏、RBAC、审计。
- 依赖：SSH 客户端与 K8s API/命令访问方式（实现阶段选型）；OpenAI-compatible HTTP 接口。
