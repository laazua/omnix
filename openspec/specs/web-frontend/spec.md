# Web Frontend Specification

## Purpose
TBD - Update purpose after archive.
<!-- shortcut: purpose missing from delta, fill in when clarifying frontend scope -->

## Requirements

### Requirement: Vue3+TypeScript 单页前端

系统 SHALL 提供基于 Vue3 + TypeScript 的单页前端，覆盖现有登录、资源、工单、用户管理页面与操作入口。

#### Scenario: 访问页面

- **WHEN** 用户访问受支持的前端路由
- **THEN** 服务返回 SPA 页面并由前端路由渲染对应视图

#### Scenario: 未登录访问受保护页面

- **WHEN** 未登录用户访问受保护页面
- **THEN** 前端跳转到登录页

### Requirement: JSON API 支撑现有业务

系统 SHALL 提供 JSON API 供前端完成现有资源/工单/用户/同步/操作触发等业务动作，业务结果与现有规则一致。

#### Scenario: 资源与工单操作

- **WHEN** 前端调用资源或工单 API
- **THEN** 后端按现有权限与校验规则处理并返回结构化结果

#### Scenario: 会话与 CSRF

- **WHEN** 前端调用需要鉴权或写入的 API
- **THEN** 系统沿用现有会话 Cookie 与 CSRF 校验规则
