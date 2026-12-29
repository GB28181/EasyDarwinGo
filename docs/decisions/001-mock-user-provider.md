# ADR-001: RTSP 认证使用 UserProvider 接口 + Mock 实现

**状态**: 已采纳  
**日期**: 2026-12-28

## 背景

`rtsp/auth.go:CheckAuth()` 硬编码 `"user.Password"` 作为密码，函数末尾恒返回 `user not exists`。认证系统完全未完成，无法验证任何用户。

## 方案

定义 `UserProvider` 接口（`GetPassword(username) (string, error)`），默认使用 `MockUserProvider`（内存存储，含 admin/admin）。`CheckAuth` 通过包级 `authProvider` 变量查询用户密码。生产环境通过 `rtsp.SetUserProvider()` 替换。

## 备选及未选原因

| 备选方案 | 未选原因 |
|---|---|
| 直接连接 SQLite/GORM 用户表 | 引入数据库依赖，当前阶段过重 |
| 在 Redis 中存储用户 | 与用户管理模块耦合，RTSP 层不应依赖 Redis |
| 配置文件中硬编码用户列表 | 不支持动态增删用户，不灵活 |

## 主要约束

- 不引入新的外部依赖
- 保持 RTSP 层与存储层解耦
- 支持运行时替换实现

## 已知代价

- **Mock 不支持持久化**：重启后自定义用户丢失，仅保留默认 `admin/admin`
- **密码明文存储**：Digest Auth 需要明文计算 MD5，内存中密码为明文
- **不适用于生产环境**：Mock 仅用于开发和测试，生产环境必须替换为持久化实现（如 `RedisUserProvider`）
- **当前状态**：`MockUserProvider` 为最终实现，无 `RedisUserProvider` 实现计划（用户管理 API 已独立实现 Redis 用户存储，RTSP 认证层与 HTTP 用户管理层解耦）

## 重新评估条件

- 用户管理模块成熟后，实现 `RedisUserProvider` 替换 Mock
- 需要支持多租户或角色权限时
