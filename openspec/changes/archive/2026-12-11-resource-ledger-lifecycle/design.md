# Design

## Context

见 proposal.md。现状（`internal/app/db.go`）：

- `resource` 表 `name TEXT NOT NULL UNIQUE`，无生命周期/成本字段；`external_id` 已存在但无唯一约束。
- `clean()` 裁剪字段并规范化 `tags`；`validate()` 只校验必填（name/type/status/owner/department）+ 枚举。
- `createResource` / `updateResource` / `insertResource` 按 name UNIQUE 报“名称已存在”；`importCSV` 预检文件内重复与库内 name 重复，任一错误整批拒绝。
- `listResources` 支持 q/type/status/department；无持有状态、无到期筛选。
- API 为 `/api/resources*` JSON；前端 `web/src/views/Resources.vue`、`ResourceDetail.vue`、`ResourceForm.vue`。

## Goals / Non-Goals

**Goals:**

- 资源可记录购买/到期/成本/退出持有时间，列表默认只看当前持有
- 云资源身份按 `(cloud_account_id, external_id)` 去重，名称不再阻断
- 30 天内到期可筛选、可高亮；CSV 往返包含新字段

**Non-Goals:**

- 不做云账号 CRUD、不做同步收敛、不发通知（后续变更）
- 不引入新的计费计算/汇率换算；`cost_amount` 为用户录入的原值
- 不改工单流程语义（回收完成是否自动写 `released_at` 留给后续变更处理）

## Decisions

1. **字段与类型**
   - `cloud_account_id INTEGER` 可空（无 FK，cloud_account 表在变更 2 落地；后续再补约束）
   - `purchased_on TEXT`（`YYYY-MM-DD`）默认空字符串
   - `expires_on TEXT`（`YYYY-MM-DD`）可空字符串
   - `billing_cycle TEXT` 默认空；取值限制为 `月付|年付|按量|一次性|`（空=未知）
   - `cost_amount TEXT` 默认空（存规范化后的十进制字符串，避免浮点展示误差）；空表示未记录
   - `currency TEXT` 默认 `CNY`
   - `released_at TEXT`（RFC3339）可空字符串
   日期/金额只做格式校验，不做业务推算。

2. **唯一键：表达式唯一索引，兼容 NULL account**
   - `CREATE UNIQUE INDEX ... ON resource(IFNULL(cloud_account_id, 0), external_id) WHERE external_id <> ''`
   - 手工记录（`cloud_account_id` 为空、`external_id` 为空）不受限；手工记录若填了 `external_id` 但无账号，视为同一“无账号”桶去重，避免 NULL 唯一性漏洞。
   - `name` 列去掉 UNIQUE。迁移时 SQLite 需按“建新表 → 拷数据 → 删旧表 → 改名”的方式重建（事务内），同时保留既有 id。

3. **名称重复改为软提示，不阻断**
   - `createResource`/`updateResource`：检测到同名其他记录时，在成功响应中附带 `warnings`（如 `["名称与已有资源重复: xxx"]`），HTTP 仍 200/201。
   - `importCSV`：名称重复不再作为行错误；仅 `external_id` 身份冲突/必填缺失/格式非法报错。导入返回 `warnings` 汇总。
   - 前端创建/编辑成功后若有 warnings 用 toast/提示展示，不打断保存。

4. **持有视图与筛选**
   - 列表查询新增 `holding` 参数：默认 `current`（`released_at = ''`）；`all` 不加限制；`released`（`released_at <> ''`）。
   - 新增 `expiring=30`（或 `expiring_days`）筛选：`released_at = '' AND expires_on <> '' AND expires_on <= date(today,+30d) AND expires_on >= date(today)`（“30 天内”含今天；已过期不算“即将到期”筛选，但列表高亮仍标记已过期）。
   - 列表 API 返回新增字段；前端高亮规则：`released_at` 空且 `expires_on < today` → 已过期（强警示）；`0 <= expires_on-today <= 30` → 即将到期（警示）。

5. **CSV**
   - `Columns` 扩展为包含新字段，模板示例行给出完整样例；导出与导入使用同一列集合。
   - 兼容旧 CSV：缺少新增列时按空值处理；多余未知列忽略（保持现有按表头取值的行为）。
   - `external_id` 冲突在导入预检阶段按新唯一键检查（含文件内重复）。

6. **回收与 released_at 的边界**
   - 本变更只提供字段与展示/筛选；不自动把“回收工单完成”写成 `released_at`（那是后续变更）。手工编辑可设置 `released_at`；资源状态仍按现有 4 值校验。

## Risks / Trade-offs

- [SQLite 重建表迁移有数据丢失风险] → 事务内执行，先校验行数一致再提交；迁移前自动备份不在代码里做，但 README/运维已有备份约定。
- [去掉 name UNIQUE 后可能产生重复命名] → 软提示 + 列表展示 provider/external_id 辅助辨识；这是为云同步让路的必要取舍。
- [`cost_amount` 用 TEXT 存储，无法做数值聚合] → 当前无汇总需求；后续若需要可加派生字段或迁移为 REAL/DECIMAL。
- [NULL account 的表达式唯一索引与未来 cloud_account_id 外键] → 变更 2 落地时补 FK/校验，不回改唯一键语义。

## Migration Plan

1. 启动时检测 `resource` 表缺少新列则执行迁移：创建新表（含新列、无 name UNIQUE、带表达式唯一索引）→ `INSERT ... SELECT` 拷贝旧数据（新列默认值）→ 替换表 → 重建 log/ticket 索引不受影响。
2. 迁移幂等；旧库升级后现有记录 `released_at` 为空（视为当前持有）。
3. 回滚：回滚代码前需用旧版本可读的备份恢复（列变更不可逆向自动降级）。

## Open Questions

- `billing_cycle` 枚举是否需要“按小时”（云按量常见）之外的值？当前定为 `月付/年付/按量/一次性`，可在实现时按实际补一个值但需同步 spec。
- “已过期”是否纳入“30 天内到期”筛选结果？当前设计为不纳入（筛选名是“即将到期”），但高亮会标记已过期；若产品要一起看，可把下界去掉。
