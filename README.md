# Omnix 运维平台

运维组自用的资源台账：统一录入服务器 / 云主机 / 数据库等资源，支持搜索、筛选、CSV 导入导出、操作日志，以及资源申请与回收工单。

技术栈：Go + 标准库 `net/http` + SQLite（`modernc.org/sqlite`，纯 Go，无 cgo）；前端 Vue 3 + TypeScript（Vite）。

## 构建

```bash
make build
```

一次产出前端 `web/dist` 与后端二进制 `./omnix`（服务从 `web/dist` 提供页面，必须配套构建）。可用 `make backend BIN=path` 只构建后端、`make help` 查看全部目标。

## 本地开发

```bash
make dev
```

一条命令同时启动后端（`:8000`）与前端 Vite 开发服务器（`:5173`），前端改动即时生效，页面统一访问 <http://localhost:5173>；其 `/api` 请求由开发服务器代理到后端，开发模式无需构建 `web/dist`。首次运行会自动安装前端依赖，按 `Ctrl-C` 一并停止两个进程。

开发服务器监听所有网卡，同一网络内的其他设备可用 `http://<开发机 IP>:5173` 访问；它没有访问控制，**仅在可信的内网环境使用**。

若默认端口被占用，Vite 会自动改用其他端口，以终端输出的地址为准。

## 初始化管理员

```bash
./omnix init-admin admin '换一个强密码'
```

重复执行会更新该管理员的密码并确保其为 admin 角色。

## 启动

```bash
./omnix
```

默认监听 `:8000`，打开 <http://localhost:8000> 登录。可用 `OMNIX_ADDR` 修改监听地址。

首次启动会自动建表；从旧版本升级时会自动迁移 `user` 表的角色约束，以支持 `requester` 角色，已有账号不受影响。

## 配置

| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `OMNIX_DB` | `omnix.db` | SQLite 数据库文件路径 |
| `OMNIX_ADDR` | `:8000` | HTTP 监听地址 |
| `OMNIX_SECRET` | `dev-only-secret` | 会话签名密钥，**生产环境务必修改** |
| `OMNIX_ACTIONS` | `config/actions.json` | 资源操作（深链）配置文件路径；不存在则不显示操作 |

示例：

```bash
OMNIX_DB=/data/omnix.db OMNIX_ADDR=0.0.0.0:8000 OMNIX_SECRET='随机长字符串' ./omnix
```

## 资源操作（控制台深链 / Webhook）

资源详情页可展示“操作”按钮，按资源 `type/provider` 匹配配置，点击后记录审计。

- `deeplink`：302 跳转到目标控制台。
- `webhook`：服务端异步调用配置的 HTTP 接口（10s 超时），先记录“执行中”，完成后更新审计为成功/失败；外部系统可通过回调接口回写最终结果。

回调回写（可选）：`POST /action-callbacks/{id}`，表单字段 `token`、`status`（`success`/`failed`）、`reason`（该接口仅凭 token 鉴权，无需登录/CSRF）。回调地址与 token 在资源详情操作审计中展示（管理员/运维）。

`config/actions.json` 示例：

```json
{
  "actions": [
    {
      "id": "aliyun-ecs-console",
      "name": "打开 ECS 控制台",
      "resource_type": "云主机",
      "provider": "阿里云",
      "connector": "deeplink",
      "url_template": "https://ecs.console.aliyun.com/server/{external_id}/detail?regionId={region}"
    },
    {
      "id": "deploy-hook",
      "name": "触发部署",
      "resource_type": "云主机",
      "provider": "",
      "connector": "webhook",
      "method": "POST",
      "url_template": "https://ci.example.com/hooks/deploy",
      "headers": {"X-Token": "替换为受信 token"},
      "body_template": "{\"resource\":\"{name}\",\"id\":\"{external_id}\"}"
    }
  ]
}
```

说明：`provider` 为空表示匹配该类型所有厂商；`url_template`/`headers`/`body_template` 仅允许 `{id,name,type,provider,external_id,region,ip,private_ip}` 占位符，目标必须是 `http/https`。webhook 目标应为受信内部系统，配置文件需妥善保护（可能含 token）。

