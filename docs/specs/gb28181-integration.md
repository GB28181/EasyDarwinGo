# GB28181 对接方案

## 概述

EasyDarwinGo 与 GB28181.Solution 是互补关系：

- **GB28181.Solution**：SIP 信令、设备管理、GB28181 国标协议实现
- **EasyDarwinGo**：RTSP 流媒体转发、录像、回放

两者通过 **RTSP 协议**对接，无代码依赖。

## 对接架构

```
GB28181 设备/摄像头
    │
    ▼ SIP 信令
GB28181.Solution
    │
    ▼ RTSP 推流
EasyDarwinGo
    │
    ├── RTSP 播放（客户端拉流）
    ├── 录像存储（Block 文件）
    └── VOD 回放
```

## 对接方式

### 方式 1：GB28181.Solution 推流到 EasyDarwinGo

GB28181.Solution 收到设备流后，通过 RTSP 推送到 EasyDarwinGo：

```bash
# GB28181.Solution 侧配置（示例）
rtsp_server = "rtsp://localhost:8554/live/{deviceID}"
```

EasyDarwinGo 接收推流后，客户端通过 RTSP 拉流播放：
```bash
ffplay rtsp://localhost:8554/live/{deviceID}
```

### 方式 2：EasyDarwinGo 拉流转推

EasyDarwinGo 从 GB28181.Solution 拉流：

```bash
# EasyDarwinGo API 调用
curl "https://localhost:10008/api/v1/stream/start?url=rtsp://gb28181-server/live/{deviceID}&customPath=/live/{deviceID}"
```

## 配置示例

### GB28181.Solution 配置

```ini
[rtsp]
# EasyDarwinGo RTSP 服务地址
server = localhost:8554
# 推流路径模板
push_path = /live/{deviceID}
```

### EasyDarwinGo 配置

```ini
[rtsp]
port=8554
# 允许 GB28181.Solution 推流
authorization_enable=1
```

## 认证对接

GB28181.Solution 推流时需要携带认证信息（Digest Auth）：

```
rtsp://admin:admin@localhost:8554/live/{deviceID}
```

EasyDarwinGo 的 `RedisUserProvider` 会从 Redis 读取用户凭据进行验证。

## 部署建议

1. **同机部署**：GB28181.Solution 和 EasyDarwinGo 部署在同一台机器，通过 localhost 通信
2. **分离部署**：通过内网 IP 通信，确保网络可达
3. **认证**：生产环境必须开启 `authorization_enable=1` 并配置用户

## 参考

- GB28181.Solution 仓库：`/Users/admin/Documents/kimi-code/default/GB28181.Solution`
- EasyDarwinGo 仓库：`/Users/admin/Documents/kimi-code/default/EasyDarwinGo`
