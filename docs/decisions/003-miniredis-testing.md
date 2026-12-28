# ADR-003: 测试使用 miniredis 进程内 Mock

**状态**: 已采纳  
**日期**: 2026-12-28

## 背景

`models/task_test.go` 导入路径过时（`rtsp/record` 不存在），且所有模型函数直接操作 `*redis.Client`，测试需要运行中的 Redis 实例。这导致 `go test` 无法在无 Redis 环境下运行。

## 方案

引入 `github.com/alicebob/miniredis/v2` 作为测试依赖。在 `models/setup_test.go` 的 `TestMain` 中启动进程内 miniredis 实例，将 `models.db` 指向 mock 地址。所有测试自动使用 mock，无需外部 Redis。

## 备选及未选原因

| 备选方案 | 未选原因 |
|---|---|
| 定义 DB 接口 + 内存实现 | 需要修改所有模型函数的返回类型（go-redis Cmd 类型不可外部构造），侵入性太大 |
| Docker Redis 容器 | 需要 Docker 环境，CI 配置复杂 |
| 跳过需要 Redis 的测试 | 等于没有测试，不可接受 |

## 主要约束

- 不修改生产代码的数据访问层
- 测试可在无外部服务环境下运行
- 新依赖仅限 test scope

## 已知代价

- 新增 test-only 依赖 `miniredis/v2`（MIT 许可证）
- miniredis 不支持所有 Redis 命令（当前使用的命令均支持）

## 重新评估条件

- 如果 miniredis 不支持新的 Redis 命令，考虑替换为 `redismock`
- 如果需要测试 Redis 特有行为（持久化、复制），使用真实 Redis
