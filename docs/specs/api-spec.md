# EasyDarwinGo API 规范

**版本**: v9.0  
**基线**: master @ `b6a0890` + 修复分支  
**日期**: 2026-12-28

## 概述

EasyDarwinGo 提供两组 HTTP 接口：
- **管理 API** (`/api/v1/...`) — 流管理、录像、系统监控、认证
- **用户管理 API** (`/user/...`) — 用户 CRUD、密码管理

所有接口使用 `GET` 方法（历史设计），参数通过 Query String 传递。响应格式为 JSON。

## 认证

### 认证方式

| 层级 | 机制 | 说明 |
|---|---|---|
| HTTP API | Cookie Session | `NeedLogin` 中间件校验 `uid` |
| RTSP 推流/拉流 | Digest Auth (RFC 2617) | `CheckAuth()` 校验 `UserProvider` 接口 |

### 公开路由（无需认证）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/v1/defaultlogininfo` | 获取默认用户名/密码 |
| GET | `/api/v1/login` | 用户登录 |
| GET | `/api/v1/logout` | 用户登出 |

### 受保护路由（NeedLogin）

以下路由需要在 Session 中有有效 `uid`：

| 分组 | 路径前缀 | 说明 |
|---|---|---|
| 系统 | `/api/v1/userinfo`, `/serverinfo`, `/restart` | 用户信息、服务器状态、重启 |
| 流管理 | `/api/v1/pushers`, `/players`, `/stream/*` | 推流/拉流列表、拉流转推 |
| 录像 | `/api/v1/record/*` | 录像启动/查询 |
| 用户管理 | `/user/*` | 用户 CRUD |

## API 端点

### 认证

#### `GET /api/v1/login`

用户登录。

**参数**:

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| username | string | 是 | 用户名 |
| password | string | 是 | MD5(原始密码) 的 hex 编码 |

**响应** (200):
```json
{"id": "admin", "name": "admin"}
```

**错误** (401): 用户名或密码错误。

#### `GET /api/v1/logout`

用户登出。清除 Session。

#### `GET /api/v1/defaultlogininfo`

获取系统默认登录凭据。

**响应** (200):
```json
{"username": "admin", "password": "admin"}
```

#### `GET /api/v1/userinfo`

获取当前登录用户信息。需认证。

**响应** (200):
```json
{"id": "admin", "name": "admin"}
```

### 流管理

#### `GET /api/v1/stream/start`

启动拉流转推。

**参数**:

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| url | string | 是 | RTSP 源地址 |
| customPath | string | 否 | 转推 PATH（默认取源 URL path） |
| transType | string | 否 | `TCP`（默认）或 `UDP` |
| idleTimeout | int64 | 否 | 拉流超时（秒） |
| heartbeatInterval | int64 | 否 | 心跳间隔（毫秒） |

**响应** (200): 返回拉流 ID（字符串）。

#### `GET /api/v1/stream/stop`

停止推流。

**参数**: `id` — 拉流 ID。

#### `GET /api/v1/pushers`

获取推流列表。支持分页参数 `start`, `limit`, `sort`, `order`, `q`。

**响应** (200):
```json
{
  "total": 1,
  "rows": [{
    "id": "xxx",
    "url": "rtsp://host:8554/live",
    "path": "/live",
    "source": "rtsp://source/live",
    "transType": "TCP",
    "inBytes": 12345,
    "outBytes": 67890,
    "startAt": "2026-12-28 10:00:00",
    "onlines": 2
  }]
}
```

#### `GET /api/v1/players`

获取拉流列表。支持分页参数。

### 录像

#### `GET /api/v1/record/start`

启动录像。

**参数**:

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| id | string | 是 | 录像任务 ID |
| path | string | 是 | 推流 PATH |

**响应** (200):
```json
{"code": 0, "msg": "OK"}
```

#### `GET /api/v1/record`

查询录像任务列表。

**响应** (200):
```json
{"code": 0, "msg": "OK", "data": [...]}
```

### 系统

#### `GET /api/v1/serverinfo`

获取服务器运行信息。

**响应** (200):
```json
{
  "Hardware": "ARM64",
  "RunningTime": "1h2m3s",
  "StartUpTime": "2026-12-28 10:00:00",
  "Server": "EasyDarwin/...,v9.0 (Platform/Darwin;)",
  "memData": [...],
  "cpuData": [...],
  "pusherData": [...],
  "playerData": [...]
}
```

#### `GET /api/v1/restart`

重启 HTTP 和 RTSP 服务。

### 用户管理

以下端点均需要认证（NeedLogin）。

#### `GET /user/list`

获取用户列表。

**响应** (200):
```json
{"total": 1, "rows": [{"id": "admin", "name": "admin"}]}
```

#### `GET /user/save`

创建或更新用户。

**参数**:

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| id | string | 否 | 用户 ID（空=新建） |
| name | string | 是 | 用户名 |

新建用户使用默认密码。

#### `GET /user/remove`

删除用户。`admin` 不可删除。

**参数**: `id` — 用户 ID。

#### `GET /user/resetPwd`

重置用户密码为默认密码。

**参数**: `id` — 用户 ID。

#### `GET /user/defaultPwd`

获取默认密码。

**响应** (200): `"admin"`

#### `GET /user/modify-password`

修改当前用户密码。

**参数**:

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| oldPassword | string | 是 | MD5(旧密码) |
| newPassword | string | 是 | MD5(新密码) |

修改成功后需要重新登录。

## RTSP 认证

### UserProvider 接口

```go
type UserProvider interface {
    GetPassword(username string) (string, error)
}
```

`CheckAuth()` 通过包级 `authProvider` 查询用户密码，默认使用 `MockUserProvider`（内存存储，含 `admin/admin`）。

替换为生产实现：
```go
rtsp.SetUserProvider(myProvider)
```

### Mock 说明

`MockUserProvider` 是内存用户存储，默认包含 `admin/admin`。用于开发和测试。生产环境应替换为数据库后端实现。

## 错误处理

所有接口遵循统一错误模式：
- 参数验证失败 → 400 Bad Request
- 认证失败 → 401 Unauthorized
- 资源不存在 → 404 Not Found
- 服务器内部错误 → 500 Internal Server Error
