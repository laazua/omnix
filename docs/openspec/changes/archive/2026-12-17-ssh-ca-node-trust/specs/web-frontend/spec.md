# Spec Delta

## MODIFIED Requirements

### Requirement: 发版管理页面

系统 SHALL 提供发版管理前端页面，替换现有占位页，并按权限展示认证管理、发布任务、日志管理。

#### Scenario: 发布任务页面

- **WHEN** 具备 `release.tasks` 权限的用户进入发布任务页面
- **THEN** 页面可创建、查看并触发 Ansible 主机或 Kubernetes 发布任务

#### Scenario: 发布任务表单使用右侧抽屉

- **WHEN** 用户在发布任务页面点击新建或编辑任务
- **THEN** 页面从右侧抽屉展示任务表单，保存或取消后关闭抽屉

#### Scenario: 发布任务列表搜索

- **WHEN** 用户在任务列表输入搜索关键字
- **THEN** 列表按名称/类型/状态/创建人等信息过滤显示匹配任务

#### Scenario: 认证管理页面

- **WHEN** 具备 `system.credentials` 权限的用户进入系统管理下的认证管理页面
- **THEN** 页面可管理 SSH/Kubernetes 发布凭证，敏感信息不回显明文

#### Scenario: 配置 SSH CA 签发代理凭证

- **WHEN** 具备 `system.credentials` 权限的用户在认证管理页面选择 SSH CA 签发代理方式
- **THEN** 页面展示模式/主体/TTL 等元数据配置项，不要求输入 CA 私钥或证书内容

#### Scenario: 配置节点信任 SSH CA 公钥

- **WHEN** 具备 `system.credentials` 权限的用户在认证管理页面打开节点信任配置入口
- **THEN** 页面展示本地 SSH CA 公钥预览信息，并允许选择 SSH 主机资源与 SSH 凭证后发起配置，逐台显示执行结果

#### Scenario: 日志管理页面

- **WHEN** 具备 `release.logs` 权限的用户进入日志管理页面
- **THEN** 页面可查看发布任务执行日志与状态

#### Scenario: 无权限隐藏入口

- **WHEN** 用户不具备对应 release 权限
- **THEN** 菜单不显示对应页面入口，直访被拒绝

#### Scenario: 兼容旧认证管理路径

- **WHEN** 用户访问旧路径 `/pipeline-auth`
- **THEN** 系统跳转到 `/system/credentials`
