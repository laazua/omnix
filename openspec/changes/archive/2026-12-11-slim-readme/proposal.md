# Proposal

## Why

`README.md` 已膨胀到 192 行，混着构建、本地开发、配置表、资源操作深链、阿里云同步、角色权限、安全、工单、CSV、测试、CI、备份、升级等十余个章节。首次打开仓库的人要翻很久才能找到「这是什么、怎么打包」。README 应当只承担这两件事。

## What Changes

- 重写 `README.md`，只保留：
  - 项目简介（是什么、解决什么问题、技术栈一句话）
  - 打包指令（`make build`，产出 `web/dist` 与 `./omnix`）
- 删除其余章节：本地开发、初始化管理员、启动、配置、资源操作深链/Webhook、阿里云 ECS 同步、角色与权限、安全、工单流程、CSV 导入导出、测试、持续集成、备份、从 Python 版本升级
- 不改任何代码、Makefile 目标、CI 与运行时行为；删除的文档内容仍在 git 历史中

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无——仅文档内容调整，不涉及 spec 级行为。本变更在 `.openspec.yaml` 中声明 `skip_specs: true`）

## Impact

- 修改：`README.md`（约 192 行 → 20 行以内）
- 风险：配置项、初始化管理员、备份等信息不再出现在仓库首页，只能查 git 历史
