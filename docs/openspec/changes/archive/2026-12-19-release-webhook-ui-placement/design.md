# Design

## Context

见 `proposal.md`。当前 Webhook 配置块位于任务详情（日志）卡片内，详情由 `release.logs` 控制打开，Webhook 管理由 `release.tasks` 控制显示，入口与语义不匹配。

## Goals / Non-Goals

**Goals:**
- Webhook 配置有独立入口（列表 `Webhook` 按钮 -> 独立面板）。
- 编辑已有任务抽屉可看到同一配置。
- 保持现有 API/权限/触发行为不变。

**Non-Goals:**
- 不新增后端接口、不改 token/触发逻辑。
- 不重做发布任务页面整体布局。

## Decisions

- **独立面板**：列表行新增 `Webhook` 按钮（`release.tasks` 可见），打开专用 Drawer/面板展示 URL、复制、重新生成、启用/禁用、说明。
- **编辑抽屉同步展示**：仅编辑已有任务（有 id）时展示 Webhook 区块；新建任务不展示（保存后可从列表进入）。
- **日志详情清理**：移除详情卡片中的 Webhook 块，避免重复与语义混淆。

## Risks / Trade-offs

- [用户习惯变化] → 新入口更符合“配置”语义；按钮文案直观。 

## Migration Plan

- 无。

## Open Questions

<!-- None. -->
