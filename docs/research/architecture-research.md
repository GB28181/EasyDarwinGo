# EasyDarwinGo 架构研究

## 合同与基线

| 项目 | 值 |
|---|---|
| 仓库 | `github.com/EasyDarwin/EasyDarwin` (fork: GB28181/EasyDarwinGo) |
| 分支 | `master` |
| Commit | `b6a0890` |
| 日期 | 2026-12-28 |
| Dirty | 否 |
| 范围 | 全仓库 |
| 读者 | 架构师、集成方、流媒体工程师 |
| 版本声明 | v9.0 (routers/types.go:5) |

## 范围与覆盖矩阵

| 维度 | 涉及模块 | 状态 | 证据 | 边界、风险与未确认 |
|---|---|---|---|---|
| 产品能力 | routers/, web_src/ | 完整 | routers/streams.go, routers/record.go, web_src/store.js | 登录/用户管理仅有前端壳，后端 API 未实现 |
| 运行时与集成 | main.go, service/, rtsp/, config.go | 完整 | main.go, service/service.go, rtsp/rtsp-server.go | macOS 缺 disk_darwin.go；GBK 编码文件阻塞编译 |
| 数据与恢复 | models/, record/ | 完整 | models/db.go, models/task.go, models/stream.go, models/block.go, record/storage.go | Redis 单点，无持久化策略 |
| AI Capability | — | 不适用 | — | 无 AI 相关代码 |
| 安全控制 | rtsp/auth.go, routers/routers.go, cors/ | 完整 | rtsp/auth.go, routers/routers.go:89 | 认证系统未完成(CheckAuth 恒返错)；HTTPS 强制但 RTSP 认证可选 |

## 项目地图

### 技术栈

| 组件 | 技术 | 说明 |
|---|---|---|
| 语言 | Go 1.13 (实际用 1.27 编译) | go.mod 声明 1.13 |
| HTTP 框架 | Gin v1.3.0 | RESTful API + 静态文件服务 |
| RTSP 协议 | 自研 (rtsp/) | 完整 RTSP 服务端 + 客户端实现 |
| 存储 | Redis 6.x | Stream/Task/Block 持久化 |
| 序列化 | Protobuf | Stream/Task/Block/TaskExecute 消息 |
| 会话管理 | gorilla/sessions | Cookie-based session |
| 日志 | logrus + rotatelogs | 按日切割，7 天保留 |
| 系统信息 | gopsutil | CPU/内存监控 |
| 前端 | Vue 2 + Vuex + Vue Router + AdminLTE | SPA，Webpack 构建 |
| 服务管理 | 自研 service/ | 支持 Windows/Linux(systemd/upstart/SysV)/Darwin |

### 入口与装配

```
main.go:main()
  → config.go:init()           // 解析 easydarwin.ini
  → service.New(program)       // 系统服务封装
  → program.Start()
    → routers.Init()           // Gin 路由 + 中间件
    → program.StartRTSP()      // rtsp.Server.Start() 监听 TCP
    → program.StartHTTP()      // HTTPS 服务
    → go: RestartChan 监听     // 热重启
    → go: 拉流守护协程          // 10s 轮询 Redis，恢复拉流
    → go: 录像守护协程          // 10s 轮询 Redis，恢复录像
```

### 核心包

| 包 | 职责 | 关键文件 |
|---|---|---|
| `rtsp/` | RTSP 协议栈 | rtsp-server.go(监听), rtsp-session.go(会话), pusher.go(推流), player.go(播放), rtsp-client.go(拉流客户端), recorder.go(录像), voder.go(VOD回放), rtp-parser.go(RTP编解码), auth.go(认证), udp-server.go(UDP传输) |
| `routers/` | REST API + 静态文件 | routers.go(路由), streams.go(流管理), record.go(录像管理), sys.go(系统信息), stats.go(统计) |
| `models/` | 数据层 | db.go(Redis连接), stream.go(流配置), task.go(录像任务), execute.go(任务执行), block.go(录像块索引) |
| `record/` | 磁盘存储 | storage.go(块写入), block.go(块池), disk_linux.go/disk_windows.go(磁盘空间) |
| `sessions/` | 会话中间件 | sessions.go(gorilla-session 封装), gormstore.go, redistore.go |
| `service/` | 系统服务 | service.go(统一接口), service_systemd_linux.go, service_windows.go, service_darwin.go |
| `cors/` | CORS 中间件 | cors.go |
| `utils/` | 工具库 | network.go, http.go, time.go, spin_lock.go, hash.go |
| `tls/` | TLS 支持 | tls.go |
| `web_src/` | 前端源码 | Vue 2 SPA，AdminLTE 主题 |
| `www/` | 前端构建产物 | 打包后的 JS/CSS/HTML |

