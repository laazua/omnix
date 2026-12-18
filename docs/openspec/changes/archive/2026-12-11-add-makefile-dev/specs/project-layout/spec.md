# Spec Delta

## ADDED Requirements

### Requirement: Makefile 提供本地开发启动入口

`Makefile` SHALL 提供 `dev` 目标，用一条命令同时启动后端服务与前端开发服务器，使开发者无需手动执行多条命令或多次打开终端。前端开发服务器 MUST 将 `/api` 请求代理到后端，从而在开发模式下复用真实后端接口；`dev` 目标 MUST NOT 要求先构建 `web/dist`。

#### Scenario: 一条命令启动前后端

- **WHEN** 开发者在仓库根目录执行 `make dev`
- **THEN** 后端监听 `:8000`、前端开发服务器监听 `:5173`，访问 `:5173` 的页面可正常登录并读写数据

#### Scenario: 前端依赖缺失时自动安装

- **WHEN** `web/node_modules` 不存在且开发者执行 `make dev`
- **THEN** 目标先安装前端依赖再启动开发服务器

#### Scenario: 停止开发环境

- **WHEN** 开发者在 `make dev` 运行中按下 Ctrl-C
- **THEN** 后端与前端进程一并结束，不残留监听 `:8000` 的进程
