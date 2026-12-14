# Design

## Context

应用壳在 `web/src/App.vue`，顶栏已有侧栏收起按钮与用户信息。全屏只涉及浏览器 DOM API，无后端依赖。

## Goals / Non-Goals

**Goals:**

- 一键进入/退出全屏，状态与浏览器真实全屏状态一致。
- 不影响现有路由、权限、侧栏收起行为。

**Non-Goals:**

- 不做“仅内容区全屏”的局部模式。
- 不持久化全屏状态（刷新后由浏览器决定，默认非全屏）。
- 不处理不支持 Fullscreen API 的旧浏览器特殊降级 UI。

## Decisions

- **对 `document.documentElement` 调 fullscreen**：覆盖整个应用壳，效果与用户预期一致；退出用 `document.exitFullscreen()`。
- **用 `fullscreenchange` 同步本地 `isFullscreen` ref**：避免 Esc 退出后按钮状态错误。
- **按钮放在顶栏右侧用户信息前**：与“收起菜单”形成视图控制区，易发现且不挤占标题。
- **按钮文案/图标简单明确**：用文本按钮（`全屏`/`退出全屏`）或现有 icon 风格；实现时选最小改动。

## Risks / Trade-offs

- [浏览器可能拒绝非用户手势全屏] → 仅在点击事件中调用 API；失败时保持当前状态不报错打扰。
- [自动化测试中 Fullscreen API 受限] → e2e 验证按钮存在、点击后文案切换逻辑可测；必要时降级为单元/手工验证。
