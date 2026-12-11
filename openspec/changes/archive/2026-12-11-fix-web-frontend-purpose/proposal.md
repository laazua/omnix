# Proposal

## Why

归档 `vue-frontend-rewrite` 时，主 spec `openspec/specs/web-frontend/spec.md` 留下了 `TBD - Update purpose after archive` 占位 Purpose；`project-layout` 的 Purpose 又过短（不足 50 字符）。两者都让 `openspec validate --specs` 报 warning。Purpose 只能直接改主 spec，delta 里的 Purpose 对已存在能力不生效，因此用一次独立变更统一收掉这两条 warning。

## What Changes

- 把 `openspec/specs/web-frontend/spec.md` 的 `## Purpose` 占位文本替换为真正的说明：这个前端能力负责什么、边界在哪
- 删除该 Purpose 下方的 `shortcut:` 注释（占位原因已不再需要）
- 把 `openspec/specs/project-layout/spec.md` 的 `## Purpose` 扩写为完整说明（含 Makefile 作为统一构建入口这一定位），消除“过短”warning
- 不改任何 requirement、场景或代码；两个能力的既有约束保持不变

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无——只改主 spec 的 Purpose 元信息，不改 spec 级行为。本变更在 `.openspec.yaml` 中声明 `skip_specs: true`）

## Impact

- 修改：`openspec/specs/web-frontend/spec.md`、`openspec/specs/project-layout/spec.md`（仅 Purpose 段落）
- 不涉及代码、API、依赖与运行时行为
