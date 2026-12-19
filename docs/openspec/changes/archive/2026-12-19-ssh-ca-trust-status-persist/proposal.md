# Proposal

## Why

“配置节点信任 CA 公钥”弹窗中的主机配置标记仅保存在前端内存中，后端不持久化也不提供查询接口，导致刷新/重启后标记丢失，且无法回显历史已配置主机。

## What Changes

- 持久化节点信任 CA 公钥的配置结果（按资源记录上次状态/时间/消息等）。
- 提供查询接口供前端加载历史信任配置状态；执行配置接口在每个目标主机完成后写入结果。
- 前端弹窗打开时加载并回显已配置/失败标记；执行后刷新本地与持久化状态一致。
- 标记语义为“Omnix 记录的上次配置结果”，不做实时 SSH 探测。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `ssh-ca-node-trust`: 增加节点信任配置结果的持久化记录与查询回显要求。

## Impact

- 后端：`internal/store`（新增状态表/读写）、`internal/httpapi/release_ssh_ca.go`（写入结果、查询接口）、路由/测试。
- 前端：`web/src/views/ReleaseAuth.vue`、`web/src/api/client.ts`（如需）。
- 规范：`docs/openspec/specs/ssh-ca-node-trust/spec.md` delta。
