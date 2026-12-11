# Tasks

## 1. 修订主 spec Purpose

- [x] 1.1 将 `openspec/specs/web-frontend/spec.md` 的 `## Purpose` 占位文本替换为真实说明并删除 `shortcut:` 注释；验证：文件中不再出现 `TBD`/`shortcut:`
- [x] 1.2 运行 `openspec validate --specs`；验证：`web-frontend` 条目不再出现 Purpose 相关 warning，且 7 个 spec 全部 pass
- [x] 1.3 扩写 `openspec/specs/project-layout/spec.md` 的 `## Purpose`（含 Makefile 统一构建入口定位，不少于 50 字符）；验证：`openspec validate --specs` 不再对 `project-layout` 报 “Purpose section is too brief”

## Workflow follow-up

- 按项目流程人工审核后 apply。
- 合并后归档本 change。
