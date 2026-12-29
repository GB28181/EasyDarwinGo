# EasyDarwin For GB28181

+ Go Version 

Merged :

+ [chenww05/EasyDarwin](https://github.com/chenww05/EasyDarwin)
+ [raininfall/EasyDarwin](https://github.com/raininfall/EasyDarwin)

## 说明

+ 1、升级到了go mod，基于mod编译，移除了原始的vendor方式编译
+ 2、移除了原始仓库中的cpp 和 node 版本代码分支，只留下Go版本
+ 3、合并了[chenww05/EasyDarwin](https://github.com/chenww05/EasyDarwin) 和[raininfall/EasyDarwin](https://github.com/raininfall/EasyDarwin)两个仓库的新增features和优化

## 构建

```bash
go build ./...
```

## 测试

```bash
go test ./models/... ./rtsp/... ./routers/... -v -count=1
```

测试使用 `miniredis` 进程内 mock，无需外部 Redis 实例。

## Docker

```bash
docker-compose up -d
```

## 文档

所有项目文档统一放在 `docs/` 下：

| 文档 | 位置 | 说明 |
|---|---|---|
| 协作协议 | `AGENTS.md` | 人机协作规则、授权边界、命令清单 |
| 架构文档 | `docs/architecture.md` | 模块依赖、数据流、并发模型 |
| 当前状态 | `docs/current-state.md` | 完成度、修改范围、下一步 |
| 架构研究 | `docs/research/` | 全仓库源码分析、修复记录 |
| 新手指南 | `docs/specs/getting-started.md` | 零配置启动、首次使用、常见问题 |
| 产品需求 | `docs/specs/product-requirements.md` | 产品定位、功能清单、用户旅程 |
| API 规范 | `docs/specs/api-spec.md` | HTTP API + RTSP 认证接口 |
| 部署指南 | `docs/specs/deployment-guide.md` | 环境要求、Docker、故障排查 |
| 开发指南 | `docs/specs/development-guide.md` | 项目结构、构建、测试、前端开发 |
| 决策记录 | `docs/decisions/` | ADR（架构决策记录） |
| 测试报告 | `docs/test-reports/` | 测试覆盖与运行结果 |
| 交接文档 | `docs/handovers/` | 任务交接五件套 |
