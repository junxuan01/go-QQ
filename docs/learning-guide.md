# Go-QQ 学习指南

## 🎯 学习目标

通过这个项目，你将学会：
- Go 语言项目结构
- HTTP 服务器开发
- WebSocket 实时通信
- 数据库设计和操作
- 用户认证和安全
- 测试驱动开发

## 📚 学习步骤

### 第1步：理解项目结构

```
go-QQ/
├── cmd/server/main.go     # 主程序入口（从这里开始看！）
├── internal/              # 项目核心代码
│   ├── models/           # 数据结构定义
│   ├── config/           # 配置管理
│   └── server/           # 服务端逻辑
│       ├── handler/      # HTTP 处理器
│       ├── service/      # 业务逻辑
│       └── repository/   # 数据访问
├── pkg/                  # 可重用的工具包
└── tests/                # 测试文件
```

### 第2步：运行项目

**基础方式（推荐学习使用）：**
```bash
# 1. 安装依赖
go mod tidy

# 2. 运行服务端
go run cmd/server/main.go

# 3. 运行测试
go test ./tests/

# 4. 构建项目
go build -o go-qq-server cmd/server/main.go
```

**使用 Makefile（可选）：**
```bash
make run    # 等同于 go run cmd/server/main.go
make test   # 等同于 go test ./...
make build  # 构建二进制文件
```

### 第3步：测试 API

启动服务器后，测试这些 API：

```bash
# 1. 注册用户
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"123456","nickname":"爱丽丝"}'

# 2. 用户登录
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"123456"}'

# 3. 获取用户资料（需要登录后的 token）
curl -X GET http://localhost:8080/api/profile \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

### 第4步：理解核心概念

#### 4.1 分层架构
```
HTTP请求 → Handler → Service → Repository → 数据库
         ↓
HTTP响应 ← Handler ← Service ← Repository ← 数据库
```

#### 4.2 数据流程
1. **用户注册**：客户端 → Handler → UserService → UserRepository → 内存
2. **用户登录**：验证密码 → 生成JWT → 返回token
3. **发送消息**：验证token → MessageService → 通过WebSocket推送

#### 4.3 WebSocket 实时通信
```go
// 客户端连接到 ws://localhost:8080/ws
// 服务端通过 Hub 管理连接
// 消息实时推送给在线用户
```

### 第5步：代码阅读顺序

推荐按以下顺序阅读代码：

1. **cmd/server/main.go** - 程序入口，了解启动流程
2. **internal/models/** - 数据结构，理解数据设计
3. **internal/config/** - 配置管理，了解如何管理配置
4. **internal/server/repository/** - 数据访问层，理解数据操作
5. **internal/server/service/** - 业务逻辑层，理解核心业务
6. **internal/server/handler/** - HTTP处理器，理解API设计
7. **pkg/websocket/** - WebSocket管理，理解实时通信

### 第6步：练习任务

#### 初级练习
- [ ] 修改用户注册，添加邮箱字段
- [ ] 添加用户头像上传功能
- [ ] 实现用户状态修改（在线/离线/忙碌）

#### 中级练习
- [ ] 添加好友系统（添加/删除好友）
- [ ] 实现群聊功能
- [ ] 添加消息已读/未读状态

#### 高级练习
- [ ] 集成真实数据库（SQLite/MySQL）
- [ ] 添加消息加密功能
- [ ] 实现文件传输功能
- [ ] 添加消息撤回功能

## 🔧 常用命令

### Go 基础命令
```bash
go run main.go           # 运行程序
go build main.go         # 编译程序
go test ./...            # 运行所有测试
go mod tidy              # 整理依赖
go fmt ./...             # 格式化代码
go vet ./...             # 代码检查
```

### 调试技巧
```bash
# 1. 查看详细错误信息
go run -v cmd/server/main.go

# 2. 运行特定测试
go test -v ./tests/ -run TestUserRepository

# 3. 查看测试覆盖率
go test -cover ./tests/
```

## 🐛 常见问题

### Q: 为什么要用 internal/ 目录？
A: `internal/` 目录中的包只能被同一个模块内的代码导入，这是 Go 的约定，用于保护内部实现。

### Q: 什么时候用 pkg/ 什么时候用 internal/？
A: 
- `pkg/`: 可以被其他项目导入的通用库
- `internal/`: 只在当前项目内使用的代码

### Q: 为什么要分这么多层？
A: 分层架构让代码更容易理解、测试和维护。每层职责单一，修改一层不会影响其他层。

### Q: JWT 是什么？
A: JSON Web Token，一种无状态的认证方式。用户登录后获得token，后续请求携带token证明身份。

## 📖 推荐学习资源

1. **Go 官方文档**: https://golang.org/doc/
2. **Go by Example**: https://gobyexample.com/
3. **Effective Go**: https://golang.org/doc/effective_go.html
4. **Go Web 开发**: 学习 net/http 包的使用
5. **WebSocket 教程**: 理解实时通信原理

## 🎉 完成学习后你将掌握

- ✅ Go 语言项目开发流程
- ✅ RESTful API 设计和实现
- ✅ WebSocket 实时通信
- ✅ 用户认证和授权
- ✅ 数据库设计和操作
- ✅ 单元测试编写
- ✅ Go 语言最佳实践

加油！开始你的 Go 学习之旅吧！🚀