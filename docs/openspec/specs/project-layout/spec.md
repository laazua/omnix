# project-layout Specification

## Purpose

约束 Omnix 仓库采用标准 Go 项目布局：入口在 `cmd/omnix/`、业务代码在 `internal/`、根目录保持简洁；前后端构建与校验命令统一由仓库根目录的 Makefile 暴露，避免同一命令在 README、CI 与本地各写一份。

## Requirements

### Requirement: 标准 Go 项目目录结构

项目 SHALL 采用标准 Go 布局组织代码：入口位于 `cmd/omnix/`，业务代码位于 `internal/`；仓库根目录 MUST NOT 堆放业务 Go 源码文件。

#### Scenario: 构建与运行

- **WHEN** 开发者从仓库根目录构建或运行服务
- **THEN** 可通过 `go build ./cmd/omnix`（或等价的 `cmd/omnix` 入口）构建，运行行为与重构前一致

#### Scenario: 根目录保持简洁

- **WHEN** 查看仓库根目录
- **THEN** 根目录仅包含入口目录、internal 包、资源/配置/文档/CI 等必要目录与文件（OpenSpec 工作区位于 `docs/openspec/`），不包含散落的业务 `.go` 源码

### Requirement: Makefile 作为统一构建入口

仓库根目录 SHALL 提供 `Makefile`，作为前后端构建的唯一入口。`make build` MUST 先构建前端静态资源到 `web/dist`，再构建后端二进制，使产物可直接运行；开发者 MUST NOT 需要手动执行 `npm run build` 与 `go build` 的组合。

#### Scenario: 一次命令得到配套产物

- **WHEN** 开发者在仓库根目录执行 `make build`
- **THEN** 生成 `web/dist` 与 `./omnix`，且运行 `./omnix` 时 SPA 页面可正常访问

#### Scenario: 前端构建失败不产出后端二进制

- **WHEN** 前端构建失败（例如 `web/` 有 TypeScript 错误）
- **THEN** `make build` 以非零状态退出，且不留下可运行但缺少前端资源的 `./omnix`

### Requirement: Makefile 覆盖校验与测试命令

`Makefile` SHALL 提供 `fmt`、`vet`、`test`、`e2e`、`clean` 目标，分别执行格式检查、静态检查、后端单元测试、浏览器端到端测试与产物清理。任一目标底层命令失败时 MUST 以非零状态退出。`make e2e` MUST 先确保 `web/dist` 为最新构建。

#### Scenario: 测试失败可见

- **WHEN** `go test ./...` 失败并执行 `make test`
- **THEN** `make test` 返回非零状态

#### Scenario: E2E 使用最新前端产物

- **WHEN** 开发者修改了 `web/` 源码后执行 `make e2e`
- **THEN** 端到端测试基于重新构建的 `web/dist` 运行，而不是旧的构建结果

### Requirement: Makefile 提供本地开发启动入口

`Makefile` SHALL 提供 `dev` 目标，用一条命令同时启动后端服务与前端开发服务器，使开发者无需手动执行多条命令或多次打开终端。前端开发服务器 MUST 将 `/api` 请求代理到后端，从而在开发模式下复用真实后端接口；`dev` 目标 MUST NOT 要求先构建 `web/dist`。前端开发服务器 MUST 监听所有网卡，使同一网络内的其他设备可通过开发机地址访问开发页面。

#### Scenario: 一条命令启动前后端

- **WHEN** 开发者在仓库根目录执行 `make dev`
- **THEN** 后端监听 `:8000`、前端开发服务器监听 `:5173`，访问 `:5173` 的页面可正常登录并读写数据

#### Scenario: 内网其他设备访问

- **WHEN** 同一网络内的另一台设备用开发机 IP 访问前端开发服务器端口
- **THEN** 页面可正常加载，且调用 `/api` 时同样经开发服务器代理到后端

#### Scenario: 前端依赖缺失时自动安装

- **WHEN** `web/node_modules` 不存在且开发者执行 `make dev`
- **THEN** 目标先安装前端依赖再启动开发服务器

#### Scenario: 停止开发环境

- **WHEN** 开发者在 `make dev` 运行中按下 Ctrl-C
- **THEN** 后端与前端进程一并结束，不残留监听 `:8000` 的进程
