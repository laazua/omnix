# Proposal

## Why

`make cloud-sandbox` 提供了可创建实例的独立模拟云平台，但 Omnix 在 `OMNIX_CLOUD_MODE=sandbox` 下同步时固定返回内置硬编码样例，不会读取云账号配置的 endpoint，导致用户在 cloud-sandbox 中创建的数据无法被同步。需要让沙盒模式在配置 endpoint 时拉取 mock API 数据，同时保留无 endpoint 时的内置样例行为。

## What Changes

- 沙盒模式下，云账号配置了 endpoint 时，按 endpoint 的 mock API 同步实例数据（与 README 的 cloud-sandbox 联调流程一致）。
- 沙盒模式下，云账号未配置 endpoint 时，继续返回内置样例实例，不调用真实云 SDK。
- 不改变普通模式行为、云账号 endpoint 校验规则、upsert/权限/同步汇总语义。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `local-cloud-sandbox`: “本地三云沙盒同步”在账号配置 endpoint 时改为通过 endpoint 拉取 mock 数据，未配置 endpoint 时保留内置样例。

## Impact

- `internal/cloud/sandbox_provider.go`（或沙盒 provider 注册/同步路径）：支持 endpoint 优先。
- `internal/cloud/*_test.go`：补充 endpoint+沙盒模式回归测试。
- 不涉及前端、API 契约、数据库结构。
