# Tasks

## 1. 凭证模型与存储

- [x] 1.1 扩展发布凭证领域/校验支持 `ssh_ca_agent`（meta: mode/principals/ttl 等），保持现有类型兼容；验证：store/domain 单测覆盖合法/非法 meta 与旧类型回归通过。
- [x] 1.2 新增 `release_sign_request` 表与 store 方法（创建、按 agent 拉取 pending、按 request_id 幂等写入 signed/denied/error/expired、查询等待结果）；验证：单测覆盖幂等与状态机约束（`go test ./internal/store -run SignRequest`）。

## 2. 内网 Agent 接口

- [x] 2.1 新增内部接口 `POST /api/internal/ca-sign/pull` 与 `POST /api/internal/ca-sign/result`（独立 agent token 鉴权、常量时间比较、最小权限）；验证：httpapi 测试覆盖鉴权成功/失败、空队列、结果回传与重复回传。
- [x] 2.2 为 agent 接口与 store 并发写入补充竞态检查；验证：`go test -race ./internal/store ./internal/httpapi -run Sign` 通过（或记录无竞态）。

## 3. 执行器签发集成

- [x] 3.1 在 `ansible_host` 执行路径接入 `ssh_ca_agent`：生成临时 ed25519 密钥对、创建签发请求、等待回传（可配置超时）、校验证书后复用临时 key+cert 执行；失败/超时不降级；验证：releaseexec 测试覆盖签发成功、超时、拒绝、无效证书分支。
- [x] 3.2 将认证材料准备按 auth_type 抽离为策略/工厂（保留现有行为），避免分支堆积；验证：现有 `password/private_key/ssh_cert` 回归测试通过。

## 4. 前端认证管理

- [x] 4.1 认证管理表单/列表支持 `ssh_ca_agent`（模式/主体/TTL 等元数据录入与展示，不要求 CA 私钥/证书）；验证：`make web` 通过，手动确认表单保存/编辑回显元数据且无敏感字段回显。

## 5. 集成验证与文档

- [x] 5.1 补充端到端/集成用例（创建 ssh_ca_agent 凭证 -> 触发任务 -> agent pull/result -> 任务成功/失败）并更新相关说明（如配置项）；验证：`make fmt vet test` 通过，涉及并发路径执行 race，必要时补基准/模糊测试并记录结果。

## Workflow follow-up

- 评审确认后按 OpenSpec 流程实施与归档；归档时同步主 spec delta。
