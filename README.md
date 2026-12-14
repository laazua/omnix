# Omnix 运维平台

运维组自用的资源台账：统一录入服务器 / 云主机 / 数据库等资源，支持搜索、筛选、CSV 导入导出、操作日志，以及资源申请与回收工单。

技术栈：Go + SQLite（`modernc.org/sqlite`，纯 Go，无 cgo）；前端 Vue 3 + TypeScript（Vite）。前后端构建统一由根目录 `Makefile` 驱动。

## 打包

```bash
make build
```

产出前端静态资源 `web/dist` 与后端二进制 `./omnix`。服务运行时从 `web/dist` 提供页面，两者需配套构建。

`make help` 查看全部目标。

## 本地三云沙盒

用于本机演示阿里云/腾讯云/AWS 资源管理流程（不调用真实云 SDK）。

```bash
make sandbox
```

- 地址：`http://0.0.0.0:8792`（可用 `OMNIX_SANDBOX_PORT` 覆盖；本机访问 `http://127.0.0.1:8792`）
- 账号：`admin / admin123`
- 数据目录：`.sandbox-cloud/`（独立 DB，不影响现有数据）
- 启动后会预置三家云账号并执行一次全量同步，可在资源台账中按账号再次手动同步

说明：沙盒为固定样例数据，仅用于本地演示；真实云凭证/限流/分页异常仍需真实环境验证。