## 核心垂直链路

### 链路 1：拉流转推（Pull-to-Push）

**入口**: `GET /api/v1/stream/start?url=rtsp://...&customPath=/live`

```
HTTP Request
  → routers/streams.go:StreamStart()
    → rtsp.NewRTSPClient()          // 创建 RTSP 客户端
    → rtsp.NewClientPusher(client)  // 包装为 Pusher
    → client.Start(timeout)
      → client.requestStream()      // RTSP 信令交互
        → Request("OPTIONS")        // 能力探测
        → Request("DESCRIBE")       // 获取 SDP
        → RequestWithPath("SETUP")  // 建立传输通道（video/audio）
        → Request("PLAY")           // 开始拉流
      → go client.startStream()     // RTP 数据读取循环
        → connRW.ReadByte()         // 读取 RTP 包（0x24 标识）
        → 按 channel 分发 RTP_TYPE_VIDEO/AUDIO/CONTROL
        → for h := range RTPHandles // 触发回调
          → pusher.QueueRTP()       // 入队
    → rtsp.Server.AddPusher(pusher) // 注册到服务器
    → models.AddStream()            // 持久化到 Redis
```

**数据流**:

```
RTSP Source ──TCP/UDP──→ RTSPClient ──RTPPack──→ _Pusher.queue
                                                         │
                                                    _Pusher.Start()
                                                         │
                                               ┌─────────┴──────────┐
                                               │                    │
                                         gopCache (可选)        BroadcastRTP()
                                                                      │
                                                              ┌───────┼────────┐
                                                              │       │        │
                                                         Player1  Player2  _Recorder
                                                         (queue)  (queue)  (queue)
                                                              │       │        │
                                                         Session  Session  record.Storage
                                                         .SendRTP .SendRTP  .storeBlock()
```

### 链路 2：客户端推流（Push）

```
RTSP Client (e.g. FFmpeg, OBS)
  → rtsp.Server.Listener.Accept()    // TCP 连接
    → rtsp.NewSession()              // 创建会话
    → session.Start()                // RTSP 信令处理
      → ANNOUNCE                     // 声明推流
      → SETUP (video/audio)          // 建立通道
      → RECORD                       // 开始推流
    → rtsp.NewPusher(session)        // 创建 Pusher
    → server.AddPusher(pusher)       // 注册
    → 数据流同上 BroadcastRTP
```

### 链路 3：录像回放（VOD）

```
GET /api/v1/record/start?id=task01&path=/live
  → routers/record.go:StartRecord()
    → models.AddTask()               // 创建录像任务
    → rtsp.NewRecorder(task, pusher) // 创建录像器（实现 Player 接口）
      → models.ExecuteTask()         // 创建 TaskExecute
    → pusher.AddPlayer(recorder)     // 挂载到 Pusher

RTP 数据流:
  Pusher.BroadcastRTP() → recorder.QueueRTP()
    → recorder.handleRTPPacket()
      → pack.SerializeToRecord()     // 序列化到 block
      → block 满 → record.InsertBlock()
        → record.Storage.storeBlock() // 写入磁盘(directio)
        → models.AddBlockIndex()      // Redis 索引

回放:
  RTSP PLAY /vod/[taskID]/[executeID]/[startTime]/[vodID]
  → rtsp/voder.go:getVOD()
    → models.GetBlockByTime()        // 定位起始块
    → rtsp.NewVOD()                  // 创建 VOD Pusher
    → vod.Start()
      → go readBlockLoop()           // 逐块读取
      → go sendControlLoop()         // 按时间戳发送
      → go brocastLoop()             // 广播到播放器
```

