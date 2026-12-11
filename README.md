# Omnix 运维平台

运维组自用的资源台账：统一录入服务器 / 云主机 / 数据库等资源，支持搜索、筛选、CSV 导入导出、操作日志，以及资源申请与回收工单。

技术栈：Go + SQLite（`modernc.org/sqlite`，纯 Go，无 cgo）；前端 Vue 3 + TypeScript（Vite）。前后端构建统一由根目录 `Makefile` 驱动。

## 打包

```bash
make build
```

产出前端静态资源 `web/dist` 与后端二进制 `./omnix`。服务运行时从 `web/dist` 提供页面，两者需配套构建。

`make help` 查看全部目标。
