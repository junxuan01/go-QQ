# Go-QQ 聊天软件

一个使用 Go 语言开发的简单聊天软件，类似微信的基础聊天功能。

## 项目特点

- 🚀 基于 Go 语言开发，性能优异
- 💬 实时聊天功能
- 🔐 用户认证和安全保障
- 🏗️ 模块化架构，易于维护和扩展
- 📱 支持多客户端连接
- 🌐 WebSocket 实现实时通信

## 技术栈

- **后端**: Go 1.21+
- **WebSocket**: Gorilla WebSocket
- **认证**: JWT (JSON Web Tokens)
- **数据存储**: 内存存储（可扩展至数据库）

## 项目结构

```
go-QQ/
├── cmd/                    # 应用程序入口
│   ├── server/            # 服务端主程序
│   └── client/            # 客户端程序（可选）
├── internal/              # 私有应用代码
│   ├── config/           # 配置管理
│   ├── models/           # 数据模型
│   └── server/           # 服务端核心逻辑
│       ├── handler/      # HTTP/WebSocket 处理器
│       ├── service/      # 业务逻辑服务
│       └── repository/   # 数据访问层
├── pkg/                   # 可重用的库代码
│   ├── auth/             # 认证相关
│   ├── logger/           # 日志处理
│   └── websocket/        # WebSocket 工具
├── api/                   # API 定义
│   └── v1/               # API v1 版本
├── configs/              # 配置文件
├── docs/                 # 文档
└── tests/                # 测试文件
```

## 核心功能

### 已实现
- [ ] 用户注册和登录
- [ ] 实时消息发送和接收
- [ ] 在线用户列表
- [ ] 消息历史记录

### 计划功能
- [ ] 好友系统
- [ ] 群聊功能
- [ ] 文件传输
- [ ] 消息加密

## 快速开始

### 环境要求

- Go 1.25.0 或更高版本
- Git

### 安装和运行

1. 克隆项目
```bash
git clone https://github.com/guoxiangwen/go-QQ.git
cd go-QQ
```

2. 安装依赖
```bash
go mod tidy
```

3. 运行服务端
```bash
go run cmd/server/main.go
```

4. 启动客户端（可选）
```bash
go run cmd/client/main.go
```

## API 文档

### 📚 查看方式

1. **在线 Swagger 文档**（推荐）：http://localhost:8080/swagger/index.html
2. **Markdown 文档**：[docs/api.md](docs/api.md)
3. **API 同步指南**：[docs/api-sync-guide.md](docs/api-sync-guide.md)

### 🔄 文档同步

```bash
# 生成最新的 API 文档
make swagger

# 或者手动生成
swag init -g cmd/server/main.go -o docs/swagger
```

### 📱 导入到 Apifox/Postman

1. 启动服务器：`go run cmd/server/main.go`
2. 复制 API 文档地址：`http://localhost:8080/swagger/swagger.json`  
3. 在 Apifox 中选择「导入」→「OpenAPI」→ 粘贴地址
4. 完成导入，实现代码与文档同步！

## 贡献指南

1. Fork 本项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建 Pull Request

## 开源协议

本项目采用 MIT 协议 - 查看 [LICENSE](LICENSE) 文件了解详情

## 联系方式

- 作者: guoxiangwen
- 项目链接: [https://github.com/guoxiangwen/go-QQ](https://github.com/guoxiangwen/go-QQ)

## 致谢

- 感谢 [Gorilla WebSocket](https://github.com/gorilla/websocket) 提供的优秀 WebSocket 库
- 感谢 Go 社区的技术支持和最佳实践指导