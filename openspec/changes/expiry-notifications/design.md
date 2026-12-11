# Design

## Context

见 proposal.md。资源已有 `expires_on/released_at` 与列表筛选；无通知模块。需求：固定收件人、每日一条汇总、30/7/1 天预告、邮件/钉钉/飞书/企业微信。

## Goals / Non-Goals

**Goals:** 每日汇总提醒；4 通道；固定 env 配置；手动触发；发送结果可观测。

**Non-Goals:** 不做 UI 配置/订阅；不做确认回执；不做模板编辑；不做每资源多次自定义提醒。

## Decisions

1. **汇总规则**
   - 查询 `released_at='' AND expires_on in (today+30, today+7, today+1)`（按日期比较，忽略时区细节，使用本地/服务器日期 `date('now','localtime')`）
   - 分组顺序：30 天 / 7 天 / 1 天；每项含名称/类型/owner/department/expires_on
   - 无命中则不发送

2. **通道与配置（env）**
   - 邮件：`OMNIX_SMTP_HOST/PORT/USER/PASS/FROM` + `OMNIX_NOTIFY_EMAIL_TO`（逗号分隔）；用 `net/smtp`
   - 钉钉：`OMNIX_DINGTALK_WEBHOOK`（POST JSON `{"msgtype":"text","text":{"content":...}}`）
   - 飞书：`OMNIX_FEISHU_WEBHOOK`（POST JSON `{"msg_type":"text","content":{"text":...}}`）
   - 企业微信：`OMNIX_WECOM_WEBHOOK`（POST JSON `{"msgtype":"text","text":{"content":...}}`）
   - 未配置必要变量的通道跳过

3. **调度与去重**
   - `OMNIX_NOTIFY_HOUR`（默认 9，24 小时制）；调度器每分钟检查一次，命中小时且当天未发送则执行
   - `notification_sent` 表记录 `(day, kind)` 防止同日重复发送（kind=`expiry_daily`）
   - `OMNIX_NOTIFY_ENABLED` 默认 `false`；为 `true` 时启动调度

4. **手动触发**
   - `POST /api/notifications/expiry/run`（admin/ops），执行同一逻辑；返回各通道结果；手动触发也写入当日去重记录（避免随后定时重复）

5. **失败处理**
   - 单通道失败不影响其他通道；结果汇总返回/记录日志
   - 不 panic

## Risks / Trade-offs

- [SMTP 兼容性] → 仅支持基础 SMTP AUTH/STARTTLS 典型配置；复杂环境后续再扩展。
- [按小时触发] → 进程重启后若当日未发送会在下一次检查补发；可接受。
- [无 UI 配置] → 符合本期“固定收件人”要求。

## Migration Plan

- `CREATE TABLE IF NOT EXISTS notification_sent`。
- 无数据迁移；默认不启用。
