# local-cloud-sandbox Specification

## Purpose

提供本地沙盒模式：在不调用真实云 SDK 的情况下模拟阿里云/腾讯云/AWS 资源发现结果，并以隔离方式运行，便于本地演示资源同步与资源管理操作。

## Requirements

### Requirement: 本地三云沙盒同步

系统 SHALL 提供本地沙盒模式，在不调用真实云 SDK 的情况下模拟阿里云、腾讯云、AWS 的资源发现结果，用于演示资源同步与资源管理操作。当云账号配置了 endpoint 时，系统 MUST 通过该 endpoint 拉取 mock 实例；当云账号未配置 endpoint 时，系统 MUST 返回内置样例实例。

#### Scenario: 启用沙盒模式

- **WHEN** 服务以沙盒模式启动
- **THEN** 云同步使用沙盒 mock provider，而不是真实云 SDK

#### Scenario: 通过 endpoint 同步 cloud-sandbox 实例

- **WHEN** 用户在沙盒模式下同步一个配置了 endpoint 的启用云账号
- **THEN** 系统从该 endpoint 拉取对应 provider/region 的实例并按现有 upsert 规则写入资源台账，不返回内置样例实例

#### Scenario: 同步阿里云沙盒账号

- **WHEN** 用户在沙盒模式下同步一个 provider 为 aliyun 且未配置 endpoint 的启用云账号
- **THEN** 系统返回阿里云样例实例并按现有 upsert 规则写入资源台账

#### Scenario: 同步腾讯云沙盒账号

- **WHEN** 用户在沙盒模式下同步一个 provider 为 tencent 且未配置 endpoint 的启用云账号
- **THEN** 系统返回腾讯云样例实例并按现有 upsert 规则写入资源台账

#### Scenario: 同步 AWS 沙盒账号

- **WHEN** 用户在沙盒模式下同步一个 provider 为 aws 且未配置 endpoint 的启用云账号
- **THEN** 系统返回 AWS 样例实例并按现有 upsert 规则写入资源台账

#### Scenario: 指定账号同步仅影响目标账号

- **WHEN** 用户在沙盒模式下指定单个云账号同步
- **THEN** 系统仅同步该账号的 mock 实例，不同步其它账号

### Requirement: 沙盒隔离运行

系统 SHALL 提供隔离的本地沙盒运行方式，避免污染开发或生产数据。

#### Scenario: 启动沙盒

- **WHEN** 用户执行沙盒启动命令
- **THEN** 系统使用独立数据库、独立端口和独立运行配置启动 Omnix

#### Scenario: 沙盒预置演示数据

- **WHEN** 沙盒首次启动
- **THEN** 系统提供可登录的管理员账号和可用于同步的三家云账号配置入口或预置数据
