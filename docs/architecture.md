# EasyDarwinGo 架构文档

**基线**: master @ `b6a0890` + 修复分支  
**日期**: 2026-12-28

## 系统架构

```
┌─────────────────────────────────────────────────────────────┐
│                      main.go (单进程)                        │
│                                                             │
│  ┌───────────────┐  ┌──────────────────┐  ┌──────────────┐  │
│  │  HTTP Server  │  │  RTSP Server     │  │ 守护协程     │  │
│  │  (Gin + TLS)  │  │  (TCP/UDP)       │  │              │  │
│  │  :10008       │  │  :8554           │  │ 拉流恢复 10s │  │
│  │               │  │                  │  │ 录像恢复 10s │  │
│  │ ┌───────────┐ │  │ ┌──────────────┐ │  │ 统计采集 2s  │  │
│  │ │Session    │ │  │ │Session       │ │  │              │  │
│  │ │Middleware │ │  │ │Handler       │ │  │              │  │
│  │ │(Cookie)   │ │  │ │              │ │  │              │  │
│  │ ├───────────┤ │  │ ├──────────────┤ │  │              │  │
│  │ │NeedLogin  │ │  │ │Pusher Loop   │ │  │              │  │
│  │ │Middleware │ │  │ │(immutable)   │ │  │              │  │
│  │ ├───────────┤ │  │ ├──────────────┤ │  │              │  │
│  │ │API Handler│ │  │ │VOD Loop      │ │  │              │  │
│  │ │           │ │  │ │(3 goroutines)│ │  │              │  │
│  │ └───────────┘ │  │ └──────────────┘ │  │              │  │
│  └───────┬───────┘  └────────┬─────────┘  └──────┬───────┘  │
│          │                   │                    │          │
│          └───────────────────┼────────────────────┘          │
│                              │                               │
│                    ┌─────────┴──────────┐                    │
│                    │                    │                    │
│              ┌─────┴─────┐       ┌──────┴──────┐             │
│              │  Pusher   │──────→│   Player    │──→ Client   │
│              │           │       │  /Recorder  │              │
│              │ GOP Cache │       └─────────────┘             │
│              └─────┬─────┘                                   │
│                    │                                         │
│              ┌─────┴─────┐     ┌──────────────┐              │
│              │  Redis    │     │ 文件系统      │              │
│              │ (数据层)   │     │ (Block 存储)  │              │
│              └───────────┘     └──────────────┘              │
└─────────────────────────────────────────────────────────────┘
```

## 模块依赖

```
main.go
  ├── config.go          (主配置: HTTP/Service/TLS/RTSP)
  ├── routers/
  │     ├── routers.go    (路由注册 + 中间件 + session)
  │     ├── users.go      (用户管理 API)
  │     ├── streams.go    (流管理 API)
  │     ├── record.go     (录像 API)
  │     ├── sys.go        (系统信息 API)
  │     ├── stats.go      (统计 API)
  │     ├── config.go     (路由配置)
  │     └── request_response.go (分页工具)
  ├── rtsp/
  │     ├── rtsp-server.go  (RTSP 服务器)
  │     ├── rtsp-session.go (会话处理)
  │     ├── rtsp-client.go  (拉流客户端)
  │     ├── pusher.go       (推流器)
  │     ├── pusher_default.go (默认推流器基类)
  │     ├── player.go       (播放器)
  │     ├── recorder.go     (录像器)
  │     ├── voder.go        (VOD 回放)
  │     ├── auth.go         (Digest/Basic 认证)
  │     ├── auth_provider.go (用户凭证接口 + Mock)
  │     ├── config.go       (RTSP 配置)
  │     ├── rtp-parser.go   (RTP 编解码)
  │     ├── udp-server.go   (UDP 传输)
  │     └── sdp-parser.go   (SDP 解析)
  ├── models/
  │     ├── db.go          (Redis 连接)
  │     ├── stream.go      (流配置 CRUD)
  │     ├── task.go        (录像任务 CRUD)
  │     ├── execute.go     (任务执行 CRUD)
  │     ├── block.go       (录像块索引 CRUD)
  │     ├── user.go        (用户 CRUD)
  │     └── config.go      (模型配置)
  ├── record/
  │     ├── storage.go     (块存储写入)
  │     ├── block.go       (块池管理)
  │     └── disk_*.go      (磁盘空间查询)
  ├── sessions/
  │     ├── sessions.go    (会话中间件)
  │     ├── redistore.go   (Redis 会话存储)
  │     └── gormstore.go   (GORM 会话存储)
  ├── service/             (系统服务封装)
  ├── cors/                (CORS 中间件)
  ├── utils/               (工具库)
  └── tls/                 (TLS 支持)
```

