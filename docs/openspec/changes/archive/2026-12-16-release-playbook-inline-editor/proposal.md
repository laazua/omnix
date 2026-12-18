# Proposal

## Why

Ansible 发布任务目前只能填写 Omnix 运行主机上的 `playbook` 文件路径，用户必须先登录服务器放置/维护 playbook，流程割裂且易出错。需要支持在页面内直接配置 playbook 内容，并提供 YAML 高亮与格式化，降低使用成本。

## What Changes

- Ansible 发布任务支持 Playbook 配置双模式：`path`（现有路径）与 `inline`（页面内编辑 YAML 内容），默认兼容旧任务的 path 模式。
- inline 模式下，任务配置保存 `playbook_content`（单文件 YAML）；执行时由后端写入本次执行临时目录并传给 ansible-playbook，执行后随临时目录清理。
- 新增/更新/执行校验：inline 模式要求内容非空、YAML 语法合法、大小不超过上限（建议 256KB）；path 模式保持现有安全路径校验。
- 前端发布任务表单提供 Playbook 模式切换、YAML 编辑区（语法高亮）、格式化与语法校验反馈；不改变已有任务字段与 Kubernetes 表单行为。
- 旧任务（仅 `playbook` 路径，无 mode/content）继续可查看、编辑、执行。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `release-management`: Ansible 发布任务支持 path/inline 双模式 Playbook 配置与执行，inline 内容需校验并在执行时安全落盘为临时文件。

## Impact

- 后端：`internal/domain/release.go`（如需配置结构辅助）、`internal/store/release.go`（配置校验/兼容）、`internal/httpapi/release.go`（请求校验语义不变但覆盖新字段）、`internal/releaseexec/exec.go`（inline 写临时 playbook）。
- 前端：`web/src/views/ReleaseTasks.vue`（模式切换、YAML 编辑/高亮/格式化）；`web/package.json` 增加轻量 YAML 编辑/解析依赖（推荐 CodeMirror 6 YAML + `yaml`）。
- 测试：releaseexec（inline 临时文件执行参数/校验）、store/httpapi（配置兼容与校验）、前端构建；必要时补 e2e。
- 安全/边界：inline 内容与 path 同属发布执行输入，仅 `release.tasks`（及既有凭据授权规则）可操作；内容按普通任务配置明文存储（与现有 config 一致），不在日志中额外泄露密钥字段。
