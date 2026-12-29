# EasyDarwinGo 新手入门教程

> 从零开始，5 分钟跑起来。

## 什么是 EasyDarwinGo？

EasyDarwinGo 是一个开源的 **RTSP 流媒体服务器**。简单说：

- 你有一个摄像头或视频源（RTSP 协议）
- 你想让多个人同时观看
- EasyDarwinGo 帮你把一路流分发给很多人

它还能**录像**，以后可以**回放**。

## 零配置启动（最快方式）

### 方式 1：Docker（推荐）

```bash
docker-compose up -d
```

就这一条命令。然后：

- 管理界面：`https://localhost:10008`
- 默认账号：`admin` / `admin`
- RTSP 地址：`rtsp://localhost:8554`

### 方式 2：手动启动

**前提**：已安装 Go 和 Redis。

```bash
# 1. 编译
go build -o easydarwin .

# 2. 启动 Redis（如果没有）
redis-server --daemonize yes

# 3. 启动 EasyDarwinGo
./easydarwin
```

看到以下输出说明启动成功：

```
[EasyDarwin] rtsp server start --> rtsps://192.168.x.x:8554
[EasyDarwin] https server start --> https://192.168.x.x:10008
```

## 第一次使用

### 1. 登录管理界面

打开浏览器，访问 `https://localhost:10008`，输入 `admin` / `admin`。

> 注意：HTTPS 自签证书，浏览器会提示"不安全"，点击"继续访问"即可。

### 2. 添加一个流（拉流转推）

在"推流列表"页面，点击"拉流转推"，输入一个 RTSP 源地址：

```
rtsp://example.com/live/stream
```

点击确定。EasyDarwinGo 会从源地址拉流，然后你就可以通过以下地址观看：

```
rtsp://localhost:8554/live/stream
```

### 3. 用播放器观看

用 VLC、ffplay 等播放器打开：

```bash
ffplay rtsp://localhost:8554/live/stream
```

### 4. 启动录像

在"录像管理"页面，点击"启动录像"，输入任务 ID 和推流路径，点击启动。

录像文件保存在 `./data/` 目录下，7 天后自动清理。

### 5. 回放录像

通过以下 RTSP 地址回放：

```
rtsp://localhost:8554/vod/{taskID}/{executeID}/{startTime}/{vodID}
```

## 常用 API

| 操作 | 命令 |
|---|---|
| 健康检查 | `curl -k https://localhost:10008/healthz` |
| 登录 | `curl -k "https://localhost:10008/api/v1/login?username=admin&password=$(echo -n admin | md5)"` |
| 拉流转推 | `curl -k "https://localhost:10008/api/v1/stream/start?url=rtsp://source/live"` |
| 停止推流 | `curl -k "https://localhost:10008/api/v1/stream/stop?id=xxx"` |
| 启动录像 | `curl -k "https://localhost:10008/api/v1/record/start?id=task01&path=/live"` |
| 停止录像 | `curl -k "https://localhost:10008/api/v1/record/stop?id=task01"` |
| 系统指标 | `curl -k https://localhost:10008/metrics` |

## 常见问题

**Q: 启动失败，提示端口被占用？**
A: 检查 10008 和 8554 端口是否被其他程序占用。

**Q: 无法登录？**
A: 确认默认账号密码是 `admin` / `admin`。如果改过，用新密码。

**Q: 拉流失败？**
A: 检查源地址是否可达。RTSP 源必须是有效的 RTSP 地址。

**Q: 录像写入失败？**
A: 检查磁盘空间是否充足，以及 `storage_path` 目录是否存在。

**Q: 浏览器提示证书不安全？**
A: 这是自签证书，开发测试用。生产环境请配置正式证书。

## 下一步

- [部署指南](deployment-guide.md) — 生产环境部署
- [开发指南](development-guide.md) — 编译、测试、贡献代码
- [API 规范](api-spec.md) — 完整 API 文档
