# Proposal

## Why

资源已具备 `expires_on` 与到期筛选，但到期风险仍依赖人工查看列表。需要按固定节奏主动提醒，减少遗漏续费/回收。

## What Changes

- 新增到期通知能力：每日生成一条汇总，覆盖“30/7/1 天后到期”的当前持有资源
- 通道支持：邮件、钉钉、飞书、企业微信；通道由环境变量配置，未配置的通道跳过
- 固定收件人/目标：通过环境变量配置（不做 UI 配置）
- 提供手动触发接口（admin/ops）用于验证；定时任务每日执行一次（按配置时间）
- 不做：自定义提醒规则、按人订阅、通知已读/确认、UI 配置页

## Capabilities

### New Capabilities

- `expiry-notifications`: 资源到期汇总提醒（30/7/1 天）与多通道发送

### Modified Capabilities

（无）

## Impact

- 新增：`internal/app/notify*.go`（汇总/通道发送/调度/去重）、`internal/app/api.go`（手动触发接口）、测试
- 配置（env）：通知开关/时间、各通道 webhook 或 SMTP/收件人
- 依赖：标准库 `net/smtp`/`net/http`；不新增第三方依赖
