# expiry-notifications Specification

## Purpose

对即将到期的当前持有资源按固定节奏发送汇总提醒，支持邮件/钉钉/飞书/企业微信通道，降低续费与回收遗漏风险。

## Requirements

### Requirement: 到期汇总提醒

系统 SHALL 每日生成一次资源到期汇总通知，范围为当前持有（`released_at` 为空）且 `expires_on` 命中 30 天、7 天、1 天后到期的资源。汇总 MUST 按 30/7/1 分组列出资源关键信息（至少名称、类型、负责人/部门、到期日）。

#### Scenario: 命中 30/7/1 天预告

- **WHEN** 每日通知任务执行且存在 expires_on 为今天+30、今天+7 或今天+1 的当前持有资源
- **THEN** 系统生成包含对应分组的单条汇总通知

#### Scenario: 无到期资源

- **WHEN** 每日通知任务执行且无命中资源
- **THEN** 系统不发送空通知（或记录“无到期项”日志），不向通道发送空消息

#### Scenario: 已回收资源不提醒

- **WHEN** 资源已设置 `released_at`
- **THEN** 该资源不出现在到期汇总中

### Requirement: 多通道发送与固定收件人

系统 SHALL 支持邮件、钉钉、飞书、企业微信通道；每个通道的目标/凭证由环境变量固定配置。未配置的通道 MUST 被跳过且不影响其他通道。发送结果、日志与错误信息 MUST NOT 暴露 webhook 完整 URL、token、密钥或其他敏感凭证。

#### Scenario: 多通道发送

- **WHEN** 多个通道已配置且汇总非空
- **THEN** 系统向每个已配置通道发送同一份汇总内容，并记录每个通道的发送结果

#### Scenario: 通道未配置

- **WHEN** 某通道缺少必要环境变量
- **THEN** 系统跳过该通道并记录原因，不导致整体任务 panic

#### Scenario: 发送失败隔离

- **WHEN** 某通道发送失败
- **THEN** 系统记录失败原因并继续发送其他通道

#### Scenario: 失败信息不泄露密钥

- **WHEN** webhook 通道发送失败且底层错误包含目标地址或凭证信息
- **THEN** 系统返回/记录的结果仅包含通道名与脱敏后的失败原因，不包含 webhook 完整 URL 或 token

### Requirement: 手动触发与定时执行

系统 SHALL 支持定时每日执行与管理员/运维手动触发。手动触发 MUST 复用相同的汇总与发送逻辑。

#### Scenario: 手动触发

- **WHEN** admin 或 ops 调用手动触发接口
- **THEN** 系统立即执行一次汇总发送并返回各通道结果

#### Scenario: 权限控制

- **WHEN** requester 调用手动触发接口
- **THEN** 系统拒绝并返回权限不足
