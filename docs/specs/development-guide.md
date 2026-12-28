# EasyDarwinGo 开发指南

## 开发环境

- Go 1.13+（推荐 1.21+）
- Node.js 20.19+（前端开发）
- Redis 5.0+（可选，测试用 miniredis）

## 项目结构

```
main.go              # 入口
config.go            # 主配置
rtsp/                # RTSP 协议栈
routers/             # HTTP API
models/              # 数据层（Redis）
record/              # 录像存储
sessions/            # 会话管理
service/             # 系统服务
cors/                # CORS
utils/               # 工具
web_src/             # 前端源码（React + TypeScript + Vite）
web_src_legacy/      # 旧前端（Vue 2，仅参考）
www/                 # 前端构建产物（Go 静态文件服务）
docs/                # 项目文档
```

## 构建

```bash
go build ./...       # 编译
go vet ./...         # 静态检查
```

## 测试

```bash
# 全部测试
go test ./models/... ./rtsp/... ./routers/... -v -count=1

# 单包测试
go test ./models/... -v -count=1    # models（miniredis mock）
go test ./rtsp/... -v -count=1      # rtsp（RTP 解析、认证）
go test ./routers/... -v -count=1   # routers（健康检查、限流）
```

测试不需要外部 Redis 实例，`models/` 使用 `miniredis` 进程内 mock。

## 前端开发

```bash
cd web_src
npm install
npx vite dev        # 开发服务器（HMR，代理到 Go :10008）
npx tsc --noEmit    # TypeScript 类型检查
npx vite build      # 构建到 www/
```

## 文档规范

见 `AGENTS.md` 和 `~/.kimi-code/docs/documentation-standard.md`。

- 新功能 → `docs/specs/` 写设计
- 架构决策 → `docs/decisions/` 写 ADR
- 测试完成 → `docs/test-reports/` 写报告
- 任务结束 → `docs/handovers/` 写交接五件套
