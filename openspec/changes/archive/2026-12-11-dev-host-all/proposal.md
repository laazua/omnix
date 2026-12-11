# Proposal

## Why

`make dev` 启动的 Vite 只监听回环地址，页面上只能从本机访问。需要在内网其他设备（手机、同事机器、容器外的浏览器）上打开开发页面验证时打不开。

## What Changes

- `Makefile` 的 `dev` 目标改为 `npm run dev -- --host 0.0.0.0`，让前端开发服务器监听所有网卡
- 后端监听地址不变（仍是 `:8000`，本身已监听所有网卡）
- `README.md` 开发小节补充「内网可访问」说明，并提示仅在可信网络使用
- 不改 Vite 配置、不改后端、不引入依赖

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `project-layout`: `dev` 目标的前端开发服务器由仅回环改为监听所有网卡，并明确由此带来的内网访问能力与安全边界

## Impact

- 修改：`Makefile`、`README.md`
- 行为变化：开发服务器暴露到内网（安全影响仅限于开发者本机运行 `make dev` 期间）
