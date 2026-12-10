# Tasks

- [x] 1. `session.go` 实现 CSRF 种子 cookie、令牌推导与校验中间件
- [x] 2. `handlers.go` 中间件接线与令牌注入模板
- [x] 3. 全部 POST 表单加入 `csrf_token` 隐藏字段
- [x] 4. Go 测试：缺令牌/错令牌被拒，正常流程通过
- [x] 5. `go test`、`go vet`、`gofmt`、Playwright E2E 全绿
- [x] 6. 归档变更并提交
