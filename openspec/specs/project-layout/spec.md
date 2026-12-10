# project-layout Specification

## Purpose

约束 Omnix 仓库采用标准 Go 项目布局，保持根目录简洁并明确构建入口。

## Requirements

### Requirement: 标准 Go 项目目录结构

项目 SHALL 采用标准 Go 布局组织代码：入口位于 `cmd/omnix/`，业务代码位于 `internal/`；仓库根目录 MUST NOT 堆放业务 Go 源码文件。

#### Scenario: 构建与运行

- **WHEN** 开发者从仓库根目录构建或运行服务
- **THEN** 可通过 `go build ./cmd/omnix`（或等价的 `cmd/omnix` 入口）构建，运行行为与重构前一致

#### Scenario: 根目录保持简洁

- **WHEN** 查看仓库根目录
- **THEN** 根目录仅包含入口目录、internal 包、资源/配置/文档/CI/openspec 等必要目录与文件，不包含散落的业务 `.go` 源码
