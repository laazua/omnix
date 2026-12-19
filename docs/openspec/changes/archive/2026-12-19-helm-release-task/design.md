# Design

## Context

见 `proposal.md`。当前发布任务仅有 `ansible_host`（Ansible）与 `kubernetes`（kubectl set image），执行器按 `task.Type` 分发；凭证类型为 `ssh`/`kubernetes`。Helm 发布复用 kubeconfig，但配置与命令与 set-image 不同。

## Goals / Non-Goals

**Goals:**
- 新增 `helm` 任务类型，支持 `helm upgrade --install` 发布。
- 复用 `kubernetes` kubeconfig 凭证、现有任务运行/日志/超时/webhook 机制。
- 对配置做明确校验，避免参数注入与非法输入。

**Non-Goals:**
- 不新增凭证类型，不支持 chart 包上传/仓库管理/`helm repo add`。
- 不支持 Helm 以外的编排（rollback/uninstall/模板渲染预览）。
- 不改变现有 `ansible_host`/`kubernetes` 行为。

## Decisions

- **类型建模**：新增 `ReleaseTaskTypes` 值 `helm`（而非 kubernetes 子模式），与现有 type->executor 分发一致。
- **凭证**：`helm` 任务要求 `credential.type == "kubernetes"`，复用现有 secret 读取/加密存储。
- **配置字段**：
  - `release_name`（必填）
  - `chart`（必填，repo/name / oci://... / 本地路径/.tgz）
  - `namespace`（可选，默认 `default`）
  - `chart_version`（可选）
  - `values_yaml`（可选）
  - `helm_bin`（可选，默认 `helm`）
- **校验**：
  - `release_name`/`namespace`/`chart_version`/`helm_bin`：沿用严格安全字符规则（拒绝空白/控制字符/非法符号；`helm_bin` 复用可执行路径安全规则）。
  - `chart`：单独校验（允许字母数字及 `._:/@+-`，禁止空白/控制字符，禁止 `-` 前缀），兼容 oci:// 与路径但阻断 flag 注入。
  - `values_yaml`：可选文本；非空时写入临时文件（0600）通过 `-f` 传入；限制合理大小（如 256KB）防滥用。
- **执行命令**：`helm --kubeconfig <tmp>/kubeconfig -n <namespace> upgrade --install <release> <chart> [--version <v>] [-f <tmp>/values.yaml]`；超时 10m；stdout/stderr 流式写入现有 logSink。
- **前端**：任务类型下拉增加 `helm`；表单显示 helm 字段；编辑回显 config；凭证下拉沿用 kubernetes 凭证（按任务类型过滤/提示）。

## Risks / Trade-offs

- [chart 校验过严/过松] → 采用“字符白名单 + 禁止 `-` 前缀”折中；覆盖常见 repo/oci/路径形态，阻断 flag 注入。
- [values 含敏感信息] → 与 playbook/extra_vars 同属受信运维输入；不额外打印文件内容，沿用现有日志/存储规则。
- [服务器未安装 helm] → 执行失败并返回命令错误（与 kubectl/ansible 行为一致）。

## Migration Plan

- 无数据库结构迁移（`type/config_json` 已为通用字段）；仅代码与规范更新。
- 回滚：回退代码即可（已保存的 helm 任务将不可执行/不可识别，属预期）。

## Open Questions

<!-- None. -->
