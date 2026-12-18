# Proposal

## Why

项目当前用 Python + FastAPI 实现。团队希望改用 Go 技术栈，以获得单一静态二进制、更简单的部署和统一的团队语言。这是实现层的替换，用户可见行为已经由现有主 spec 定义，不需要改变。

## What Changes

- 用 Go 重写服务端实现，保持 URL 路由、表单字段、页面行为与现有版本一致。
- 继续使用同一个 SQLite 数据库文件与完全相同的表结构，已有数据无需迁移。
- 继续兼容现有 `pbkdf2_sha256` 密码哈希，已有账号无需重置密码。
- 保留全部能力：登录与角色、资源增删改查、搜索筛选、CSV 导入导出、操作日志、资源申请与回收工单。
- 切换完成后删除 Python 代码与依赖，更新 README。
- **BREAKING**: 会话 Cookie 签名方式改变，升级后所有用户需要重新登录一次（不影响账号与数据）。

## Capabilities

### New Capabilities

无。行为不变，不新增或修改 spec 能力。

### Modified Capabilities

无。现有 `resource-ledger` 与 `resource-requests` 主 spec 继续作为行为契约。

## Impact

- 代码：`app.py`、`db.py`、`tests/` 由 Go 实现替代；新增 `go.mod`、`go.sum`、`*.go`。
- 依赖：`modernc.org/sqlite`（纯 Go，无 cgo）与 `golang.org/x/crypto`（PBKDF2）。
- 数据：`omnix.db` 表结构、密码哈希、时间格式保持兼容。
- 部署：由 `uv run uvicorn` 改为编译后的单一二进制；环境变量 `OMNIX_DB`、`OMNIX_SECRET` 语义不变。
