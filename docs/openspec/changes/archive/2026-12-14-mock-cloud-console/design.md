# Design

## Context

当前 provider 直接调用真实云 SDK；云账号无 endpoint 字段。用户需要独立云平台页面造数，Omnix 通过同步拉取。

## Goals / Non-Goals

**Goals:**

- 独立 mock cloud console（Web）可管理三家云实例数据。
- Omnix 通过云账号 endpoint 同步 mock 数据。
- 复用现有 Omnix 资源管理全链路。

**Non-Goals:**

- 不模拟真实云签名协议。
- 不做完整云平台所有产品，只做与当前同步字段相关的实例资源。
- 不把 mock 数据写入 Omnix DB。

## Decisions

- **独立服务 `cmd/cloud-sandbox`**：提供登录页、三平台实例 CRUD 页面、mock API；独立 sqlite 存储。
- **Mock API 简单 JSON**：`GET /mock/{provider}/instances?region=` 返回实例数组，Omnix sandbox endpoint client 调用。
- **CloudAccount 增加 `endpoint` 列**：空=真实云；非空=请求 endpoint。provider 逻辑：若 endpoint 非空走 HTTP JSON client，否则走真实 SDK。
- **前端云账号表单加 endpoint**：标注“沙盒/自定义 endpoint（可选）”。

## Risks / Trade-offs

- [DB 迁移] → 加列兼容旧库，默认空字符串。
- [endpoint SSRF 风险] → 仅 admin 配置；限制 http/https；文档提示本地使用。
- [独立服务增加维护] → 保持极小，仅实例 CRUD+列表 API。
