# Design

## Context

见 `proposal.md`。现有 `release-management` 规范已要求只有 `release.logs` 可查看发布日志；`ssh-ca-node-trust` 规范已要求 `sshd -t` 失败时不重载并返回失败。当前实现与这两点存在偏差。

## Goals / Non-Goals

**Goals:**
- 让发布任务读取接口的日志可见性与既有权限模型一致。
- 让 SSH CA 信任安装在校验失败时不残留会误导后续执行的半写入状态。
- 用最小改动覆盖后端、前端入口与回归测试。

**Non-Goals:**
- 不调整权限模型名称、不新增 API、不改变发布任务执行链路。
- 不改变 SSH CA 信任安装的正常成功/幂等语义。
- 不扩展发布任务创建/更新时的凭据或资源存在性校验（另行评估）。

## Decisions

- **任务详情日志按权限裁剪，而非拆新接口**
  - 选择：`GET /api/release/tasks`、`GET /api/release/tasks/{id}` 继续服务任务页与日志页，允许 `release.tasks|release.logs` 读取；仅 `release.logs` 时填充 `log_text`/`runs`。
  - 原因：兼容现有前端调用与路由；最小改动满足“无 release.logs 不得查看日志”。
  - 备选：新增独立日志接口或强制详情只允许 `release.logs`。前者增加表面积；后者会破坏发布任务页现有详情读取。

- **前端隐藏无权限日志动作**
  - 选择：`ReleaseTasks.vue` 仅在 `release.logs` 时显示日志按钮并拉取详情。
  - 原因：避免无意义 200 空日志/额外请求；与日志页权限一致。

- **远端脚本先验候选配置，失败后回滚**
  - 选择：先 `sshd -t -f` 校验候选配置，再写入；写入后 `sshd -t` 失败则回滚本次 `sshd_config` 与公钥。
  - 原因：消除“写入后失败 -> 下次内容匹配被误判 already_configured”路径；保持失败可见。
  - 备选：只记录失败不回滚。会留下不可信残留状态。

## Risks / Trade-offs

- [仅有 `release.tasks` 的用户看不到任务日志] → 符合现有规范；需要日志时授予 `release.logs`。
- [回滚逻辑基于 shell 脚本] → 通过单测断言关键顺序/回滚片段，并用本地模拟脚本验证失败回滚与幂等。

## Migration Plan

- 无数据迁移。部署后按正常发布流程升级；已存在的错误权限读取行为立即收敛为规范行为。

## Open Questions

- 无。
