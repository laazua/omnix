# Web Frontend Specification

## Purpose
定义 Omnix 的浏览器端体验：由 Vue3 + TypeScript 单页应用承载登录、资源台账、工单、用户管理与资源操作等全部页面交互；页面数据一律通过后端 `/api/*` 读写，服务端只提供页面外壳与 JSON，不参与页面渲染。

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

### Requirement: 按权限控制菜单与路由访问
系统 SHALL 根据当前登录用户的有效权限控制前端菜单可见性与路由访问；父路由与子路由 MUST 均可按权限码单独控制。

#### Scenario: 无父路由权限时隐藏菜单
- **WHEN** 登录用户不具备某父路由及其子路由所需的任何权限
- **THEN** 前端侧边栏不显示该父路由分组

#### Scenario: 子路由无权限时隐藏子菜单
- **WHEN** 登录用户具备某父路由下部分子路由权限但不具备另一子路由权限
- **THEN** 前端仅显示该用户有权限的子路由项

#### Scenario: 无权限直接访问路由
- **WHEN** 登录用户通过地址栏访问其无权限的前端路由
- **THEN** 前端阻止进入该页面并跳转到有权限的默认页面或提示无权限

#### Scenario: 有权限访问路由
- **WHEN** 登录用户访问其具备权限的前端路由
- **THEN** 前端正常渲染对应页面并加载所需数据
