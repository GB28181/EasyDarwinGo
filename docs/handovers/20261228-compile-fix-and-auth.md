# 交接文档 — 编译修复 + 认证/用户管理实现

**日期**: 2026-12-28  
**执行者**: Kimi Code Agent

## 实现

### 任务目标

修复 EasyDarwinGo 编译阻塞问题，实现 Mock 认证、用户管理 API 和测试基础设施。

### 实际完成内容

**编译修复（13 项）**：
- `rtsp/rtsp-server.go` — 去除 3 组重复定义，修复 Start() 签名，添加 streamSecret 字段，删除旧版残留代码
- `record/log.go` / `rtsp/log.go` — GBK→UTF-8 编码修复
- `rtsp/rtsp-session.go` — GBK 转换、补缺失括号、删除重复 CheckAuth、修复未定义引用
- `rtsp/rtsp-client.go` — 删除重复 DigestAuth/checkAuth、修复类型不匹配、替换不存在的 utils.Conf
- `rtsp/pusher.go` — 修复接收者类型、删除游离代码片段、替换不存在的 utils.Conf
- `rtsp/config.go` — 补充 CheckNoConnectionInterval / DebugLogEnable 字段
- `rtsp/player.go` / `rtsp/udp-server.go` — 修复 vet 格式化警告
- `main.go` — 替换 utils.Conf 为包内 config、修复 AddPusher 参数
- `config.go` — 补充 TLS/RTSP 配置结构体
- `record/disk_darwin.go` — 新增 macOS DiskUsage 实现

**新增功能（4 项）**：
- `rtsp/auth_provider.go` — UserProvider 接口 + MockUserProvider
- `routers/routers.go` — 路由重写：Cookie Session + NeedLogin + 三组路由
- `models/user.go` — User 模型 + Redis CRUD
- `routers/users.go` — 用户管理 10 个 API 端点

**测试基础设施**：
- `models/setup_test.go` — miniredis TestMain
- `models/task_test.go` — 修复导入路径和字段名
- `models/user_test.go` — User CRUD + Stream CRUD 测试
- `models/config.go` — 容忍缺失配置文件

### 修改文件

修改 17 个已有文件，新增 7 个文件，净删除约 180 行（重复代码清理）。

### 当前状态

**本机已修改，未提交。**

### 明确未包含

- 前端 `www/` 未重新构建
- 生产环境 `UserProvider` 未实现（当前为 Mock）
- `models/execute.go`、`models/block.go` 无测试覆盖
- `routers/`、`rtsp/`、`record/` 包无测试覆盖

## 决策

### 采用的方案

| 决策 | ADR | 方案 |
|---|---|---|
| RTSP 认证 | `decisions/001-mock-user-provider.md` | UserProvider 接口 + Mock 实现 |
| HTTP 会话 | `decisions/002-cookie-session.md` | gorilla CookieStore（非 Redis） |
| 测试 Mock | `decisions/003-miniredis-testing.md` | miniredis 进程内 mock |

### 仍需人作出的决定

- 生产环境 `UserProvider` 实现方案（Redis/SQLite/外部认证服务）
- 是否需要启用 RTSP `authorization_enable=1`
- 前端 `www/` 重新构建时机

## 测试

### 已执行的命令

```bash
go build ./...              # 通过
go vet ./...                # 通过
go test ./models/... -v -count=1   # 3/3 通过
```

### 执行环境

Go 1.27.4, macOS arm64, 2026-12-28

### 实际结果

```
=== RUN   TestTaskCURD    --- PASS
=== RUN   TestUserCRUD    --- PASS
=== RUN   TestStreamCRUD  --- PASS
PASS
ok  github.com/EasyDarwin/EasyDarwin/models  1.618s
```

### 未执行的测试及原因

| 范围 | 原因 |
|---|---|
| `rtsp/` 包测试 | 需要构造 RTSP 会话和 RTP 数据，后续补充 |
| `routers/` 包测试 | 需要 HTTP 测试框架 + session mock |
| `record/` 包测试 | 需要临时目录 + 文件系统 |
| 端到端测试 | 需要运行中的 RTSP 源和播放器 |

### 已核实范围

- 全量编译通过（macOS arm64）
- go vet 无警告
- models 包 CRUD 操作正确性

### 尚未核实范围

- 运行时行为（推流/拉流/录像/回放）
- HTTP API 端到端调用
- 前端页面功能

## 遗留

### 已知问题

- `www/` 前端产物需 webpack 重新构建以匹配新路由
- `rtsp/auth.go:CheckAuth()` 使用 Mock 用户，生产环境需替换

### 技术债

- `rtsp/rtsp-session.go` PAUSE 方法标记 TODO，未实现
- `models/execute.go`、`models/block.go` 无测试
- `main.go:114` 日志设置 TODO
- `main.go:119-120` 配置重载 TODO

### 未验证的假设

- `CheckAuth` 的 Digest 认证流程是否正确（未实际测试 RTSP 客户端连接）
- Cookie Session 在 HTTPS 下是否正常工作
- 用户管理 API 与前端交互是否正确

## 交接

### 下一位接手者需要先阅读的文档

1. `AGENTS.md` — 项目协作协议
2. `docs/architecture.md` — 架构文档
3. `docs/current-state.md` — 当前状态
4. `docs/research/fix-log.md` — 修复详细记录
5. `decisions/` — 3 个 ADR

### 当前项目状态

本机已修改，未提交。

### 唯一下一步

提交代码到本地分支。

### 下一步执行者

人或 Agent

### 执行前需要的人工确认

- `git commit` 提交信息确认
- 是否创建 `fix/compile-and-auth` 分支

### 验收方式

```bash
go build ./... && go vet ./... && go test ./models/... -v -count=1
```

### 回滚方式

```bash
git checkout -- .
```
