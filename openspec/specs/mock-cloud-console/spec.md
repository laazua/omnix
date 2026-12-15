# mock-cloud-console Specification

## Purpose

提供独立运行的模拟云平台控制台与 mock API，支持在阿里云/腾讯云/AWS 三个平台中创建测试实例，并供 Omnix 通过云账号 endpoint 同步。

## Requirements

### Requirement: 独立模拟云平台控制台

系统 SHALL 提供独立运行的模拟云平台控制台，支持按阿里云、腾讯云、AWS 三个平台管理测试实例数据。控制台登录凭据 MUST 显式配置且不得为空；凭据缺失、空值或无效时系统 MUST fail-closed（拒绝启动或拒绝认证），不得放行管理操作。

#### Scenario: 登录模拟云平台

- **WHEN** 用户访问模拟云平台页面并提交正确的已配置凭据
- **THEN** 用户可登录并进入平台控制台

#### Scenario: 凭据缺失或空值时拒绝启动

- **WHEN** 模拟云平台在未配置有效用户名/密码（缺失或空值）的情况下启动
- **THEN** 系统拒绝启动并给出明确错误，不以空凭据提供可登录控制台

#### Scenario: 错误凭据被拒绝

- **WHEN** 用户提交错误的用户名或密码
- **THEN** 系统拒绝登录，不建立会话

#### Scenario: 创建测试实例

- **WHEN** 用户在某个平台控制台创建实例
- **THEN** 实例数据被保存，并可通过该平台 mock API 查询

#### Scenario: 修改或删除测试实例

- **WHEN** 用户修改或删除已存在的测试实例
- **THEN** mock API 返回更新后的数据

### Requirement: 模拟云平台 mock API

系统 SHALL 为阿里云、腾讯云、AWS 提供按 provider 和 region 查询实例的 mock API，供 Omnix 同步使用。

#### Scenario: Omnix 按区域查询实例

- **WHEN** Omnix 请求某 provider 的 region 实例列表
- **THEN** mock API 返回该 provider/region 下的实例数据
