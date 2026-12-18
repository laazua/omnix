# Design

## Context

见 proposal.md。现有 `CloudProvider` 接口与 `providerRegistry` 在 `internal/app/cloud_provider.go`；阿里云适配器已实现。`CloudInstance` 已定义归一化字段。

## Goals / Non-Goals

**Goals:**

- 腾讯云/AWS 可通过同一接口发现实例
- 归一化输出与错误行为一致
- 单元测试不依赖真实云

**Non-Goals:**

- 不支持 STS/AssumeRole/IMDS
- 不自动发现区域
- 不做资源同步策略变更（#4）

## Decisions

1. **腾讯云**
   - SDK：`github.com/tencentcloud/tencentcloud-sdk-go`（cvm v20170312 + common）
   - 凭证：账号 `access_key_id` 作为 SecretId，secret 作为 SecretKey
   - 区域：按传入 region 逐个查询
   - 状态映射：`RUNNING`->在用，`STOPPED`->空闲，其余->维护中
   - 名称/私网IP/公网IP 从 CVM Instance 字段取安全值（空指针保护）

2. **AWS**
   - SDK：`github.com/aws/aws-sdk-go-v2`（config + credentials + service/ec2）
   - 凭证：长期静态 AK/SK；按 region 构造 client
   - 实例查询：DescribeInstances 分页
   - 状态映射：`running`->在用，`stopped`->空闲，其余->维护中
   - 名称取 `Name` tag；IP 取 PublicIpAddress/PrivateIpAddress

3. **可测试性**
   - 适配器内部通过小接口/函数变量封装 SDK 调用（或构造 client 注入），单测用 fake 返回归一化前数据
   - 不在测试中访问真实网络

4. **错误**
   - 认证/权限/限流/网络错误原样包装上下文（含 provider/region），不包含 secret
   - 空区域列表由现有调用方处理

## Risks / Trade-offs

- [SDK 体积大] → 仅引入 cvm/ec2 必需模块。
- [字段差异] → 归一化只保证核心字段；厂商特有字段不入库。
- [无真实联调] → 需要你提供只读账号后手工验证；上线前先在测试账号跑一次。

## Migration Plan

- 仅代码与依赖变更，无 DB 迁移。
- 回滚：回退代码版本；go.mod 同步回退。
