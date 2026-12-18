# Design

## Context

见 `proposal.md`。现有资源通过表单/CSV 写入 `resource` 表（`db.go` 的 `createResource/updateResource`），无云同步。路由在 `handlers.go:newApp`；页面模板用 `base.html` + 页面模板。需要新增阿里云 ECS 只读同步（手动按钮 + 定时），凭证来自环境变量。

## Goals / Non-Goals

**Goals:**
- 从阿里云 ECS DescribeInstances 拉取实例并 upsert 到本地 `resource`。
- 页面手动触发（admin/ops）+ 进程内定时触发。
- 同步只读云侧字段，保留人工字段。

**Non-Goals:**
- 不支持多云/多产品/多地域/多账号。
- 不写回云端，不删除本地资源（云上消失不删，避免误删人工数据）。
- 不做独立同步记录表（v1 用日志 + 页面反馈）。

## Decisions

### 1) 阿里云调用与依赖

- 决定：使用 `github.com/aliyun/alibaba-cloud-sdk-go`（ECS DescribeInstances）。封装 `ECSClient` 接口（`DescribeInstances(region string) ([]ECSInstance, error)`），真实实现调 SDK；测试用 fake。
- 原因：官方 SDK；接口隔离让单测不依赖云。
- 备选：手写签名 HTTP。否决：易错、没必要。

### 2) 字段映射（ECS -> Resource）

- 决定：映射固定值/字段：
  - `type="云主机"`, `provider="阿里云"`, `external_id=InstanceId`
  - `name=InstanceName` 非空否则 `InstanceId`
  - `spec=InstanceType`, `region=RegionId`
  - `ip=首个公网IP`，`private_ip=首个私网IP`
  - `status`: `Running` -> `在用`，`Stopped` -> `空闲`，其他 -> `维护中`
- 原因：贴合现有台账字段与状态枚举。
- 备选：保留原始状态字符串。否决：与现有筛选/工单逻辑不一致。

### 3) Upsert 规则

- 决定：以 `provider='阿里云' AND external_id=?` 查找（`external_id` 为空则跳过该条并计入失败）。存在则 UPDATE 仅云侧字段：`name,type,provider,external_id,spec,ip,private_ip,region,status,updated_at`；不存在则 INSERT，人工字段默认 `owner=待分配, department=未分配, business_system/cost_center/notes='' , tags='[]'`。名称冲突时给该条记录失败（不影响其他条）。
- 原因：保护人工字段；避免云侧消失导致误删。
- 备选：全量覆盖。否决：破坏人工维护数据。

### 4) 触发入口

- 决定：新增 `POST /sync/aliyun-ecs`（admin/ops，受 CSRF 保护）；资源列表页显示“同步阿里云 ECS”按钮与结果 flash。同步函数返回摘要（total/created/updated/failed/errors）。
- 原因：复用现有页面与权限模型，最小 UI。
- 备选：独立同步页。否决：v1 不需要。

### 5) 定时调度

- 决定：`main` 启动时若 `OMNIX_ALIYUN_SYNC_INTERVAL_MINUTES`（默认 30）>0，则启动 goroutine ticker 周期执行；0 关闭。使用 `sync.Mutex` 避免手动/定时重叠执行（重叠时跳过并记录日志）。
- 原因：进程内简单可靠；互斥防止重复写。
- 备选：cron/外部任务。否决：增加部署复杂度。

### 6) 配置与错误

- 决定：凭证读取 `ALIBABA_CLOUD_ACCESS_KEY_ID` / `ALIBABA_CLOUD_ACCESS_KEY_SECRET` / `ALIBABA_CLOUD_REGION_ID`；缺失时同步返回明确错误。API/网络错误结束本次同步并返回错误摘要；单条 upsert 失败计数不中断整批。
- 原因：可见、可诊断；不破坏已有数据。

## Risks / Trade-offs

- [AK/SK 泄露风险] → 仅环境变量注入，不入库/不回显；文档提示最小权限（只读 ECS）。
- [名称冲突导致单条失败] → 记录失败计数与错误，不阻断批次。
- [云上实例消失不删除本地] → 保守策略避免误删；后续可加“标记缺失”。
- [SDK 依赖体积] → 仅引入 ECS 相关包；可接受。
- [定时与手动并发] → mutex 跳过重叠。

## Migration Plan

- 部署时配置 AK/SK/Region 与 interval；无 DB 迁移（必要时仅加索引）。
- 回滚：停止配置/关闭 interval 或回退版本；已同步数据保留。

## Open Questions

- 多地域/多账号与其他产品（RDS/OSS）后续按同模式扩展（不影响 v1）。
