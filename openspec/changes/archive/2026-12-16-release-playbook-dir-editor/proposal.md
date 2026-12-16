# Proposal

## Why

当前 Ansible Playbook 在线编辑内容存储在任务 config 中且执行时固定写入临时 `playbook.yml`，无法复用/命名；同时“服务器路径”为自由输入，不利于从已有 playbook 中选择。需要改为以受限目录中的命名 playbook 文件为中心，支持下拉选择与弹窗编辑，减少误填并提升复用性。

## What Changes

- 新增 `OMNIX_PLAYBOOK_DIR`（默认 `./playbooks`）作为 Ansible playbook 唯一目录；仅允许列出/读写目录内 `.yml`/`.yaml` 基名文件，拒绝路径穿越。
- 后端新增受限 playbook 文件接口（列表/读取/保存），供前端选择与编辑；保存使用自定义文件名，权限沿用 `release.tasks`。
- 发布任务表单去掉“服务器路径”自由输入：Playbook 改为下拉选择目录内已有文件；“在线编辑 YAML”改为弹窗（文件名 + YAML 高亮/格式化/校验，保存到目录）。
- 任务配置保存所选 `playbook` 文件名（目录内）；执行时按受限目录解析并传给 ansible-playbook。
- 兼容旧任务：已有 `playbook` 路径任务与已有 `playbook_content` inline 任务继续可查看/执行（inline 不再作为新建主路径）。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `release-management`: Ansible Playbook 改为受限目录文件选择与弹窗编辑保存（自定义文件名），任务引用目录内 playbook；保留旧 path/inline 配置兼容执行。

## Impact

- 后端：新增 playbook 目录配置与文件读写/列表服务（受限路径校验），`internal/httpapi` 新增接口，`internal/releaseexec/exec.go` 按目录解析 playbook，`internal/store/release.go` 校验规则调整。
- 前端：`web/src/views/ReleaseTasks.vue` 表单改为下拉+弹窗编辑；复用/调整 `YamlEditor`。
- 测试：store/httpapi/releaseexec 增补目录约束、文件名校验、兼容旧 inline/path 的测试；`make fmt vet test`、`make web`。
- 安全：限制为单目录+基名+yaml 后缀，防路径穿越；不提供任意服务器路径输入。