## 维度、边界与关键方案

### 产品能力

| 能力 | 实现状态 | 证据 |
|---|---|---|
| RTSP 推流转发 | 完整 | rtsp/rtsp-server.go, rtsp/pusher.go |
| RTSP 拉流转推 | 完整 | routers/streams.go, rtsp/rtsp-client.go |
| 关键帧缓存(GOP Cache) | 完整 | rtsp/pusher.go:265-272, shouldSequenceStart() |
| 秒开画面 | 完整 | pusher.AddPlayer() 先发送 gopCache |
| 录像存储 | 完整 | rtsp/recorder.go, record/storage.go |
| 录像回放(VOD) | 完整 | rtsp/voder.go |
| RESTful API | 完整 | routers/routers.go |
| Web 管理界面 | 部分 | web_src/ 前端完整，但用户管理/登录后端未实现 |
| 分布式负载均衡 | 未实现 | 无集群相关代码 |
| 用户认证 | 未完成 | rtsp/auth.go:CheckAuth() 恒返回 "user not exists" |
| HTTPS | 完整 | main.go:59 ListenAndServeTLS |
| 系统监控 | 完整 | routers/sys.go (CPU/内存/推流/拉流计数) |
| API 文档 | 完整 | www/apidoc/ (apidoc 生成) |

### 运行时与集成

**进程模型**: 单进程多协程

```
主进程
├── HTTP Server (HTTPS, port 10008)
├── RTSP Server (TCP, port 8554)
│   ├── Session goroutine (per connection)
│   ├── Pusher goroutine (per stream)
│   └── Player goroutine (per player)
├── 拉流守护协程 (10s 轮询)
├── 录像守护协程 (10s 轮询)
├── 统计采集协程 (2s 间隔)
└── VOD goroutines (per VOD session: readBlock + sendControl + broadcast)
```

**并发设计**:
- Pusher 管理: `immutable.Map` + channel-based command pattern (rtsp-server.go:67-89)
- Player 管理: `immutable.Map` + SpinLock (rtsp/pusher.go:58-59)
- 数据传递: channel-based queue (`config.Player.SendQueueLength` = 512)
- 丢包策略: 队满即丢 (pusher.QueueRTP:248-251, player.QueueRTP:72-76)

**部署形态**:
- 支持系统服务安装 (systemd/upstart/SysV/Windows Service)
- 配置: `easydarwin.ini` (INI 格式)
- 前端: 静态文件嵌入 (`www/`)

**构建阻塞**:
- `record/log.go` GBK 编码 → `go build` 报错 `invalid UTF-8 encoding`
- `record/disk_linux.go` / `record/disk_windows.go` 文件名约束 → macOS 编译失败 `undefined: DiskUsage`
- `rtsp/rtsp-session.go` GBK 编码 → 读取工具报错
- `rtsp/rtsp-server.go:241-257` `serverRemovePusherCommmand` 重复定义 → 编译错误
- `rtsp/rtsp-server.go:192-206` `TryAttachToPusher` 引用旧版 `map[string]Player` 而非 `immutable.Map` → 类型不匹配
- `rtsp/rtsp-server.go:260-263` + `293-297` `AddOnGetPusherHandle` 重复定义
- `rtsp/rtsp-server.go:267-278` + `301-312` `GetPusher` 重复定义
- `rtsp/rtsp-server.go:109` `Start()` 方法签名与 `main.go:79` 调用不匹配（main 传入 3 参数，定义 0 参数）
- `rtsp/rtsp-client.go:97-100` 引用了未定义的 `os` 和 `utils.Debug`

### 数据与恢复

**存储架构**: Redis (唯一存储后端)

