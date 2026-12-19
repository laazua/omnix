# Resource Requests Specification

## Purpose

（已退役）资源申请/工单审批能力已从 Omnix 移除；历史 `ticket` / `ticket_log` 数据表可保留但不再有产品入口或 API。

## Requirements

### Requirement: 工单能力退役

系统 MUST NOT 暴露资源申请/工单审批的页面入口或 `/api/tickets*` API；历史工单数据可保留但不作为活跃业务能力。

#### Scenario: 工单入口不存在

- **WHEN** 用户访问历史工单路由或调用历史工单 API
- **THEN** 系统不提供工单业务功能（前端无入口，API 不存在）