## 核心抽象

### Pusher（推流器）

推流器是媒体数据的分发中心。三种实现：

| 实现 | 来源 | 用途 |
|---|---|---|
| `_Pusher` (Session) | 客户端 RTSP 推流 | FFmpeg/OBS 推流到服务器 |
| `_Pusher` (RTSPClient) | 主动拉流 | 从远程 RTSP 源拉流转推 |
| `VOD` | 录像文件 | 录像回放 |

所有 Pusher 实现 `Pusher` 接口，管理一组 Player。

### Player（播放器）

播放器是媒体数据的消费者。两种实现：

| 实现 | 输出 | 用途 |
|---|---|---|
| `_Player` | RTSP Session | 客户端拉流播放 |
| `_Recorder` | 磁盘 Block | 录像存储 |

### Session（会话）

Session 管理一个 RTSP TCP 连接的完整生命周期：
1. TCP Accept → 创建 Session
2. RTSP 信令处理（OPTIONS/DESCRIBE/SETUP/PLAY/RECORD/TEARDOWN）
3. 创建 Pusher 或 Player
4. RTP 数据收发

### UserProvider（用户凭证提供者）

```go
type UserProvider interface {
    GetPassword(username string) (string, error)
}
```

- 默认实现：`MockUserProvider`（内存存储，admin/admin）
- 生产替换：`rtsp.SetUserProvider(provider)`

## 数据流

### 拉流转推

```
RTSP Source ──→ RTSPClient ──→ Pusher.QueueRTP ──→ Pusher.BroadcastRTP
                                                          │
                                                    ┌─────┴──────┐
                                                    │            │
                                                 Player1      Player2
                                                    │            │
                                                 Session      Session
                                                 .SendRTP     .SendRTP
```

### 录像

```
Pusher.BroadcastRTP ──→ Recorder.QueueRTP ──→ handleRTPPacket
                                                    │
                                              ┌─────┴──────┐
                                              │            │
                                         Block 未满      Block 已满
                                         继续追加      InsertBlock
                                                          │
                                                    Storage.storeBlock
                                                          │
                                                    ┌─────┴──────┐
                                                    │            │
                                                   磁盘        Redis 索引
```

## 认证架构

### HTTP API 认证

```
Request ──→ Session Middleware ──→ NeedLogin ──→ Handler
                │                      │
           Cookie 解析              uid 检查
           (gorilla)                无 uid → 401
```

### RTSP 认证

```
RTSP Request ──→ CheckAuth ──→ UserProvider.GetPassword
                     │                  │
                Digest 校验         MockUserProvider (内存)
                nonce 比对          或自定义实现
                MD5 计算
```

## 存储架构

| 数据 | 存储 | 格式 | 说明 |
|---|---|---|---|
| Stream 配置 | Redis Hash | Protobuf | 拉流配置，重启后自动恢复 |
| Record Task | Redis Hash | Protobuf | 录像任务配置 |
| TaskExecute | Redis String + ZSet | Protobuf | 每次录像执行记录 |
| Block 索引 | Redis String + ZSet | Protobuf | 录像块元数据 |
| Block 数据 | 文件系统 | 原始字节 | directio 对齐写入 |
| User | Redis String | JSON | 用户凭据 |
| Session | Cookie | gorilla 加密 | HTTP 会话 |

## 并发模型

| 组件 | 并发策略 | 说明 |
|---|---|---|
| Pusher 注册表 | `immutable.Map` + channel command | 写操作串行化，读操作无锁 |
| Player 列表 | `immutable.Map` + SpinLock | 读写锁分离 |
| RTP 队列 | buffered channel (512) | 队满丢弃 |
| Block 写入 | buffered channel + 单消费者 | 顺序写盘 |
| 统计采集 | 2s ticker + 滑动窗口 (30 点) | 60s 数据窗口 |
| 拉流恢复 | 10s 轮询 Redis | 幂等重建 |
| 录像恢复 | 10s 轮询 Redis | 幂等重建 |

## 核心垂直链路

### 链路 1：拉流转推（Pull-to-Push）

入口: `GET /api/v1/stream/start?url=rtsp://...&customPath=/live`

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