| 数据类型 | Redis 结构 | Key 模式 | 序列化 |
|---|---|---|---|
| Stream 配置 | Hash | `stream` → `{ID: protobuf}` | Protobuf |
| Record Task | Hash | `task` → `{ID: protobuf}` | Protobuf |
| TaskExecute | String + ZSet | `{taskID}:{executeID}:te`, `{taskID}:te` | Protobuf + Sorted Set |
| Block 索引 | String + ZSet | `{taskID}:{execID}:{blockID}:teb`, `{taskID}:{execID}:tebt` | Protobuf + Sorted Set |
| Block 数据 | 文件系统 | `{storage_path}/{taskID}/{execID}/{blockID bytes}` | 原始字节 |

**Block 文件格式**:
```
[4B block size][16B reserved][RTP packets...]
每个 RTP 包: [1B type][1B channel][2B length][RTP data]
```

**恢复机制**:
- 拉流恢复: 主循环每 10s 检查 Redis 中的 Stream 记录，重建 RTSPClient + Pusher (main.go:128-165)
- 录像恢复: 主循环每 10s 检查 Redis 中的 Task 记录，重建 Recorder (main.go:168-195)
- 无 Redis 持久化配置（RDB/AOF），重启后数据可能丢失

### 安全控制

| 控制 | 实现 | 风险 |
|---|---|---|
| HTTPS | 强制 TLS（cert/key 配置） | 默认配置引用外部证书路径 |
| RTSP 认证 | Digest Auth (rtsp/auth.go) | CheckAuth() 未完成，恒返回错误 |
| API 认证 | session-based (routers/routers.go:NeedLogin) | 登录 API 未注册，认证中间件未挂载到路由 |
| CORS | cors.Default() | 允许所有来源 |
| 密码存储 | 配置明文 (easydarwin.ini) | admin/admin 默认凭据 |
| stream_secret_key | 配置文件 | 用于 RTSP 流密钥验证 |

### 边界设计

| 边界 | 所有者 | 跨边界契约 | 允许路径 | 执行点 | 失败表现 |
|---|---|---|---|---|---|
| HTTP ↔ RTSP | routers ↔ rtsp | APIHandler.StreamStart() → rtsp.NewRTSPClient() | REST API 创建/停止流 | routers/streams.go | 400 Bad Request |
| RTSP Server ↔ Pusher | rtsp.Server ↔ rtsp.Pusher | AddPusher/RemovePusher/GetPusher | 推流注册/注销/查询 | rtsp/rtsp-server.go | immutable.Map 操作 |
| Pusher ↔ Player | rtsp.Pusher ↔ rtsp.Player | AddPlayer/RemovePlayer/QueueRTP | 播放器挂载/卸载/数据投递 | rtsp/pusher.go | 队满丢包 |
| Pusher ↔ Recorder | rtsp.Pusher ↔ rtsp._Recorder | AddPlayer(Recorder) | 录像挂载 | rtsp/recorder.go | block 写盘失败 |
| models ↔ Redis | models ↔ Redis | HSet/HGet/ZAdd/Set/Get | 数据持久化/查询 | models/db.go | ErrorDB |
| record ↔ 文件系统 | record.Storage ↔ OS | directio.OpenFile/Write | 块写入 | record/storage.go | 写入失败，block 丢弃 |

## 架构决策索引

| 决策 | 所属章节 | 价值与影响 | 源码位置 |
|---|---|---|---|
| 自研 RTSP 协议栈 | 运行时 | 完全控制协议行为，但维护成本高 | rtsp/ 全部 |
| immutable.Map 管理 Pusher/Player | 运行时 | 读多写少场景优化，避免读写锁竞争 | rtsp/rtsp-server.go:27 |
| channel-based command pattern | 运行时 | Pusher 操作串行化，避免数据竞争 | rtsp/rtsp-server.go:67-89 |
| GOP Cache 加速首帧 | 产品能力 | 新播放器立即获得关键帧，实现秒开 | rtsp/pusher.go:265-272 |
| Redis 统一存储 | 数据 | 简化部署，但单点风险 | models/db.go |
| Block 文件 + Redis 索引 | 数据 | 大块顺序写(directio)，索引快速查询 | record/storage.go, models/block.go |
| 守护协程自动恢复 | 运行时 | 崩溃后自动恢复拉流和录像 | main.go:128-195 |
| 前端 SPA 内嵌 | 运行时 | 单二进制部署 | routers/routers.go:108 |

