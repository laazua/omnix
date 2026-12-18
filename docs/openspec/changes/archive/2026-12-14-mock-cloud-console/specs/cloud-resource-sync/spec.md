# Spec Delta

## ADDED Requirements

### Requirement: endpoint 云账号同步

系统 SHALL 在云账号配置 endpoint 时，通过 endpoint 拉取实例数据；未配置 endpoint 时保持原真实 provider 行为。

#### Scenario: 通过沙盒 endpoint 同步

- **WHEN** 用户同步配置了 endpoint 的云账号
- **THEN** 系统从 endpoint 拉取该 provider/region 的实例并按现有 upsert 规则写入资源台账

#### Scenario: 未配置 endpoint 保持真实同步

- **WHEN** 用户同步未配置 endpoint 的云账号
- **THEN** 系统按原有真实云 provider 执行同步
