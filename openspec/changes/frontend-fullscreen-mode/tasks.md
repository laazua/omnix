# Tasks

## 1. 全屏模式

- [x] 1.1 在 `web/src/App.vue` 顶栏增加全屏切换按钮：点击切换 `document.documentElement` 全屏，监听 `fullscreenchange` 同步状态；失败时静默保持原状态。验证：`npm -C web run build` 通过。
- [x] 1.2 在 `web/src/style.css` 补充全屏按钮样式（与顶栏现有按钮一致）。验证：按钮在顶栏不挤压布局。

## 2. 验证

- [x] 2.1 更新 `e2e/specs.spec.js`：登录后断言顶栏存在全屏按钮；点击后按钮文案切换（若环境允许全屏则断言 fullscreen 状态）。验证：`npm -C e2e test` 通过。
- [x] 2.2 运行 `make fmt vet test web`，确认无回归。

## Workflow follow-up

- 归档时把“前端全屏模式”需求同步到主 `web-frontend` spec。
