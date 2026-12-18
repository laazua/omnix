# Proposal

## Why

SSH 诊断连接已支持关联资源主机并在诊断时从资源推导目标地址，但表单仍保留手填主机/端口/用户名路径，造成冗余与模型不一致。需要将 SSH 诊断连接收敛为仅资源驱动（凭证 + 资源 IP），避免重复输入。

## What Changes

- 收敛 SSH 诊断连接新建/编辑：仅允许选择“认证凭证 + 目标主机资源（>=1）”，不再展示或接受手填主机/端口/用户名。
- 无 `resource.list` 权限时不回退手填：页面明确提示无法选择资源并阻止 SSH 连接新建/编辑。
- 存量兼容（A）：未关联资源、仅有手填主机信息的旧 SSH 连接继续可查看、可执行诊断；但编辑保存时必须补选资源+凭证，不能再保存为手填模式。
- 认证/目标职责固定：用户名/端口来自认证凭证（端口缺省 22），目标地址来自所选资源 IP/private_ip。
- 不改变诊断执行的只读采集、权限、脱敏与密钥存储约束；不引入新的连接类型；不做数据库字段删除。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `web-frontend`: AI 助手 SSH 诊断连接新建/编辑仅资源驱动（凭证+资源），移除手填 host/port/user 与无权限回退；旧连接保持可查看/可执行。
- `ai-ops-diagnosis`: SSH 诊断连接新建/更新要求关联资源；运行时继续支持存量无资源旧连接执行（兼容 A）。

## Impact

- 前端：`web/src/views/Assistant.vue`（移除手填回退，补无权限阻止提示）。
- 后端：`internal/store/diagnosis.go`、`internal/httpapi/diagnosis.go`（create/update 校验收敛；旧记录执行兼容不变）。
- 测试：更新/新增诊断连接 API/store 测试（无资源创建/更新拒绝；旧无资源连接仍可执行/查看）。
- 规范：`docs/openspec/specs/web-frontend/spec.md`、`docs/openspec/specs/ai-ops-diagnosis/spec.md` delta。
