# Design

## Context

见 proposal.md。现状：阿里云同步在 `internal/app/sync_aliyun.go` 直接读取 `ALIBABA_CLOUD_*` 环境变量并构造 SDK client；无账号表、无凭证存储。`resource.cloud_account_id` 已在前序变更加入（可空）。

## Goals / Non-Goals

**Goals:**

- 管理员可在系统内维护多个云账号（含多厂商 provider）
- secret 加密落库、API/日志脱敏
- 统一 Provider 适配器接口，阿里云先落地

**Non-Goals:**

- 不切换现有 env 同步路径（变更 4）
- 不实现腾讯云/AWS 适配器（变更 3）
- 不做账号连通性测试按钮（可后续加）
- 不做密钥轮换/多版本密钥

## Decisions

1. **数据模型 `cloud_account`**
   - `id, name, provider, access_key_id, secret_ciphertext, secret_nonce, regions(TEXT JSON array), enabled(bool int), created_at, updated_at`
   - `name` 在系统内唯一（便于识别）；`provider + access_key_id` 不做唯一硬约束（同账号不同名误配由管理员负责）
   - `regions` 存 JSON 字符串，如 `["cn-hangzhou","cn-beijing"]`

2. **加密**
   - `OMNIX_ENCRYPTION_KEY` 任意非空字符串；服务端用 `SHA-256(key)` 派生 32 字节 AES-256-GCM 密钥（避免要求用户提供精确长度）
   - 每次写入生成随机 nonce；库中存 `secret_ciphertext`、`secret_nonce`（base64）
   - 解密仅在同步/适配器调用时发生，不进入日志/响应

3. **脱敏**
   - `access_key_id` 响应为掩码：长度 <= 8 全遮蔽，否则 `****` + 末 4 位
   - `has_secret` 布尔值用于前端判断是否已配置密钥
   - 更新时 `secret` 为空表示“不修改”，非空表示替换

4. **Provider 接口**
   ```go
   type CloudProvider interface {
       Provider() string
       ListInstances(ctx context.Context, account CloudAccount, region string) ([]CloudInstance, error)
   }
   ```
   `CloudInstance` 为归一化结构（ExternalID/Name/Spec/PublicIP/PrivateIP/Region/Status/CreatedAt）。注册表按 provider 名称查找；未注册返回明确错误。

5. **阿里云适配器**
   - 从现有 `AliyunSDKClient.DescribeInstances` 抽取/复用，改为按传入账号凭证与 region 构造 client
   - 维持现有状态映射（running->在用, stopped->空闲, 其他->维护中）

6. **API（admin only）**
   - `GET /api/cloud-accounts` 列表（脱敏）
   - `POST /api/cloud-accounts` 创建
   - `GET /api/cloud-accounts/{id}` 详情（脱敏）
   - `PUT /api/cloud-accounts/{id}` 更新
   - `DELETE /api/cloud-accounts/{id}` 删除
   - provider 枚举固定为 `aliyun/tencent/aws`；区域列表非空。

7. **前端**
   - `/cloud-accounts` 管理页（admin 可见），表单支持多区域输入（逗号/换行分隔），secret 输入框编辑时留空表示不变。

## Risks / Trade-offs

- [SHA-256 派生密钥简单但无盐/慢哈希] → 可接受：密钥来自服务端环境变量，不是用户口令；威胁模型是 DB 泄露时 secret 不明文。
- [未做连通性测试] → 创建时无法立即发现 AK 错误；同步时会报错（变更 4 接入后可见）。
- [保留 env 同步路径] → 两套并存到变更 4；本变更不触碰旧路径以免回归。
- [未做密钥轮换] → 后续如需换 `OMNIX_ENCRYPTION_KEY`，需离线重加密脚本（不在本次范围）。

## Migration Plan

- `initDB` 创建 `cloud_account` 表（`CREATE TABLE IF NOT EXISTS`）。
- 无数据迁移；现有 env 同步不受影响。
- 回滚：移除代码与表；不影响 resource 表。

## Open Questions

- 是否需要“测试连接”按钮？（建议变更 4 一并做，复用同步路径）
- provider=`tencent/aws` 在本变更 UI 是否可选？（建议可选可保存，但提示“适配器待接入”，避免变更 3 再改模型）
