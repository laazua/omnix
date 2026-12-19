# Design

## Context

见 `proposal.md`。工单功能当前贯穿前端路由/页面/导航、后端 API/store/domain、RBAC 默认权限与角色绑定、以及多份 OpenSpec 主规范。用户确认采用方案 A：移除功能但保留 `ticket` / `ticket_log` 表与历史数据。

## Goals / Non-Goals

**Goals:**
- 移除工单功能的全部用户可见入口与后端能力（路由、页面、API、权限、默认授权、相关测试）。
- 同步更新受影响的 OpenSpec 主规范，使规范与代码一致。
- 保留历史 `ticket` / `ticket_log` 数据表，不做破坏性迁移。

**Non-Goals:**
- 不删除 `ticket` / `ticket_log` 表或历史数据。
- 不新增替代工单的流程。
- 不改动与工单无关的资源/发布/诊断/RBAC 通用能力。

## Decisions

- **数据保留（方案 A）**：不新增 drop-table 迁移；现有表留存。代码不再读写工单表（除非历史迁移已存在且无害）。
- **RBAC**：从默认权限种子移除 `resource.tickets` / `resource.tickets.approve` / `resource.tickets.manage`，并从默认角色（admin/ops/requester）绑定中移除对应项；前端权限引用/菜单项一并删除。已有库中已存在的旧权限记录不做强制破坏性清理（避免误伤自定义库），但代码不再依赖。
- **资源删除保护**：原“存在未完成工单则拒绝删除资源”保护随工单能力退役一并移除（对应 spec delta）。
- **dev-resource-reset**：不再清理 ticket/ticket_log；保留现有表数据。
- **前端入口**：删除 `/tickets*` 路由、三个视图、App 导航项、Home/ResourceDetail 中工单入口与 API 调用。
- **后端**：删除 ticket handler/路由/DTO/store/domain/model/测试；清理仅因工单存在的辅助代码。

## Risks / Trade-offs

- [已有库遗留 ticket 权限/角色绑定] → 不强删数据；功能入口已移除，不影响安全边界。 
- [遗漏引用导致编译/测试失败] → 以 `rg "ticket|Ticket"` + `go test`/`web build`/`make e2e` 收敛。
- [“回收工单”入口在资源详情] → 一并移除，避免死链。

## Migration Plan

- 部署新版本后工单页面/API 不再可用；历史数据仍在 DB 中。
- 无回滚数据迁移需求；回滚代码即可恢复旧行为（数据未删）。

## Open Questions

- 无（范围与数据策略已确认）。
