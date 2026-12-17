# Design

## Context

见 `proposal.md`。当前 `OMNIX_CLOUD_MODE=sandbox` 时 Omnix 使用 `SandboxProviderRegistry`（`internal/cloud/sandbox_provider.go`）返回固定样例；真实 provider（`AliyunProvider/TencentProvider/AWSProvider`）已支持 endpoint 非空时走 `listInstancesFromEndpoint()`。README 的 cloud-sandbox 联调流程要求 sandbox 模式下通过 endpoint 同步。

## Goals / Non-Goals

**Goals:**
- sandbox 模式下 endpoint 配置生效，能同步 cloud-sandbox 创建的数据。
- 无 endpoint 时保持现有内置样例，维持离线演示能力。

**Non-Goals:**
- 不改变普通模式、API、DB、前端。
- 不修改 endpoint 安全校验规则（sandbox 模式已允许本地/内网地址）。

## Decisions

- **在 `SandboxProvider.ListInstances` 中优先走 endpoint**：当 `account.Endpoint` 非空时调用现有 `listInstancesFromEndpoint(ctx, account, p.name, region)`；为空时返回原硬编码样例。理由：改动最小，保持 `SandboxProviderRegistry`/启动装配不变，兼容无 endpoint 的旧沙盒用法。备选：sandbox 模式切回 `DefaultProviderRegistry`，但会让无 endpoint 账号走真实 SDK，破坏离线沙盒。
- **复用现有 endpoint 拉取与校验**：不新增 HTTP 客户端逻辑，沿用 `ValidateCloudEndpoint`、响应大小限制、禁止重定向等已有约束。

## Risks / Trade-offs

- [endpoint 返回错误被当作同步失败] → 与现有 endpoint 同步语义一致，错误汇总到同步结果；不回退到硬编码样例，避免“看起来成功但数据不是你创建的”。
- [行为变化影响依赖硬编码样例的沙盒账号] → 仅 endpoint 非空账号受影响；无 endpoint 保持不变。
