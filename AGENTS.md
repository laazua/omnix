# AGENTS.md

## 开发流程
- /openspec <用户的需求说明>
- 探索需求：/openspec-explore
- 创建变更：/openspec-propose
- 审核方案：人工审核，确认后再往后走
- 实现方案：/openspec-apply-change
- 验收归档：/openspec-archive-change
- 本地提交到新分支，方便远程合并；不要有文件变更就提交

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
