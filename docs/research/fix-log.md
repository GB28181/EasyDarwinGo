# 编译修复记录

**日期**: 2026-12-28  
**基线**: master @ `b6a0890`  
**环境**: Go 1.27.4, macOS arm64

## 修复总览

| 指标 | 值 |
|---|---|
| 修改文件 | 12 个（+1 新增） |
| 净减少行数 | 180 行（删除重复/死代码） |
| 修复前 | `go build ./...` 失败（10+ 错误） |
| 修复后 | `go build ./...` 通过，`go vet ./...` 通过 |

## 逐项修复

### 1. `rtsp/rtsp-server.go` — 重复定义 + 签名不匹配 + 旧代码

| 问题 | 修复 |
|---|---|
| `serverRemovePusherCommmand` 结构体+方法重复定义（L241-257） | 删除第二份副本 |
| `AddOnGetPusherHandle` 重复定义（L260 + L293） | 删除第二份副本 |
| `GetPusher` 重复定义（L267 + L301） | 删除第二份副本 |
| `Start()` 无参数，但 `main.go` 调用传 3 参数 | 签名改为 `Start(cert, key, streamSecret string)` |
| `Server` 结构体缺 `streamSecret` 字段（`NewSession` 引用） | 添加 `streamSecret string` 字段 |
| `serverAddPusherCommand.Do()` 缺闭合 `}` | 补上 |
| `TryAttachToPusher` 旧版残留（引用 `map[string]Player` + `RebindSession`） | 删除 |
| 未使用的 `players`, `playersLock`, `sync` 导入 | 清理 |

### 2. `record/log.go` — GBK 编码

文件含 GBK 编码的中文注释，且存在截断的多字节序列。用 Python 逐字节修复，恢复完整 UTF-8 中文注释。

### 3. `rtsp/rtsp-session.go` — GBK 编码 + 语法错误 + 重复定义

| 问题 | 修复 |
|---|---|
| GBK 编码 | `iconv -f GBK -t UTF-8` 转换 |
| `if time.Now().After(expTime)` 块缺 `}`（L415） | 补上 |
| `CheckAuth` 重复定义（引用不存在的 `models.User` + `db.SQLite`） | 删除旧版（`auth.go:101` 有当前版本） |
| `logger.Printf` × 2 — `logger` 未定义 | 替换为 `log.Debugf` |
| `session.Pusher.HasPlayer()` — 方法不存在于 `Pusher` 接口 | 简化为直接 `AddPlayer`（内部去重） |
| `session.Player.Pause()` × 2 — 方法不存在于 `Player` 接口 | 删除调用，PAUSE 标记 TODO |
| `utils.Conf()` — 函数不存在 | 替换为 `config.RTSP.DebugLogEnable` |

### 4. `record/disk_darwin.go` — 新增

macOS 缺少 `DiskUsage` 实现。参照 `disk_linux.go` 创建，使用 `syscall.Statfs`（Darwin 与 Linux 共享此 API）。

### 5. `rtsp/rtsp-client.go` — 重复定义 + 缺失引用

| 问题 | 修复 |
|---|---|
| `DigestAuth` 重复（`auth.go:29` 已有） | 删除此文件中的副本 |
| `checkAuth` 重复（`auth.go:67` 已有） | 删除此文件中的副本 |
| `client.logger` — 字段不存在于结构体，`utils.GetLogWriter()` 不存在 | 删除 logger 初始化，改用包级 logrus `log.Debugf` |
| `client.InBytes += int(...)` 类型不匹配 | `int` → `uint` |
| `log.Error`/`log.Info` 含格式化指令（vet 警告） | `Error` → `Errorf`，`Info` → `Infof` |
| `utils.Conf()` | 替换为 `config.RTSP.DebugLogEnable` |
| `client :=` → `client =`（命名返回值） | 修复赋值方式 |

### 6. `rtsp/pusher.go` — 接收者类型 + 死代码

| 问题 | 修复 |
|---|---|
| `CheckNoConnection` 接收者 `*Pusher`（指针到接口） | 改为 `*_Pusher` |
| `GetPlayerLen` 接收者 `*Pusher` + 字段名 `playersLock` | 改为 `*_Pusher` + `playersLocker` |
| L305-310 游离代码片段（`AddPlayer` 残片） | 删除 |
| `pusher.Logger()` 不存在 | 替换为 `log.Info` |
| `utils.Conf()` | 替换为 `config.RTSP.CheckNoConnectionInterval` |

### 7. `rtsp/config.go` — 补充缺失配置字段

添加 `CheckNoConnectionInterval` 和 `DebugLogEnable` 到 `ConfigRTSP`，替代不存在的 `utils.Conf()` 调用。

### 8. `rtsp/log.go` — GBK 编码

同 `record/log.go`，用 Python 修复截断的 UTF-8 序列。

### 9. `rtsp/player.go` — vet 警告

`log.Error` → `log.Errorf`（含 `%s` 格式化指令）。

### 10. `rtsp/udp-server.go` — vet 警告

`log.Errorf` 缺格式化指令，补 `%v`。

### 11. `main.go` — 配置引用

| 问题 | 修复 |
|---|---|
| `utils.Conf()` × 3 | 替换为 `config.TLS.Cert` / `config.TLS.Key` / `config.RTSP.StreamSecretKey` |
| `AddPusher(pusher)` 缺 `closeOld` 参数 | 添加 `true` |

### 12. `config.go` — 补充 TLS/RTSP 配置

添加 `ConfigTLS`（cert/key）和 `ConfigRTSP`（stream_secret_key）结构体。

### 13. `models/task_test.go` — 导入路径 + 字段名

| 问题 | 修复 |
|---|---|
| 导入 `rtsp/record`（不存在） | 改为 `models` |
| `record.Task` → `models.Task` | 更新 |
| `Path` 字段 → `PlayPath` | 与 Protobuf 定义对齐 |

## 验证

```
$ go build ./...   ✅ 通过
$ go vet ./...     ✅ 通过
$ go test ./models/... -v -count=1  ✅ 3/3 通过
```

## 已修复（第二轮）

- ~~`rtsp/auth.go:CheckAuth()` 恒返回 `user not exists`~~ → 新增 `rtsp/auth_provider.go`，`CheckAuth` 通过 `UserProvider` 接口查询用户
- ~~`routers/routers.go` `NeedLogin` 中间件未挂载到路由~~ → 路由分三组：公开/受保护 API/用户管理，NeedLogin 已挂载
- ~~`models/task_test.go` 需要 Redis~~ → `models/setup_test.go` 使用 `miniredis` 进程内 mock，测试通过
- ~~前端用户管理后端 API 未实现~~ → 新增 `models/user.go` + `routers/users.go`，全部端点已实现

## 未修复项

- 前端 `www/` 需重新构建以匹配新路由路径
- `rtsp/auth.go:CheckAuth()` 使用 Mock 用户（生产环境需替换 `UserProvider` 实现）
- `models/execute.go`、`models/block.go` 无测试覆盖
