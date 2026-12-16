# Spec Delta

## ADDED Requirements

### Requirement: 诊断连接使用认证管理凭证

系统 SHALL 允许用户在 AI 运维诊断连接表单中选择认证管理凭证作为认证来源，不要求手工粘贴密钥。

#### Scenario: 选择 SSH 凭证创建连接

- **WHEN** 用户创建 SSH 诊断连接并选择认证管理中的 SSH 凭证
- **THEN** 表单不要求输入密钥，连接保存后可用于诊断执行

#### Scenario: 选择 K8s 凭证创建连接

- **WHEN** 用户创建 K8s 诊断连接并选择认证管理中的 Kubernetes 凭证
- **THEN** 表单不要求输入 kubeconfig 密钥内容，连接保存后可用于诊断执行

#### Scenario: 不支持的凭证类型

- **WHEN** 用户选择诊断暂不支持的凭证类型
- **THEN** 系统明确拒绝并提示不支持的类型

#### Scenario: 存量旧连接兼容显示

- **WHEN** 用户查看未绑定凭证但已有历史密钥的旧诊断连接
- **THEN** 页面显示其可继续使用，不要求立即重新录入
