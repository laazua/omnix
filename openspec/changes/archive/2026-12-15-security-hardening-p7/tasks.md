# Tasks

## 1. 原子守卫

- [x] 1.1 在 `internal/store/rbac_crud.go` 将最后管理员守卫改为同一事务内原子生效（写入后同事务重查/条件约束，失败回滚），覆盖用户改角色/删用户/角色改权限/删角色路径；补回归/并发测试，验证 `go test -race ./internal/store ./internal/httpapi -run LastAdmin -count=1` 通过。

## 2. 集成验证

- [x] 2.1 运行并通过项目门禁：`make fmt vet test`；对受影响包运行 `go test -race ./internal/store ./internal/httpapi`；记录结果。

## Workflow follow-up

- 审核本 change 规划后再进入实现（`/openspec-apply-change security-hardening-p7`）。
- 实现完成后按项目流程创建新分支、提交并推送，再归档 change。
