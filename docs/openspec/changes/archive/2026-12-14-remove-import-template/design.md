# Design

## Context

模板下载由三部分组成：`importTemplate` handler、两条路由（`/api/import/template` 与兼容路径 `/import/template`）、前端菜单项与 `importTemplateUrl`。CSV 导入读取用户上传文件的自定义表头，不依赖模板接口；导出使用独立的 `exportCSV`。因此删除是自包含的。

## Goals / Non-Goals

**Goals:**

- 彻底删除模板下载入口与接口，避免留下仍可访问但无人维护的路径。
- 保持 CSV 导入、导出与其它录入方式行为不变。

**Non-Goals:**

- 不改变导入表头兼容策略（仍接受旧列头与任意合法列顺序）。
- 不调整导入弹窗的交互与错误展示。
- 不引入替代的模板说明页面。

## Decisions

- **直接删除而非保留 404 占位或重定向**：唯一消费者是自家页面与 e2e；保留兼容路由只会增加维护面。对外部书签/脚本的影响在 proposal 中标记为 BREAKING。
- **同时删除 `TestTemplateColumns`**：接口不存在后测试无意义；导入测试继续覆盖列头兼容与原子校验。
- **前端只删菜单项与客户端方法**：`Resources.vue` 的弹窗提示改为不再引导用户下载模板。
- **规格中把导入与导出拆成两条需求**：MODIFIED 不能删除场景，拆分后“下载导入模板”场景随旧需求一起移除，导入与导出各自只保留真实行为。

## Risks / Trade-offs

- [外部脚本或书签依赖 `/import/template`] → 升级后返回 404；导入接口 `/api/import` 不受影响。
- [用户失去字段格式参考] → 导入仍接受任意合法列头，字段要求由错误提示与导出文件体现。
