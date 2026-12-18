# Proposal

## Why

运维台账与工单页面信息密度高，在小屏或需要专注查看列表/详情时，浏览器地址栏和系统边栏会占用空间。前端需要一个全屏模式入口，让用户一键进入/退出全屏。

## What Changes

- 在应用顶栏增加全屏切换按钮（进入全屏/退出全屏）。
- 点击后调用浏览器 Fullscreen API 对整个应用页面切换全屏；支持 Esc 或再次点击退出。
- 按钮状态随 `fullscreenchange` 同步，避免状态不一致。
- 登录页不显示该按钮（登录页不使用应用壳）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `web-frontend`：新增前端全屏模式交互要求。

## Impact

- 前端：`web/src/App.vue`、必要时 `web/src/style.css`、`web/src/components/Icon.vue`（若复用图标）。
- API/数据库/权限：无变更。
- 测试：补充/更新 e2e 覆盖全屏按钮可见与状态切换（受浏览器全屏权限限制时仅验证按钮与调用路径）。
