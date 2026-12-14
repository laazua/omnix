# Tasks

## 1. 页面重构

- [x] 1.1 重构 `web/src/views/Resources.vue` 操作区：保留“新增资源”主按钮与“导出当前结果”，新增“更多”菜单收纳导入 CSV、模板下载、同步云资源；将 CSV 导入改为 `<dialog>` 弹窗并保留字段错误表格；同步状态改为单行提示。验证：`npm -C web run build` 通过。
- [x] 1.2 在 `web/src/style.css` 增加菜单、弹窗与同步状态行样式，保证窄屏下操作区换行且菜单不溢出。验证：`npm -C web run build` 通过，桌面与窄屏布局无遮挡。

## 2. 回归验证

- [x] 2.1 更新 `e2e/specs.spec.js`：CSV 用例改为从“更多”→“导入 CSV”打开弹窗后上传；新增断言覆盖三种录入入口可达，以及申请人看不到录入入口与同步状态。验证：`npm -C e2e test` 全部通过。
- [x] 2.2 运行 `make fmt vet test web`，确认后端无回归且前端构建通过。

## Workflow follow-up

- 归档时把 delta 中“资源台账录入入口聚合”同步到主 `web-frontend` spec。
