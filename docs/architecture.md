# Go-QQ 架构设计文档

## 1. 项目概述

Go-QQ 是一个使用 Go 语言开发的简单聊天软件，类似微信的基础聊天功能。项目采用现代化的微服务架构设计，遵循 Go 语言最佳实践。

## 2. 技术栈

- **语言**: Go 1.21+
- **Web 框架**: 原生 net/http
- **WebSocket**: Gorilla WebSocket
- **认证**: JWT (JSON Web Tokens)
- **密码加密**: bcrypt
- **数据存储**: 内存存储（可扩展至 SQLite/MySQL/PostgreSQL）

## 3. 架构设计

### 3.1 整体架构

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Web Client    │    │  Mobile Client  │    │   Desktop App   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 │
                    ┌─────────────────┐
                    │   API Gateway   │
                    │   (HTTP/WS)     │
                    └─────────────────┘
                                 │
                    ┌─────────────────┐
                    │   Go-QQ Server  │
                    │                 │
                    │ ┌─────────────┐ │
                    │ │ Handler     │ │
                    │ │ Layer       │ │
                    │ └─────────────┘ │
                    │ ┌─────────────┐ │
                    │ │ Service     │ │
                    │ │ Layer       │ │
                    │ └─────────────┘ │
                    │ ┌─────────────┐ │
                    │ │ Repository  │ │
                    │ │ Layer       │ │
                    │ └─────────────┘ │
                    └─────────────────┘
                                 │
                    ┌─────────────────┐
                    │   Data Storage  │
                    │  (Memory/DB)    │
                    └─────────────────┘
