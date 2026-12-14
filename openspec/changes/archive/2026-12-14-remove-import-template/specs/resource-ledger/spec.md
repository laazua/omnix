# Spec Delta

## ADDED Requirements

### Requirement: CSV 批量导入

系统 SHALL 支持通过 CSV 批量导入资源，并在导入前逐行校验。导入 SHALL 支持生命周期/成本字段以及 `provider`、`external_id`、`cloud_account_id` 分类列。

#### Scenario: 导入合法文件

- **WHEN** 用户上传列名合法、每行数据完整的 CSV
- **THEN** 系统一次性导入全部行，并报告成功行数

#### Scenario: 导入含错误行

- **WHEN** 上传的 CSV 存在云资源身份重复、缺失必填字段或字段格式非法的行
- **THEN** 系统不导入任何行，并逐行列出错误原因和行号

### Requirement: CSV 导出

系统 SHALL 支持将当前筛选结果导出为 CSV，导出内容 SHALL 包含生命周期/成本字段以及 `provider`、`external_id`、`cloud_account_id` 分类列。

#### Scenario: 导出筛选结果

- **WHEN** 用户在已应用筛选的列表页点击导出
- **THEN** 系统下载包含当前筛选结果的 CSV 文件，且包含新增字段列

## REMOVED Requirements

### Requirement: CSV 批量导入与导出

**Reason**：拆分导入与导出为独立需求，并移除“提供可下载导入模板”的要求与场景。

**Migration**：模板下载入口与接口删除；CSV 导入、导出行为不变。
