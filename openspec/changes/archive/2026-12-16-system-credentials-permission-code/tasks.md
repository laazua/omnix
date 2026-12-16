## 1. 后端：权限码迁移与可编辑

- [x] 1.1 将凭证权限 seed 从 `release.auth` 调整为 `system.credentials`（父级 `system`），并在初始化/seed 路径兼容旧库：将已存在的 `release.auth` 安全迁移为 `system.credentials`，保留 permission id 与角色绑定
- [x] 1.2 更新发布凭证相关鉴权检查为 `system.credentials`（`internal/httpapi/release.go` 等），并补充/更新测试覆盖迁移与鉴权
- [x] 1.3 让权限更新支持 code：`store.UpdatePermission`/API 接收并校验 code（唯一、格式），保留角色绑定不变；补充 store/API 测试

## 2. 前端：权限码与编辑能力

- [x] 2.1 更新菜单/路由权限码为 `system.credentials`（认证管理页面入口/守卫）；确认旧 `/pipeline-auth` 重定向不变
- [x] 2.2 权限管理页面允许编辑权限 code（保存时提交 code），并对内置/敏感权限码编辑显示风险提示

## 3. 验证

- [x] 3.1 运行 `make fmt vet test` 与 `make web` 确认通过
