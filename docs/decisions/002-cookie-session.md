# ADR-002: HTTP 会话使用 Cookie Store（非 Redis）

**状态**: 已采纳  
**日期**: 2026-12-28

## 背景

项目已有 `sessions/redistore.go` 和 `sessions/gormstore.go` 两种会话存储实现，但均未在路由中初始化。需要选择一种会话存储方案来支撑 `NeedLogin` 认证中间件。

## 方案

使用 `gorilla/sessions.NewCookieStore` 作为会话存储。Session 数据加密后存储在客户端 Cookie 中，无需外部存储服务。通过 `cookieStoreAdapter` 适配项目已有的 `sessions.Store` 接口。

## 备选及未选原因

| 备选方案 | 未选原因 |
|---|---|
| Redis Store（已有 redistore.go） | 引入 Redis 连接依赖，session 数据量小，Cookie 足够 |
| GORM Store（已有 gormstore.go） | 引入数据库依赖，当前阶段过重 |

## 主要约束

- 不引入额外存储服务依赖
- 与项目已有 `sessions` 包接口兼容
- 支持 session 过期（7 天）

## 已知代价

- Session 数据存储在客户端，大小受限（约 4KB）
- 无法实现服务端强制下线（除非更换密钥）
- 多实例部署时需共享加密密钥

## 重新评估条件

- 需要服务端会话管理（强制下线、在线列表）时切换到 Redis Store
- 多实例部署时统一 `session-secret` 配置