## 验证记录

| 验证项 | 命令 | 结果 | 说明 |
|---|---|---|---|
| 编译 (全量) | `go build ./...` | **失败** | record/log.go GBK 编码 + record/storage.go 缺 darwin DiskUsage + rtsp/rtsp-server.go 重复定义 |
| 编译 (可编译包) | `go build ./models/... ./utils/... ./cors/... ./sessions/... ./tls/... ./service/...` | **通过** | 6 个包编译成功 |
| 测试 | `go test ./models/... ./utils/...` | **失败** | models/task_test.go 导入 `rtsp/record` 路径不存在；utils 无测试文件 |
| go vet | `go vet ./rtsp/...` | **失败** | 同编译错误 |

## 代码质量问题

### 编译阻塞（必须修复才能构建）

1. **rtsp/rtsp-server.go:241-257** — `serverRemovePusherCommmand` 结构体和方法重复定义
2. **rtsp/rtsp-server.go:260-263, 293-297** — `AddOnGetPusherHandle` 重复定义
3. **rtsp/rtsp-server.go:267-278, 301-312** — `GetPusher` 重复定义
4. **rtsp/rtsp-server.go:109** — `Start()` 无参数，但 `main.go:79` 调用 `Start(cert, key, streamSecret)` 传入 3 个参数
5. **rtsp/rtsp-server.go:192-206** — `TryAttachToPusher` 使用旧版 `map[string]Player` 和 `RebindSession`，与当前 `immutable.Map` 实现不兼容
6. **record/log.go** — GBK 编码文件
7. **rtsp/rtsp-session.go** — GBK 编码文件
8. **record/storage.go:46** — macOS 无 `DiskUsage` 实现（缺 `disk_darwin.go`）
9. **rtsp/rtsp-client.go:97-100** — 引用未导入的 `os` 包和 `utils.Debug`

### 设计问题

10. **rtsp/auth.go:CheckAuth()** — 函数末尾恒返回 `user not exists`，认证系统未完成
11. **routers/routers.go** — `NeedLogin` 中间件定义但未挂载到任何路由
12. **rtsp/rtsp-client.go:142-177** — `checkAuth` 与 `rtsp/auth.go:67-99` 的 `checkAuth` 功能重复但实现不同
13. **models/task_test.go** — 导入路径 `rtsp/record` 不存在，测试未更新到重构后的包结构

### 未完成的 TODO

| 位置 | TODO 内容 |
|---|---|
| main.go:114 | 日志设置 |
| main.go:119-120 | 重载配置 |
| rtsp/rtsp-server.go:100 | 停止所有 pusher |
| rtsp/rtsp-server.go:261 | 状态变化处理 |
| rtsp/auth.go:150 | 查询用户 |
| rtsp/recorder.go | 无（完整实现） |
| rtsp/voder.go:72 | Session 停止时停止 VOD |
| rtsp/voder.go:229 | 容错处理 |
| routers/streams.go:131 | 防止 ID 重启 |

## 未确认事项、阻塞与下一步

### 阻塞

- **macOS 无法编译**：`record/log.go` GBK 编码 + 缺 `disk_darwin.go` + `rtsp/rtsp-server.go` 多处语法错误
- **测试无法运行**：`models/task_test.go` 导入路径错误
- **无法验证运行时行为**：编译阻塞导致无法启动服务

### 与 GB28181.Solution 的关系

EasyDarwinGo 是独立的 RTSP 流媒体服务器，GB28181.Solution 是 GB28181 国标协议实现。两者可配合使用：
- GB28181.Solution 负责 SIP 信令、设备管理、国标协议
- EasyDarwinGo 负责 RTSP 流媒体转发、录像、回放
- 当前仓库间无代码依赖，通过 RTSP 协议对接

### 下一步建议

1. 修复编译错误（去重、GBK→UTF-8、补 darwin 磁盘接口）
2. 修复测试导入路径
3. 完成用户认证系统
4. 挂载登录中间件到 API 路由
