# Proposal

## Why

资源台账目前只能手工/CSV 录入，云上实例变更后容易漂移。项目目标是云无感的统一运维入口，第一步需要把阿里云 ECS 资产只读同步进台账，作为后续操作与对账的数据地基。

## What Changes

- 新增阿里云 ECS 只读同步：拉取实例并按 `provider + external_id` upsert 到资源台账。
- 支持页面手动触发同步（管理员/运维）与进程内定时同步（可配置间隔，默认 30 分钟，0 关闭）。
- 凭证通过环境变量提供（AccessKey/Secret/Region）；不在页面保存密钥。
- 同步仅覆盖 ECS 云主机字段（名称/规格/IP/地域/实例ID/状态等）；不覆盖 owner/部门/业务/成本/标签/备注等人工字段。
- 不做多云、不做 RDS/OSS/DNS 等其他产品、不做写回云端、不做多地域/多账号。

## Capabilities

### New Capabilities

- `aliyun-ecs-sync`: 阿里云 ECS 实例只读同步到资源台账，支持手动触发与定时执行。

### Modified Capabilities

（无）

## Impact

- 代码：新增同步配置/阿里云 ECS 拉取/资源 upsert 逻辑、手动触发路由与页面入口、定时调度启动；可能为 `resource` 增加 `provider+external_id` 查找索引。
- 数据：复用现有 `resource` 表；不新增业务主表（同步结果可通过日志/页面反馈呈现）。
- 依赖：需引入阿里云 ECS Go SDK（仅读取 DescribeInstances）。
- 安全/运维：AK/SK 通过环境变量注入；同步为只读但会写本地台账；需处理缺失凭证、API 失败、部分字段缺失。

## Assumptions

- v1 仅同步 ECS（`type=云主机`，`provider=阿里云`），单地域（`ALIBABA_CLOUD_REGION_ID`）。
- 定时默认 30 分钟，`OMNIX_ALIYUN_SYNC_INTERVAL_MINUTES=0` 关闭；页面按钮立即触发一次。
- 身份键为 `provider + external_id`；已存在则更新云侧字段，不覆盖人工维护字段；不存在则创建（owner/department 默认“待分配/未分配”）。
