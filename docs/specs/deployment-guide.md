# EasyDarwinGo 部署指南

## 环境要求

| 依赖 | 版本 | 用途 |
|---|---|---|
| Go | 1.13+（推荐 1.21+） | 编译 |
| Redis | 5.0+ | 数据存储 |
| Node.js | 20.19+（可选） | 前端构建（仅开发时需要） |

## 快速启动（Docker）

```bash
docker-compose up -d
```

服务端口：
- HTTP API + Web 管理界面：`https://localhost:10008`
- RTSP：`rtsp://localhost:8554`
- 健康检查：`http://localhost:10008/healthz`

默认登录：`admin / admin`（生产环境请立即修改密码）。

## 手动部署

### 1. 编译

```bash
go build -o easydarwin .
```

### 2. 配置

复制并编辑 `easydarwin.ini`：

```ini
[http]
port=10008
default_username=admin
default_password=admin
session_secret=CHANGE_ME_TO_RANDOM_STRING

[redis]
host=127.0.0.1:6379
db=0

[rtsp]
port=8554
network_buffer=262144
timeout=28800
gop_cache_enable=1
close_old=0
authorization_enable=0

[tls]
enable=true
cert=/path/to/cert.pem
key=/path/to/key.pem
```

**生产环境必须修改**：
- `session_secret` — 设为随机字符串
- `default_password` — 修改默认密码
- `authorization_enable=1` — 启用 RTSP 认证（推荐）

### 3. 启动

```bash
# 前台运行
./easydarwin

# 安装为系统服务（Linux）
./easydarwin install
./easydarwin start

# 查看状态
./easydarwin status
```

### 4. 前端构建（可选，开发时）

```bash
cd web_src
npm install
npx vite build   # 输出到 www/
```

## Docker 部署

### 构建镜像

```bash
docker build -t easydarwin .
```

### 运行

```bash
docker run -d \
  -p 10008:10008 \
  -p 8554:8554 \
  -v easydarwin-data:/data \
  --name easydarwin \
  easydarwin
```

### docker-compose

```yaml
version: "3.8"
services:
  easydarwin:
    build: .
    ports:
      - "10008:10008"
      - "8554:8554"
    volumes:
      - easydarwin-data:/data
    depends_on:
      - redis
    restart: unless-stopped
  redis:
    image: redis:7-alpine
    volumes:
      - redis-data:/data
    restart: unless-stopped

volumes:
  easydarwin-data:
  redis-data:
```

## 健康检查

```
GET /healthz → {"status": "ok"}
```

适用于 K8s liveness/readiness probe 或负载均衡器健康检查。

## 故障排查

| 问题 | 排查 |
|---|---|
| 启动失败 `port in use` | 检查 10008/8554 端口是否被占用 |
| 无法登录 | 确认默认凭据；检查 Cookie 是否被浏览器接受 |
| 拉流失败 | 检查源地址是否可达；查看 `./log/rtsp.log` |
| 录像写入失败 | 检查磁盘空间；确认 `storage_path` 目录存在 |
| Redis 连接失败 | 服务会继续运行但无法持久化；检查 Redis 地址和端口 |

日志位置：`./log/`（http.log、rtsp.log、models.log、record.log）