## 阿里云 ECS 同步

支持将阿里云 ECS（云主机）只读同步到资源台账（按 `provider+external_id` upsert）。手动触发：资源列表页“同步阿里云ECS”按钮（管理员/运维）。定时触发：进程内周期执行。

环境变量：

- `ALIBABA_CLOUD_ACCESS_KEY_ID`
- `ALIBABA_CLOUD_ACCESS_KEY_SECRET`
- `ALIBABA_CLOUD_REGION_ID`
- `OMNIX_ALIYUN_SYNC_INTERVAL_MINUTES`：同步间隔分钟数，默认 `30`，设为 `0` 关闭定时（手动仍可用）

说明：仅同步 ECS 云侧字段（名称/规格/IP/地域/实例ID/状态），不覆盖 owner/部门/业务/成本/标签/备注等人工字段；凭证仅通过环境变量注入，建议使用只读权限。

## 角色与权限

| 角色 | 权限 |
|---|---|
| `admin`（管理员） | 审批工单、管理用户、管理资源 |
| `ops`（运维） | 处理工单、管理资源 |
| `requester`（申请人） | 提交/查看/取消自己的工单，只读资源 |

管理员登录后在「用户」页创建研发账号并选择「申请人」角色。

## 安全

- 所有写操作（登录、资源增删改、CSV 导入、建用户、工单操作）都校验 CSRF 令牌，跨站伪造的 POST 会被 403 拒绝。令牌绑定访客 cookie 与服务端密钥，因此 `OMNIX_SECRET` 必须设为随机长字符串；更换密钥会使现有会话与令牌全部失效。
- 会话 Cookie 为 HMAC 签名，`HttpOnly` + `SameSite=Lax`。
- 部署到 HTTPS 后建议在 `session.go` 中为两个 Cookie 加上 `Secure` 标记。

## 工单流程

```
申请人提交资源申请（待审批）
  -> 管理员通过（待处理） / 驳回（已驳回）
  -> 运维开始处理（处理中）
  -> 运维选择空闲资源完成分配（已完成），资源变为「在用」
  -> 在资源详情页「申请回收」创建回收工单（待处理）
  -> 运维完成回收（已完成），资源变为「空闲」
```

工单的每次审批、处理、取消都会写入只追加的操作日志。

## CSV 导入导出

- 列表页「下载导入模板」获得列定义与示例行。
- 导入按名称**仅新增**，文件内或库内重名会报错；任一行有错则整体不导入，并提示行号与原因。
- 导出按当前搜索/筛选条件生成 CSV（UTF-8 带 BOM，可直接用 Excel 打开）。
- `tags` 列用分号分隔，例如 `web;prod`。

## 测试

后端集成测试：

```bash
make test
```

浏览器功能测试（隔离沙盒，使用独立数据库与端口）：

```bash
# 首次运行需要安装 Chromium
cd e2e && npx playwright install --with-deps chromium && cd ../..
make e2e
```

`make e2e` 会先重建 `web/dist`，再跑 Playwright。详见 `e2e/README.md`。

## 持续集成

`.github/workflows/ci.yml` 在每次推送和合并请求时自动执行（命令与本地 `make` 目标一致）：

- `make fmt` 格式检查
- `make vet`
- `make test`
- `make web` 前端构建
- Playwright 浏览器功能测试（隔离沙盒）

失败时会保留 Playwright 报告、截图与 trace，可在 Actions 运行页下载。

## 备份

直接复制数据库文件即可：

```bash
cp omnix.db omnix-$(date +%F).db
```

## 从 Python 版本升级

Go 版与 Python 版使用完全相同的 SQLite 表结构、时间格式和 `pbkdf2_sha256` 密码哈希，可以直接接管现有 `omnix.db`，账号与数据无需迁移。唯一的区别是会话签名方式变化，升级后所有人需要重新登录一次。

## 许可证

[MIT](LICENSE) © 2026 laazua
