# Go-QQ API 文档

## 基础信息

- **基础URL**: `http://localhost:8080/api`
- **WebSocket URL**: `ws://localhost:8080/ws`
- **认证方式**: Bearer Token (JWT)

## 认证

### 用户注册

**POST** `/register`

**请求体:**
```json
{
  "username": "testuser",
  "password": "password123",
  "nickname": "测试用户"
}
```

**响应:**
```json
{
  "code": 201,
  "message": "注册成功",
  "data": {
    "id": "user123",
    "username": "testuser",
    "nickname": "测试用户",
    "avatar": "",
    "status": "offline",
    "create_at": "2023-01-01T00:00:00Z",
    "update_at": "2023-01-01T00:00:00Z"
  }
}
```

### 用户登录

**POST** `/login`

**请求体:**
```json
{
  "username": "testuser",
  "password": "password123"
}
```

**响应:**
```json
{
  "code": 200,
  "message": "登录成功",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": "user123",
      "username": "testuser",
      "nickname": "测试用户",
      "avatar": "",
      "status": "online"
    },
    "expire_at": 1672531200
  }
}
```

## 用户管理

### 获取用户资料

**GET** `/profile`

**请求头:**
```
Authorization: Bearer <token>
```

**响应:**
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "id": "user123",
    "username": "testuser",
    "nickname": "测试用户",
    "avatar": "",
    "status": "online"
  }
}
```

### 获取在线用户列表

**GET** `/users/online`

**请求头:**
```
Authorization: Bearer <token>
```

**响应:**
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "users": [
      {
        "id": "user123",
        "username": "testuser",
        "nickname": "测试用户",
        "status": "online"
      }
    ],
    "count": 1
  }
}
```

## 消息管理

### 发送消息

**POST** `/messages`

**请求头:**
```
Authorization: Bearer <token>
```

**请求体:**
```json
{
  "to_user_id": "user456",
  "content": "Hello, World!",
  "type": "text"
}
```

**响应:**
```json
{
  "code": 201,
  "message": "消息发送成功",
  "data": {
    "id": "msg123",
    "from_user_id": "user123",
    "to_user_id": "user456",
    "content": "Hello, World!",
    "type": "text",
    "status": "sent",
    "create_at": "2023-01-01T00:00:00Z"
  }
}
```

### 获取消息历史

**GET** `/messages/history?other_user_id=user456&limit=20&offset=0`

**请求头:**
```
Authorization: Bearer <token>
```

**参数:**
- `other_user_id`: 对方用户ID (必需)
- `limit`: 限制条数 (可选，默认20，最大100)
- `offset`: 偏移量 (可选，默认0)

**响应:**
```json
{
  "code": 200,
  "message": "获取成功",
  "data": [
    {
      "id": "msg123",
      "from_user_id": "user123",
      "to_user_id": "user456",
      "content": "Hello, World!",
      "type": "text",
      "status": "sent",
      "create_at": "2023-01-01T00:00:00Z"
    }
  ]
}
```

## WebSocket

### 连接

**WebSocket** `/ws`

**请求头:**
```
Authorization: Bearer <token>
```

### 消息格式

#### 接收消息
```json
{
  "type": "message",
  "data": {
    "id": "msg123",
    "from_user_id": "user456",
    "to_user_id": "user123",
    "content": "Hello!",
    "type": "text",
    "status": "sent",
    "create_at": "2023-01-01T00:00:00Z"
  }
}
```

#### 系统通知
```json
{
  "type": "notification",
  "data": {
    "type": "connected",
    "message": "连接成功"
  }
}
```

## 错误响应

所有错误响应都遵循以下格式：

```json
{
  "code": 400,
  "message": "错误信息"
}
```

### 常见错误码

- `400` - 请求参数错误
- `401` - 未授权或令牌无效
- `404` - 资源不存在
- `405` - 方法不允许
- `500` - 服务器内部错误

## 状态码说明

- `200` - 请求成功
- `201` - 创建成功
- `400` - 请求错误
- `401` - 未授权
- `404` - 未找到
- `405` - 方法不允许
- `500` - 服务器错误