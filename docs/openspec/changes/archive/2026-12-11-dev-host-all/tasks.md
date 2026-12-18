# Tasks

## 1. 修改 dev 目标

- [x] 1.1 `Makefile` 的 `dev` 目标改为 `$(NPM) run dev -- --host 0.0.0.0`；验证：`make dev` 启动后 Vite 输出 Network 地址，且 `ss -ltn` 显示 `0.0.0.0:5173`
- [x] 1.2 `README.md` 开发小节补充内网访问与「仅在可信网络使用」的提示；验证：描述与 `make dev` 实际输出一致

## 2. 验证

- [x] 2.1 `make dev` 后从非回环地址访问（如本机内网 IP）页面与 `/api/*`；验证：页面可加载，接口返回正常
- [x] 2.2 Ctrl-C 后后端与前端进程均退出；验证：`:8000`/`:5173` 无监听

## Workflow follow-up

- 按项目流程人工审核 proposal/spec 后再 apply。
- 合并后归档本 change。
