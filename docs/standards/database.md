# 数据库设计规范

## 1. 基本原则

- 支持 SQLite（`modernc.org/sqlite`，纯 Go、无 cgo）与 PostgreSQL（`pgx/v5/stdlib`）双数据库；
- 默认使用 SQLite，通过 `OMNIX_DB` 指定路径；切换 PostgreSQL 通过 `OMNIX_DB_DRIVER=postgres` 与 `OMNIX_DB_DSN`；
- 数据访问层使用标准库 `database/sql`，不使用 ORM；SQL 统一位于 `internal/store`；
- 业务概念以稳定领域模型表达，领域结构定义在 `internal/domain`，数据库行/存储类型保持在 `internal/store`；
- 数据库约束与应用校验共同保障一致性；关键状态流转必须使用事务/原子条件更新；
- 不使用 Redis 作为持久化或授权事实来源。

## 2. 双数据库兼容

所有 schema、迁移与查询必须同时兼容 SQLite 与 PostgreSQL：

- schema 通过 `schemaSQLite` / `schemaPostgres` 两套建表语句维护，主键分别使用 `INTEGER PRIMARY KEY AUTOINCREMENT` 与 `BIGINT GENERATED ALWAYS AS IDENTITY`；
- 参数占位符使用当前实现统一的 `$1, $2...` 风格，由 `rebind` 在 SQLite 下转换为 `?`；不得手写两套不同 SQL；
- 注意差异：`ON CONFLICT`、`ALTER TABLE ADD COLUMN IF NOT EXISTS`（SQLite 需查 `PRAGMA table_info` 后补列）、部分索引语法、类型转换和大小写/函数行为；
- 迁移必须可重复执行（幂等）并保护既有数据；每次新增/修改迁移都必须补充 SQLite 与 PostgreSQL 兼容性验证或相应测试说明；
- 不假定 SQLite 与 PostgreSQL 的事务/并发行为完全相同；涉及并发保护时使用条件更新 + 事务并配合 `make race` 测试。

## 3. 命名与结构

- 表名、列名使用 snake_case；当前表包括：`user`、`resource`、`resource_log`、`ticket`、`ticket_log`、`action_log`、`role`、`permission`、`user_role`、`role_permission`、`cloud_account`、`release_*`、`diagnosis_*`、`notification_sent` 等；
- `"user"` 为保留字，SQL 中需正确引用（现有 schema 使用 `"user"`）；新增对象避开 PostgreSQL/SQLite 保留字；
- 避免无意义缩写和通用大杂烩表；
- 关联表（如 `user_role`、`role_permission`、`diagnosis_connection_resource`）使用明确复合主键或约束保证唯一性；
- 新增表/列时命名表达业务含义，并与领域模型、API 字段的映射保持清晰。

## 4. 主键、约束与索引

- 每张业务表使用稳定主键（自增/identity ID），不使用可变业务名称作为唯一身份主键；
- 必填字段使用 `NOT NULL`（结合默认值），唯一业务规则使用 `UNIQUE` 或唯一索引；
- 资源云同步身份键为 `(cloud_account_id, external_id)`，当前通过部分唯一索引 `idx_resource_cloud_identity` 保护；
- 回收工单的唯一约束通过部分唯一索引 `idx_ticket_pending_release` 防止同一资源存在多条进行中的回收工单；
- 权限码 `code` 唯一，用户 `username` 唯一；
- 索引围绕真实查询模式创建（列表过滤、排序、关联查询），避免无依据地为每个字段建索引；新增索引必须评估写入开销和双数据库兼容；
- 迁移中的约束/索引创建与调整必须可重复执行，不能 silent 破坏既有数据。

## 5. 时间与状态

- 时间字段使用明确命名，如 `created_at`、`updated_at`、`released_at`、`expires_on`、`started_at`、`finished_at`；
- 时间统一使用 UTC，现有业务时间通过 `domain.Now()`（RFC3339）或 UTC RFC3339 写入；日期字段按业务语义使用 `YYYY-MM-DD` 风格；
- 日期比较、到期提醒等业务必须保持现有字符串格式约定，避免混合精度/时区导致比较错误；
- 状态字段使用受控值（由 `domain` 常量定义），不以自由文本表达状态；
- 关键生命周期：
  - 资源：`空闲` → `在用` → `维护中`/`已回收` 等受控状态；回收使用 `released_at` 标记，历史日志保留；
  - 工单：`待审批` → `待处理` → `处理中` → `已完成`，以及 `已驳回`、`已取消`；
  - 发布任务：`pending` → `running` → `success`/`failed`；
  - 签发请求：`pending` → `signed`/`denied`/`error`（及过期处理）。

## 6. 删除与保留策略

