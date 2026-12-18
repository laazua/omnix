# Design

## Context

Ansible 任务当前仅保存 `config.playbook` 路径，执行时 `runAnsible` 校验路径并直接传给 ansible-playbook（见 `internal/releaseexec/exec.go`）。前端为单行路径输入（`web/src/views/ReleaseTasks.vue`）。见 proposal.md - Why。约束：不改变 Kubernetes 任务；兼容旧 path 任务；不引入服务端任意命令执行面扩张。

## Goals / Non-Goals

**Goals:**
- 支持 Ansible Playbook `path` / `inline` 双模式，兼容旧任务。
- inline 内容在保存前校验（非空、YAML 语法合法、大小上限），执行时写入临时文件运行。
- 前端提供 YAML 编辑、语法高亮、格式化/校验反馈。

**Non-Goals:**
- 不支持多文件 playbook/roles/galaxy 包上传。
- 不支持在线执行任意 shell 编辑器或服务端文件浏览器。
- 不对 inline 内容做凭据级加密（按现有 config 明文存储模型）；密钥仍应放凭据/extra_vars 管理流程。

## Decisions

### 1) 配置形状（兼容优先）
- **选择**：config 新增 `playbook_mode`（`path|inline`，缺省按旧数据推断为 `path`）、`playbook_content`（inline YAML）。`playbook` 保留。
- **规则**：`mode=inline` 时使用 `playbook_content`，忽略/不要求 `playbook` 路径；`mode=path` 时要求合法 `playbook` 路径。
- **理由**：不破坏现有任务与 API；前后端都可按字段明确分支。
- **备选**：只存一个字段自动猜测（歧义大）。

### 2) 后端校验与执行
- **选择**：保存/更新时校验 Ansible config；inline 时检查非空、字节长度 <= 256KB、YAML 可解析。执行时若 inline，则在现有临时目录写 `playbook.yml`（0600）并把路径传给 ansible-playbook；执行结束由现有 `defer os.RemoveAll(dir)` 清理。
- **理由**：复用现有临时目录生命周期；不新增持久文件；YAML 解析可阻止明显坏内容。
- **备选**：保存到固定目录（有残留/覆盖风险）；不做 YAML 解析（错误延后到执行）。

### 3) 前端编辑器
- **选择**：使用 CodeMirror 6（YAML 语言 + 基础主题）作为 inline 编辑区；使用 `yaml` 包做格式化（parse + stringify）与本地校验提示。
- **理由**：比 Monaco 轻，满足高亮/编辑体验；`yaml` 可同时支持格式化与错误定位。
- **备选**：Monaco（过重）；纯 textarea（无高亮，体验差）。

### 4) 安全边界
- **选择**：沿用现有 `release.tasks` / `release.auth` 权限模型；不新增执行权限。inline 内容大小限制；不把 playbook 内容写入错误提示细节之外的系统日志。
- **理由**：与现有发布能力一致，控制资源与误用风险。

## Risks / Trade-offs

- [inline 内容含敏感信息] → 明确提示“密钥请放凭据/变量”；按现有 config 明文存储模型记录（后续可单独做加密）。
- [YAML 合法但 ansible 语义错误] → 保存时仅做语法校验，语义错误由执行日志反馈。
- [新增前端依赖] → 仅引入 CodeMirror YAML 最小集与 `yaml`，避免 Monaco 大体积。
- [大文本配置] → 256KB 上限 + 后端校验拒绝超限。

## Migration Plan

- 无 DB 迁移（config_json 已承载配置）。旧任务缺省 path 模式。
- 回滚：旧版本会忽略未知字段但仍读取 `playbook` 路径；inline-only 任务在旧版本不可执行（需回滚前评估/提示）。
