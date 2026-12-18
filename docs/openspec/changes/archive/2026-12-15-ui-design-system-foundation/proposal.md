# Proposal

## Why

Omnix 前端已具备可用的页面与主题基调，但样式 token/组件规则/页面模板分散在单个 `style.css` 与各页面内联写法中，导致交互状态不统一、信息层级偏平、可维护性下降。需要先建立统一的 UI 基础层，为后续页面逐步迁移提供一致规范。

## What Changes

- 建立前端设计基线：整理颜色/字号/间距/圆角/阴影/动效 token，统一基础样式与组件样式分层。
- 统一通用交互组件规范：Button、Input/Select/Textarea、Table、Badge、Alert/Flash、Dialog、Toast、Empty、Skeleton/Loading、确认反馈与 `:focus-visible` 可达性状态。
- 优化应用壳层：侧栏/顶栏/内容区间距与层级一致化，增加页面头（标题、描述、主次操作区）与面包屑/上下文区的统一模式；保持现有路由与权限行为不变。
- 统一页面状态反馈：加载、空数据、错误、提交中、禁用、危险操作确认的展示模式（首批落地到壳层与公共组件/样板）。
- 不改变后端 API、权限模型与业务数据流。

## Capabilities

### New Capabilities

- （无）

### Modified Capabilities

- `web-frontend`: 补充前端壳层、统一交互反馈与可访问状态的需求（页面头/面包屑、焦点可见、加载/空/错误/确认反馈一致性），不改变现有路由权限规则与业务接口契约。

## Impact

- 前端：`web/src/style.css`（拆分/重组）、`web/src/App.vue`、通用组件（新增 Toast/Dialog/页面头等小组件）、各视图逐步复用统一 class/组件。
- 后端：无。
- API：无。
- 风险：视觉回归与样式覆盖冲突；通过按页面模板分批迁移、保留现有 class 兼容、构建与手动冒烟控制。