```

### 3.2 分层架构

#### 3.2.1 表示层 (Presentation Layer)
- **Handler**: 处理 HTTP 请求和 WebSocket 连接
- **路由**: 定义 API 端点和中间件
- **认证中间件**: 验证 JWT 令牌

#### 3.2.2 业务逻辑层 (Business Logic Layer)  
- **UserService**: 用户管理（注册、登录、资料）
- **MessageService**: 消息处理（发送、接收、历史）
- **AuthService**: 认证服务（令牌生成、验证）

#### 3.2.3 数据访问层 (Data Access Layer)
- **UserRepository**: 用户数据访问
- **MessageRepository**: 消息数据访问
- **SessionRepository**: 会话数据访问

## 4. 目录结构设计

```
go-QQ/
├── cmd/                    # 应用程序入口
│   ├── server/            # 服务端主程序
│   │   └── main.go       # 服务端启动文件
│   └── client/            # 客户端程序（可选）
│       └── main.go       # 客户端启动文件
├── internal/              # 私有应用代码
│   ├── config/           # 配置管理
│   │   └── config.go     # 配置结构和加载
│   ├── models/           # 数据模型
│   │   ├── models.go     # 核心数据模型
│   │   └── dto.go        # 数据传输对象
│   └── server/           # 服务端核心逻辑
│       ├── handler/      # HTTP/WebSocket 处理器
│       │   └── handler.go
│       ├── service/      # 业务逻辑服务
│       │   ├── user.go   # 用户服务
│       │   └── message.go# 消息服务
│       └── repository/   # 数据访问层
│           ├── user.go   # 用户数据访问
│           ├── message.go# 消息数据访问
│           └── session.go# 会话数据访问
├── pkg/                   # 可重用的库代码
│   ├── auth/             # 认证相关
│   │   └── auth.go       # JWT 和密码处理
│   ├── logger/           # 日志处理
│   │   └── logger.go     # 日志接口和实现
│   └── websocket/        # WebSocket 工具
│       └── hub.go        # WebSocket 连接管理
├── api/                   # API 定义
│   └── v1/               # API v1 版本
├── configs/              # 配置文件
│   └── config.yaml       # 默认配置
├── docs/                 # 文档
│   └── api.md           # API 文档
├── tests/                # 测试文件
├── web/                  # 静态文件（可选）
├── .github/              # GitHub 配置
│   ├── instructions/     # Copilot 指令
│   └── prompts/         # Copilot 提示
├── go.mod               # Go 模块文件
├── go.sum               # 依赖版本锁定
├── Makefile             # 构建脚本
├── README.md            # 项目说明
└── .gitignore           # Git 忽略文件
```

## 5. 核心模块设计

### 5.1 用户管理模块

**功能职责:**
- 用户注册和登录
- 用户资料管理
- 在线状态管理
- 认证和授权

**核心接口:**
```go
type UserService interface {
    Register(req *RegisterRequest) (*User, error)
    Login(req *LoginRequest) (*AuthResponse, error)
    GetProfile(userID string) (*User, error)
    ValidateToken(token string) (*User, error)
}
```

### 5.2 消息管理模块

**功能职责:**
- 消息发送和接收
- 消息历史记录
- 消息状态管理
- 实时推送

**核心接口:**
```go
type MessageService interface {
    SendMessage(req *SendMessageRequest, fromUserID string) (*Message, error)
    GetMessageHistory(userID, otherUserID string, limit, offset int) ([]*Message, error)
    MarkAsRead(messageID, userID string) error
}
```

### 5.3 WebSocket 连接管理

**功能职责:**
- WebSocket 连接管理
- 实时消息推送
- 在线用户管理
- 连接状态监控

**核心组件:**
```go
type Hub struct {
    clients    map[*Client]bool
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
}
```

## 6. 数据模型设计

### 6.1 用户模型 (User)
```go
type User struct {
    ID       string    `json:"id"`
    Username string    `json:"username"`
    Password string    `json:"-"`
    Nickname string    `json:"nickname"`
    Avatar   string    `json:"avatar"`
    Status   string    `json:"status"`
    CreateAt time.Time `json:"create_at"`
    UpdateAt time.Time `json:"update_at"`
}
```

### 6.2 消息模型 (Message)
```go
type Message struct {
    ID         string    `json:"id"`
    FromUserID string    `json:"from_user_id"`
    ToUserID   string    `json:"to_user_id"`
    RoomID     string    `json:"room_id"`     // 群聊用
    Content    string    `json:"content"`
    Type       string    `json:"type"`        // text, image, file
    Status     string    `json:"status"`      // sent, delivered, read
    CreateAt   time.Time `json:"create_at"`
}
```

## 7. 安全设计

### 7.1 认证机制
- 使用 JWT 进行无状态认证
- 密码使用 bcrypt 加密存储
- 令牌过期时间可配置

### 7.2 数据验证
- 输入参数验证
- SQL 注入防护（使用参数化查询）
- XSS 攻击防护

### 7.3 传输安全
- 支持 HTTPS/WSS
- 敏感数据不在 JSON 中传输（如密码字段标记为 `json:"-"`）

## 8. 性能优化

### 8.1 内存管理
- 使用连接池
- 定期清理过期会话
- 限制 WebSocket 连接数

### 8.2 并发处理
- 使用读写锁保护共享数据
- 协程池管理
- 非阻塞消息发送

## 9. 可扩展性设计

### 9.1 数据库扩展
- Repository 接口设计，支持多种数据库
- 当前支持内存存储，可扩展至 SQLite、MySQL、PostgreSQL

### 9.2 功能扩展
- 插件化架构设计
- 中间件机制
- 配置驱动的功能开关

### 9.3 部署扩展
- 支持容器化部署
- 配置外部化
- 健康检查端点

## 10. 开发规范

### 10.1 代码规范
- 遵循 Go 官方代码规范
- 使用有意义的变量和函数名
- 添加适当的注释和文档
- 处理所有可能的错误

### 10.2 测试规范
- 单元测试覆盖率 > 80%
- 集成测试覆盖主要业务流程
- 性能测试验证并发处理能力

### 10.3 部署规范
- 使用环境变量管理配置
- 容器化部署
- 日志集中管理