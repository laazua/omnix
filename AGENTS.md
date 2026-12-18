# AGENTS.md

## 开发流程
- /openspec <用户的需求说明>
- 探索需求：/openspec-explore
- 创建变更：/openspec-propose
- 审核方案：人工审核，确认后再往后走
- 实现方案：/openspec-apply-change
- 验收归档：/openspec-archive-change
- 本地提交到新分支，方便远程合并；不要有文件变更就提交
- 每次提交前先运行 `make e2e`，通过后再提交（CI 不执行前端构建与 E2E）

## Git 分支与 PR
- 新分支一律基于最新主干创建：`git fetch origin --prune && git switch -c <branch> origin/main`；本地 `main` 落后时不要基于它建分支
- 合并后先同步主干：`git switch main && git pull --ff-only`，不复用已合并的分支
- 推送前自检：`git log --oneline origin/main..HEAD` 中不应包含已被主干吸收的提交
- PR 报 merge conflicts 时，先判断是否「分支基于了已被 squash 合并的提交」，能自行处理，不要停下来问：
  1. `git fetch origin --prune`
  2. `git cherry origin/main` —— 输出以 `-` 开头的提交是已被主干吸收的
  3. `git rebase --onto origin/main <最后一个被吸收的提交>`，只重放剩余提交
  4. `git push --force-with-lease`（禁止 `--force`）
  5. 复核 `git diff --stat origin/main` 只剩本次改动

## 技术栈
- go1.24+
- vue3 + typescript

## 代码约束
- 单元测试
- 模糊测试
- 基准测试
- 回归测试
- 功能测试
- 竞态条件检测
- 代码风格满足google官方go编码规则
- 具体功能代码的实现，根据具体场景选择23中设计模式中最适用的进行实现
- 代码功能不能冗余，且代码运行的效率要高(以较小的资源运行更多的任务)

## 回复思考输出要求
- 用中文输出
