# Design

## 目标与约束

- 行为、路由、表单字段、页面结构与现有 Python 版本一致，主 spec 不变。
- 打开同一个 SQLite 文件，表结构、列名、约束、时间格式、密码哈希格式全部保持兼容。
- 不引入 Web 框架、ORM 或前端构建，单二进制部署。

## 技术选型

| 关注点 | 选择 | 理由 |
|---|---|---|
| HTTP | 标准库 `net/http` + Go 1.22 方法路由 | CRUD 足够，无框架依赖 |
| 模板 | 标准库 `html/template` | 继续服务端渲染，模板逐一移植 |
| 数据库 | `modernc.org/sqlite` | 纯 Go、无 cgo、交叉编译简单 |
| 密码 | `golang.org/x/crypto/pbkdf2` + SHA-256 | 兼容现有哈希格式 |
| 会话 | 自写 HMAC-SHA256 签名 Cookie | 只存用户名，无外部依赖 |
| 测试 | 标准库 `testing` + `net/http/httptest` | 把现有 pytest 场景逐条翻译 |

## 目录结构

```
main.go         启动、配置、init-admin
db.go           数据层：schema、迁移、认证、资源、工单
handlers.go     HTTP 处理器、权限判断、模板渲染
session.go      签名 Cookie 会话
templates/      由 Jinja2 模板移植
static/style.css 原样保留
*_test.go       httptest 集成测试
```

## 数据兼容

- DDL 与 Python 版逐字一致，只使用 `CREATE TABLE IF NOT EXISTS`。
- 保留 `user` 表角色迁移逻辑：检测 `sqlite_master` 中 user 定义是否包含 `requester`，不含则重命名重建并回填。
- 密码哈希：解析 `pbkdf2_sha256$<iterations>$<salt_hex>$<hash_hex>`，用 `pbkdf2.Key` 校验；新密码继续按同一格式生成。
- 时间：Python `datetime.now(timezone.utc).isoformat(timespec="seconds")` 输出形如 `2026-12-09T02:32:52+00:00`。Go 使用固定格式 `2006-01-02T15:04:05+00:00`，保证字符串排序与显示不变。
- `tags`、`attributes`、日志 `changes` 继续存 JSON 文本。
- SQLite 通过 `database/sql` 使用单连接（`SetMaxOpenConns(1)`），避免写锁竞争。

## 会话方案

Cookie `omnix_session` 的值为 `<username>\n<hmac_sha256(username, OMNIX_SECRET)HEX>`（URL 编码），服务端校验签名后读取用户名。`OMNIX_SECRET` 默认值保持 `dev-only-secret`。旧会话失效，用户重新登录一次。

## 权限映射

- `admin`：审批、用户管理、资源写操作、工单处理。
- `ops`：资源写操作、工单处理，不能审批或管理用户。
- `requester`：只读资源，可提交/查看/取消自己的工单。
- 处理器内统一使用 `isStaff` / `requireAdmin`，与 Python 版一致。

## 切换步骤

1. 备份 `omnix.db`，用副本做验证。
2. Go 版先与 Python 版并存，用同一份 DB 副本跑全部测试。
3. 用现有账号登录、搜索、导入、走完申请与回收流程。
4. 停 Python 进程，Go 二进制接管同一端口。
5. 确认无差异后删除 Python 代码与依赖，更新 README 与 `.gitignore`。

## 风险与取舍

- 模板从 Jinja2 迁移到 `html/template`，条件语法与 `get` 调用需要改造，容易漏掉转义或字段。
- `html/template` 默认转义更严格；日志里的 `changes` 结构需要在 Go 中显式建模。
- CSV 导出的 UTF-8 BOM 必须保留，否则 Excel 中文乱码。
- 会话不兼容导致一次性全员重新登录，可接受。
- 若验证失败，保留 Python 版本作为回滚，直到数据与流程确认无误。
