# Proposal

## Why

后端当前全部位于 `internal/app` 单包（20 个文件，~6700 行），其中 `db.go` 同时承载模型、校验、迁移、仓储与业务规则，HTTP/同步/通知也在同包耦合。边界不清导致改动半径大、可读性和可测试性下降。需要按分层结构渐进拆分，在不改变行为的前提下建立清晰依赖方向。

## What Changes

- 按分层拆分 `internal/app`：`app`(装配) / `httpapi`(HTTP) / `service`(用例) / `store`(SQLite仓储) / `domain`(模型与校验) / `cloud`(云适配器与同步) / `notify`(到期通知)
- 拆分 `db.go`：模型/常量/校验/错误进入 `domain`，连接/迁移/CRUD 进入 `store`
- 迁移 HTTP、云同步、通知代码到对应包，保持路由与 API 行为不变
- 测试随包迁移并保持通过；不改变对外接口与业务语义

## Capabilities

### New Capabilities

- `backend-layered-structure`: 后端分层代码组织与依赖边界

### Modified Capabilities

（无）

## Impact

- 主要影响：`internal/app/*.go` 重组为多个 `internal/*` 包，`cmd/omnix` 装配调整
- 无 API/DB 行为变更；无新依赖
- 风险：包拆分引发循环依赖与测试可见性问题；需小步迁移并每步跑门禁
