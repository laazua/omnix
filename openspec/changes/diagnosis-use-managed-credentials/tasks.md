# Tasks

## 1. 后端存储与接口

- [x] 1.1 `internal/store/diagnosis.go` 增加 `credential_id`（nullable）及读写兼容：旧连接无 credential_id 时仍可读旧 secret；新绑定不写 secret 副本。验证：store 测试覆盖新建绑定、旧连接兼容、凭证缺失/类型不匹配错误。
- [x] 1.2 `internal/httpapi` 增加诊断凭证选项接口（`assistant.connection` 权限，仅元数据不含 secret，按类型过滤）；诊断连接创建/更新/执行按 A1/B1/C1 校验并取凭证。验证：API 测试覆盖权限、过滤（含全部 SSH 认证方式）、不泄露 secret、凭证类型不匹配拒绝、旧连接执行兼容。

## 2. 前端

- [x] 2.1 `web/src/views/Assistant.vue` 连接表单改为必选认证管理凭证（按连接类型展示全部可用凭证，移除“不绑定/手工密钥”），兼容展示旧连接。验证：`make web` 通过。

## 4. 主机资源引用

- [x] 4.1 `internal/store/diagnosis.go` 资源校验与目标解析：创建/更新去重并校验 `resource_ids` 存在；发起诊断时确定目标资源（空集合走旧逻辑；唯一资源自动选中；多资源未选/不属于连接报错；资源不存在/已回收/缺 IP 报错），SSH 主机取 `ip`→`private_ip`，端口/用户名取凭证。验证：store 测试覆盖自动选中、多资源未选、不属于连接、已回收、缺 IP、旧连接兼容、字段校验错误。
- [x] 4.2 `internal/httpapi/diagnosis.go` 与 `internal/diagnosis/collector.go`：run 使用目标资源推导的 host，落库 `run.resource_id`；`BuildPrompt` 增加可选资源上下文（资源名/IP，不含密钥）；校验失败不创建 run。验证：API 测试覆盖目标解析场景、prompt 含资源上下文且不含密钥、K8s 资源仅上下文。
- [x] 4.3 `web/src/views/Assistant.vue`：连接表单复用发版任务选主机交互（搜索/标签分组/多选，`GET /api/resources`），SSH 选资源后隐藏手填 host/port/username；发起诊断增加目标主机下拉（单资源自动选中、多资源未选禁用提交）；列表显示资源目标与凭证名；无 `resource.list` 或拉取失败退回手填。验证：`make web` 通过。

## 5. 验证

- [x] 5.1 运行 `make fmt vet test`，相关包补 `go test -race`；涉及模糊/基准的包按现状跑通。验证：全部通过。
- [x] 5.2 重建 `./omnix` 并重启本地实例，确认 `GET /api/diagnosis/credential-options` 不再 404、页面上可选择凭证与主机资源并成功发起一次诊断（或至少到达模型调用前校验通过）。

## 6. 支持认证管理全部 SSH 凭证

- [x] 6.1 抽取共享 `internal/sshauth`（私钥/证书拆分、证书签名器、临时 ed25519 密钥、CA 元数据解析与签发请求等待），`internal/releaseexec` 复用，保持发布签发行为不变。验证：单测覆盖拆分、证书签名器、临时密钥，发布侧签发成功/拒绝/无效/超时回归通过。
- [x] 6.2 诊断凭证选项与连接解析支持全部 SSH 认证方式（`password`/`private_key`/`ssh_cert`/`ssh_ca_agent`）与 `kubernetes`，凭证类型不匹配拒绝；诊断执行支持 `ssh_cert` 证书认证与 `ssh_ca_agent` 签发（拒绝/超时/无效明确报错、不降级、不创建 run）；旧连接兼容。验证：store/httpapi/diagnosis 测试覆盖选项、解析、证书认证与 CA 签发成功/失败。
- [x] 6.3 `web/src/views/Assistant.vue` 移除“不绑定/手工密钥”，凭证必选并列出认证管理中对应类型全部可用凭证；无可用凭证时提示先到认证管理创建。验证：`make web` 通过并浏览器验证 `ssh_cert`/`ssh_ca_agent` 可选。
- [x] 6.4 运行 `make fmt vet test`、相关包 `go test -race`、`make web`，重建 `./omnix` 并重启本地实例确认页面凭证下拉展示认证管理中的 SSH/K8s 凭证。

## Workflow follow-up

- 实现完成后归档本 change，并同步主 spec（`release-management`、`ai-ops-diagnosis`、`web-frontend`）。
