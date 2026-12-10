# Design

## Context

见 `proposal.md`。当前同步由 `Syncer.Sync()` 执行，手动入口在 handler 内直接返回 flash，定时入口在 goroutine 内只打日志；没有状态存储。资源列表页由 `resourceList` 渲染。

## Goals / Non-Goals

**Goals:**
- 记录最近一次同步结果（时间/成功/失败/摘要/错误/来源）。
- 资源列表页对 staff 展示该状态。

**Non-Goals:**
- 不持久化、不做历史列表。
- 不新增页面/接口。

## Decisions

### 1) 内存状态挂在 Syncer

- 决定：在 `Syncer` 中增加受 mutex 保护的 `last SyncStatus`（time, ok, message, source）。`Sync()` 包装执行并记录结果；手动/定时都走 `Sync()`，来源由调用方传入或通过 `SyncWithSource` 区分。
- 原因：单点记录，避免手动/定时漏记；与现有 mutex 一致。
- 备选：handler/scheduler 各自记录。否决：重复且易漏。

### 2) 展示位置

- 决定：资源列表页 actions 区附近显示一行状态（仅 staff）。无记录显示“暂无同步记录”。
- 原因：同步入口就在此页，成本最小。
- 备选：独立状态页。否决：v1 不需要。

## Risks / Trade-offs

- [进程重启丢失] → v1 可接受，文案为“最近一次（本次进程）”。 
- [并发读写] → mutex/RWMutex 保护。

## Migration Plan

- 无迁移，直接上线；回滚即移除展示。
