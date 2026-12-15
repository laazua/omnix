# Tasks

## 1. 设计基线与样式分层

- [x] 1.1 拆分 `web/src/style.css` 为分层样式（tokens/base/components/layout 或等价结构）并在入口统一引入，保留现有 class 兼容；验证 `make web` 通过。
- [x] 1.2 统一基础控件样式（button/input/select/textarea/table/badge/alert/card）与 `:focus-visible`/disabled/loading 状态；验证键盘 Tab 可见焦点、`make web` 通过。

## 2. 通用反馈组件

- [x] 2.1 新增统一页面状态组件/模式（PageHeader、空状态、加载状态、错误/成功反馈）并在 App 壳层或示范页接入；验证示范页加载/空/错误状态可见，`make web` 通过。
- [x] 2.2 新增 Toast/ConfirmDialog（或等价轻量组件）替换危险操作的原生 `confirm/alert`（至少覆盖一处删除/危险操作示范）；验证取消不提交、确认后提交且有结果反馈，`make web` 通过。

## 3. 壳层与示范页迁移

- [x] 3.1 调整 `App.vue` 壳层（页面头/上下文区、侧栏与顶栏一致性、响应式细节）且不改变路由与权限行为；验证现有菜单权限过滤/路由跳转正常，`make web` 通过。
- [x] 3.2 迁移 1-2 个代表页面（如资源列表 + AI 诊断页）使用新页面头/状态/反馈模式，作为后续 Slice 2 模板；验证页面功能不变、构建通过。

## 4. 验证与收尾

- [x] 4.1 运行 `make web` 与项目门禁 `make fmt vet test`；按需做关键页面手动冒烟（登录/资源列表/诊断页/删除确认），记录结果。

## Workflow follow-up

- 审核本 change 规划后再进入实现（`/openspec-apply-change ui-design-system-foundation`）。
- 实现按 Slice 逐步提交，完成后按项目流程归档 change。
