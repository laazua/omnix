# Tasks

## 1. 后端配置校验与执行

- [ ] 1.1 在 `internal/store`/`internal/domain`（按现有职责落点）为 Ansible 发布任务配置增加 `playbook_mode`/`playbook_content` 规范化与校验：inline 模式非空、YAML 语法合法、大小 <= 256KB；path 模式保留现有路径校验；旧任务缺省 path 兼容。补充 store/httpapi 测试覆盖 inline 保存/非法 YAML/超限/旧 path 兼容。
- [ ] 1.2 在 `internal/releaseexec/exec.go` 支持 inline playbook：执行时将内容写入临时目录 `playbook.yml` 并传给 ansible-playbook；path 模式行为不变。补充 exec 测试覆盖 inline 模式选择临时文件路径/参数与空内容报错。

## 2. 前端 YAML 编辑器与模式切换

- [ ] 2.1 在 `web/` 增加 YAML 编辑所需轻量依赖（CodeMirror 6 YAML + `yaml` 解析/格式化）并完成构建配置；验证 `npm install`/`make web` 通过。
- [ ] 2.2 在 `web/src/views/ReleaseTasks.vue` 将 Playbook 字段改为“路径/在线编辑”双模式：inline 模式提供 YAML 高亮编辑区、格式化按钮、语法校验提示；保存/编辑回填兼容旧 `playbook` 路径任务；Kubernetes 表单不变。验证 `make web` 通过且表单提交包含正确 config。

## 3. 集成验证

- [ ] 3.1 运行 `make fmt vet test` 与 `make web` 确认通过；按需做本地沙箱验证（创建 inline playbook 任务并执行到 ansible 调用参数/日志可见）。

## Workflow follow-up

- 人工审核方案后再进入实现（`/openspec-apply-change release-playbook-inline-editor`）。
- 实现完成后验收并归档（`/openspec-archive-change release-playbook-inline-editor`）。
