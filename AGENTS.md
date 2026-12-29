# AGENTS.md — EasyDarwinGo 项目协作协议

> 基于 AGENTS-v1.1 模板裁剪。适用于进入本仓库的 Coding Agent。

## 项目基本信息

- 项目名称：EasyDarwinGo
- 项目目标：高性能开源 RTSP 流媒体服务器，支持推流转发、拉流转推、录像回放、关键帧缓存
- 技术栈：Go 1.13+ / Gin / Redis / Protobuf / gorilla sessions / Vue 2 + AdminLTE
- 代码托管位置：`github.com/GB28181/EasyDarwinGo`
- 部署环境：开发
- 项目地图与架构：`docs/architecture.md`
- 当前状态：`docs/current-state.md`
- 需求与功能设计：`docs/specs/`（含 `getting-started.md` 新手入门教程）
- 决策记录：`docs/decisions/`
- 测试报告：`docs/test-reports/`
- 任务交接：`docs/handovers/`

## 项目地图

| 目录 | 职责 | 可修改性 |
|---|---|---|
| `main.go`, `config.go` | 入口、主配置 | 允许修改 |
| `rtsp/` | RTSP 协议栈（服务端/客户端/推拉流/录像/VOD） | 允许修改 |
| `routers/` | HTTP API 路由与处理器 | 允许修改 |
| `models/` | 数据层（Redis CRUD） | 允许修改 |
| `record/` | 磁盘录像存储 | 允许修改 |
| `sessions/` | HTTP 会话中间件 | 允许修改 |
| `service/` | 系统服务封装（install/start/stop） | 允许修改 |
| `cors/` | CORS 中间件 | 允许修改 |
| `utils/` | 工具函数 | 允许修改 |
| `tls/` | TLS 支持 | 允许修改 |
| `web_src/` | 前端源码（Vue 2 SPA） | 允许修改 |
| `www/` | 前端构建产物 | 禁止手改（由 webpack 生成） |
| `docs/` | 全部项目文档（架构/规范/决策/测试/交接/研究） | 允许新增 |

## 允许直接执行的命令

```bash
go build ./...              # 构建；前置条件：Go 1.13+，需 easydarwin.ini 或容忍缺失
go vet ./...                # 静态检查
go test ./models/... -v -count=1   # 模型测试（使用 miniredis，无需外部 Redis）
```

已知注意事项：
- `easydarwin.ini` 不存在时使用默认配置，不会 panic（已修复）
- 测试通过 `miniredis` 进程内 mock，无需启动外部 Redis

## 文档规范

### 新增功能

新功能或跨模块修改前，在 `docs/specs/` 写简明设计（用户问题、目标、方案、验收标准）。

### 架构决策

涉及核心模型、接口、数据所有权变化时，在 `docs/decisions/` 记录 ADR，格式：

```
NNN-标题.md
  状态: 已采纳 / 已废弃
  背景:
  方案:
  备选及未选原因:
  主要约束:
  已知代价:
  重新评估条件:
```

### 测试报告

测试报告写入 `docs/test-reports/YYYY-MM-DD-描述.md`，包含：执行者、时间、环境、命令、结果、失败原因。

### 任务交接

任务结束时在 `docs/handovers/YYYYMMDD-任务简称.md` 写五件套：实现、决策、测试、遗留、交接。

## 状态表达

交付时准确区分：仅分析 / 本机已修改 / 本地已提交 / 已推送远端 / 已部署 / 已线上核实。

## 授权边界

- 阅读分析、本地可逆修改、编写和运行测试：直接执行
- 新增依赖、修改公共接口、跨模块重构：先说明方案再执行
- 远端推送、部署、删除数据、修改 CI 配置：须人工确认
