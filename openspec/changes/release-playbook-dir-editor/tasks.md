# Tasks

## 1. 后端 Playbook 目录与接口

- [ ] 1.1 新增 playbook 目录配置与文件服务（默认 `./playbooks`）：实现列出/读取/保存 `.yml/.yaml` 基名文件，校验文件名/路径穿越/大小上限/YAML 语法；补充单元测试覆盖合法保存、非法文件名、穿越路径、非法 YAML。
- [ ] 1.2 新增 `GET/PUT /api/release/playbooks`（及按名读取）接口并接入 `release.tasks` 权限；补充 httpapi 测试覆盖列表/读取/保存与权限/校验失败。
- [ ] 1.3 调整 Ansible 任务配置校验与执行：新任务保存目录内 `playbook` 文件名；执行时解析受限目录文件，保留旧 `playbook` 路径与旧 `playbook_content` inline 兼容；补充 store/releaseexec 测试覆盖新模式、旧 path、旧 inline。

## 2. 前端下拉选择与弹窗编辑

- [ ] 2.1 在 `ReleaseTasks.vue` 将 Playbook 改为目录文件下拉选择（去掉自由路径输入），加载/刷新 playbook 列表并提交所选文件名；验证 `make web` 通过。
- [ ] 2.2 实现“在线编辑 YAML”弹窗：文件名输入 + YAML 高亮/格式化/校验 + 保存到目录，保存后刷新并选中；兼容展示旧 inline/path 任务；验证 `make web` 通过。

## 3. 集成验证

- [ ] 3.1 运行 `make fmt vet test` 与 `make web` 确认通过；本地沙箱验证目录 playbook 选择/保存与执行链路（使用假 ansible_bin）。

## Workflow follow-up

- 人工审核方案后再进入实现（`/openspec-apply-change release-playbook-dir-editor`）。
- 实现完成后验收并归档（`/openspec-archive-change release-playbook-dir-editor`）。
