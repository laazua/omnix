# Tasks

## 1. 数据与汇总

- [x] 1.1 新增 `notification_sent` 表迁移与当日去重读写
- [x] 1.2 实现到期汇总查询（当前持有、expires_on 命中 today+30/+7/+1）与消息渲染

## 2. 通道与发送

- [x] 2.1 实现邮件通道（SMTP env，固定收件人）
- [x] 2.2 实现钉钉/飞书/企业微信 webhook 通道（未配置跳过、失败隔离）

## 3. 调度与接口

- [x] 3.1 实现每日调度（OMNIX_NOTIFY_ENABLED/HOUR）与手动触发 API（admin/ops）
- [x] 3.2 在 run.go 接入调度器启动

## 4. 测试与验证

- [x] 4.1 单测：汇总分组/空结果不发送/已回收排除/去重/通道跳过与失败隔离
- [x] 4.2 运行 `make fmt vet test web e2e` 回归通过

## Workflow follow-up

- 按项目流程人工审核 proposal/spec/design/tasks 后再 apply。
- 实现合并后归档本 change，同步主 spec。
