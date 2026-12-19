# Spec Delta

## ADDED Requirements

### Requirement: Helm Chart 发布任务
系统 SHALL 支持创建并执行 `helm` 类型发布任务，使用已配置的 `kubernetes` 凭证（kubeconfig）在目标集群执行 Helm 发布。

#### Scenario: 创建 Helm 发布任务
- **WHEN** 具备发布任务权限的用户提交 `helm` 任务，且 `release_name`、`chart`、凭证等必填字段合法
- **THEN** 系统保存任务配置（含可选 `namespace`/`chart_version`/`values_yaml`/`helm_bin`）并在任务列表展示

#### Scenario: 执行 Helm 发布
- **WHEN** 用户触发执行 `helm` 任务
- **THEN** 系统使用任务关联的 kubeconfig 调用 `helm upgrade --install` 发布指定 chart，并记录执行日志与成功/失败状态

#### Scenario: chart 或 release_name 非法
- **WHEN** 用户提交的 `chart`、`release_name`、`namespace`、`chart_version` 或 `helm_bin` 包含非法字符/非法形态
- **THEN** 系统拒绝保存或执行并返回明确错误，不执行外部命令

#### Scenario: values_yaml 参与发布
- **WHEN** 任务配置了 `values_yaml`
- **THEN** 系统将 values 内容作为临时文件传递给 Helm（不在日志中回显敏感凭证），按配置完成发布
