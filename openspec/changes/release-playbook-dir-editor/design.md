# Design

## Context

见 proposal.md - Why。当前 Ansible 任务支持 `path`（自由输入）与 `inline`（内容存 config，执行时固定写临时 `playbook.yml`）。本次改为受限目录文件模型。约束：Go+Vue+SQLite；不新增权限；兼容旧 path/inline 任务。

## Goals / Non-Goals

**Goals:**
- Playbook 统一从 `OMNIX_PLAYBOOK_DIR`（默认 `./playbooks`）选择/保存，禁止路径穿越。
- 前端下拉选择已有文件；弹窗编辑（文件名+YAML 高亮/格式化/校验）并保存到目录。
- 旧 `playbook` 路径任务与旧 `playbook_content` inline 任务继续可执行/可查看。

**Non-Goals:**
- 不做 playbook 版本管理/审批流/多目录。
- 不新增独立权限（沿用 `release.tasks`）。
- 不支持 roles/多文件包上传。

## Decisions

### 1) 目录与文件名约束
- **选择**：`OMNIX_PLAYBOOK_DIR` 默认 `./playbooks`。仅接受基名（无 `/` `\`、无 `..`）、后缀 `.yml`/`.yaml`；实际读写前用 `filepath.Join(dir, name)` + `filepath.Clean` + 目录前缀校验确保落在目录内。
- **理由**：阻断路径穿越与任意文件读写。
- **备选**：允许子目录（增加复杂度/攻击面）；自由路径（现状，已否决）。

### 2) 后端接口
- **选择**：新增 playbook 文件 API（均需 `release.tasks`）：
  - `GET /api/release/playbooks` 列出目录内合法 yaml 文件（名称、mtime/size 可选）。
  - `GET /api/release/playbooks/{name}` 读取内容（用于弹窗编辑已选文件）。
  - `PUT /api/release/playbooks/{name}` 保存内容（新建/覆盖），校验文件名+YAML 语法+大小上限（256KB）。
- **理由**：最小 REST 面，前端下拉/弹窗直接复用。
- **备选**：一个通用文件管理接口（过宽）。

### 3) 任务配置与执行
- **选择**：新建/编辑任务保存 `config.playbook` 为目录内文件名（不再存 `playbook_content`）。执行时：若存在旧 `playbook_content`（inline 旧任务）按现有 inline 临时文件逻辑执行；否则将 `playbook` 解析为目录内文件路径并校验存在后执行。
- **理由**：兼容旧数据；新模型简单。
- **备选**：迁移旧 inline 到文件（需要落盘策略与命名冲突处理，暂不做）。

### 4) 前端交互
- **选择**：Playbook 区改为下拉选择 + “新建/编辑”按钮；弹窗内输入文件名、CodeMirror YAML 编辑、格式化/校验、保存。保存成功后刷新下拉并选中该文件。
- **理由**：满足“去掉服务器路径/弹窗配置/自定义文件名”。
- **备选**：表单内编辑（占空间，已否决）。

## Risks / Trade-offs

- [页面可写服务器文件] → 仅限受限目录+yaml 后缀+`release.tasks` 权限+大小限制；不暴露任意路径。
- [旧 inline 任务与新模型并存] → 执行/展示保留兼容分支；新建不再产生 inline config。
- [目录不存在] → 读取列表为空；保存时按需创建目录（0755）。
- [同名覆盖] → 保存即覆盖（明确提示）；后续如需保护可加“是否覆盖”。

## Migration Plan

- 无 DB 迁移。部署时可设置 `OMNIX_PLAYBOOK_DIR`；默认 `./playbooks`。
- 回滚：旧版本可继续执行旧 path/inline 任务；新版本创建的“目录文件名”任务回滚后若路径解析逻辑不兼容需确认（实现时保持 `playbook` 字段语义可被旧逻辑安全拒绝/或兼容）。
