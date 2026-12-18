# Proposal

## Why

登录页 Gopher 注视动画丢失：鼠标悬停或聚焦登录表单时，`lookAtForm` 状态已切换，但缺少对应 `.looking` 样式规则，导致 Gopher 不会“伸长脖子/看向表单”。

## What Changes

- 恢复登录页 Gopher 在表单聚焦/悬停时的注视动画 CSS（头部上移/前倾、瞳孔位移等），与现有 `lookAtForm` 切换逻辑匹配。
- 不改变登录逻辑、接口或权限行为。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities

<!-- None (no spec-level requirement change; restoring existing UI behavior). -->

## Impact

- 前端：`web/src/style.css`（登录页 Gopher 动画样式）。
- 无后端/API/数据变更。
