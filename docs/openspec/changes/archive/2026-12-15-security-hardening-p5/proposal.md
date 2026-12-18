# Proposal

## Why

审计剩余工程类风险：PR 自动合并在 CI 成功后无人工审批门槛（#8），CI workflow 使用可变 action tag（#21）；云沙盒仍有不安全默认密码/全网监听默认值（#23）且会话 token 生成忽略 `crypto/rand` 失败（#26）。这些问题会削弱供应链与发布完整性，并让本地沙盒在默认配置下暴露面过大。

## What Changes

- CI：移除或收紧自动合并（不再仅凭 CI 成功自动 squash merge）；将 GitHub Actions 引用固定到不可变 commit SHA。
- 云沙盒：默认监听 `127.0.0.1`，拒绝已知不安全默认密码（或要求显式设置密码）；`crypto/rand` 失败时 fail-closed，不签发会话。
- 云沙盒 HTTP server 增加超时（补齐 #9 遗留入口）。
- 更新文档/配置示例。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities

- `mock-cloud-console`: 沙盒默认安全配置与会话令牌生成 fail-closed。
- `code-quality-gates`: CI 工作流具备不可变 action pinning 与不绕过人工审查的合并策略。

## Impact

- `.github/workflows/*.yml`
- `cmd/cloud-sandbox/main.go`、`internal/cloudsandbox/server.go`
- 文档：README/.env.example（如涉及）
- 测试：`internal/cloudsandbox/*_test.go`，以及必要的配置/脚本验证