- 软删除不是默认策略，按业务用途选择：
  - 资源回收通过 `released_at` 标记并保留记录，删除资源使用物理删除但受未完成工单保护；
  - 资源操作日志 `resource_log`、工单日志 `ticket_log`、外部动作回调日志 `action_log` 只追加保留；
  - 发布任务运行记录按配置保留最近 N 次（`keep_runs`），清理历史 run 时不得删除当前任务与仍需审计的记录；
  - 诊断运行/签发请求等审计/历史数据按业务规则保留，不随意级联删除；
- 删除/清理逻辑必须考虑关联约束与审计举证需要；涉及不可逆删除或大批量清理时必须先有明确方案与备份策略。

## 7. 迁移机制

- 项目当前不依赖版本化迁移文件目录，而是在 `internal/store` 中通过初始化/兼容迁移函数执行 schema 与兼容升级（`MigrateDB` 调用 `MigrateUserRole`、`MigrateUserSessionVersion`、`MigrateActionLog`、`MigrateResourceTable`、`MigrateCloudAccount`、`MigrateNotificationSent`、`MigrateRelease`、`MigrateTicket`、`MigrateDiagnosis`、`MigrateRBAC` 等）；
- 新增结构变化必须：
  1. 同时更新 SQLite/PostgreSQL 建表路径或迁移路径；
  2. 保证重复启动可安全执行；
  3. 保留并迁移既有数据（如旧表重建需按列复制，示例：`resource` 旧结构重建、旧 `user.role` 迁移到角色绑定）；
  4. 对旧库缺失的新列/权限码/种子数据进行幂等补齐；
  5. 补充迁移兼容测试或验证说明；
- 不得在迁移中隐式清空/破坏生产数据；高风险不可逆变更需备份、回滚/恢复方案和人工确认；
- 迁移前必须评估表大小、锁与执行时间；生产迁移应可审查、可观测失败。

## 8. 事务与并发一致性

- 多表原子变更使用事务（`tx`），事务范围保持短小，不在事务内等待远程网络请求（云 API、SSH、模型调用等应在事务外执行）；
- 关键并发路径使用“读取当前状态 + 条件更新/事务”保证原子性：
  - 工单审批/分配/完成/取消/回收；
  - 资源删除前检查未完成工单；
  - 回收工单唯一性；
  - 最后管理员保护（`system.permissions` 至少保留一个用户）；
  - 发布任务运行状态流转与日志记录；
  - 签发请求 pull/result 状态更新；
- 对唯一约束冲突、状态已变化等错误返回可理解的业务错误；不得通过覆盖写绕过不变量；
- 并发相关改动必须运行 `make race`，并补充竞态/并发测试（如 `internal/store/rbac_last_admin_race_test.go`、`ticket_concurrency_test.go`）。

## 9. 加密与敏感数据

- 敏感字段必须加密存储，当前使用 AES-GCM（`EncryptSecret`/`DecryptSecret`）：
  - 云账号 secret；
  - 发布凭证 secret（SSH 密码/私钥/证书/kubeconfig 等）；
  - 诊断连接手动 secret 与模型 API Key；
- 主密钥来自 `OMNIX_ENCRYPTION_KEY`，必须显式配置为安全非占位值；缺失或占位密钥拒绝启动/加密；
- 密钥轮换使用 `OMNIX_ENCRYPTION_KEY_OLD` 读取存量密文，新写入始终使用当前主密钥；
- 密码使用 PBKDF2-SHA256 带随机盐哈希（当前 100,000 次迭代，密码长度上限 256 字节），不得明文或可逆加密存储；
- 密文/nonce、密码哈希、明文密钥不得出现在 API 响应、日志、测试快照、导出文件中；
- 查询必须参数化；禁止把用户输入拼接进 SQL（排序/筛选白名单除外）。

## 10. 查询与性能

- 列表查询避免 N+1；复杂关联查询使用明确 SQL，并在热点路径（资源列表筛选、CSV 导入导出、同步 upsert）维护 benchmark 基线；
- 大数据量场景评估分页、索引和查询计划；新增高频查询应说明索引依据；
- 日志写入有大小/保留限制（发布日志有 256,000 字符截断与运行保留数配置），避免无界增长；
- 导入/导出与同步等批量操作应避免过长事务和不必要内存占用。

## 11. 安全与备份

- 数据库账号遵循最小权限，生产环境不得使用默认弱口令或把开发数据库暴露到不可信网络；
- 生产数据不得原样复制到开发/测试环境；测试使用临时数据库或隔离沙盒；
- 备份频率、保留期限、RPO/RTO 与恢复演练由部署和运维要求确定；备份文件应加密并限制访问；
- 涉及敏感数据导出、批量修改或不可逆删除的操作必须有审计与人工确认。
