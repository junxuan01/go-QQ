# Go-QQ API 文档与 Apifox 集成指南

## 🎉 Swaggo 注释驱动系统完成！

我们现在使用 **Swaggo** 实现了真正的注释驱动 API 文档生成，就像你熟悉的 **NestJS** 一样！

### ✨ 核心特性
- **� 注释驱动**：直接在 Handler 函数上方使用 `@Summary`、`@Description` 等注释
- **� 自动生成**：修改注释后运行 `make dev` 即可看到文档更新
- **🎯 真正同步**：一处修改，文档自动同步，无需维护两套定义
- **🛠️ 成熟稳定**：使用业界标准的 Swaggo 工具链

## 文档访问地址

启动服务器后，你可以通过以下地址访问 API 文档：

- **文档界面**: http://localhost:8080/api/docs/
- **OpenAPI 3.0 JSON**: http://localhost:8080/api/docs/openapi.json  
- **OpenAPI 3.0 YAML**: http://localhost:8080/api/docs/openapi.yaml

## 在 Apifox 中导入 API 文档

### 方法一：URL 导入（推荐）

1. 启动 Go-QQ 服务器：
   ```bash
   go run cmd/server/main.go
   ```

2. 打开 Apifox，创建新项目或打开现有项目

3. 在项目设置中，选择"数据同步"或"导入"

4. 选择"导入 OpenAPI"，填入：
   ```
   http://localhost:8080/api/docs/openapi.json
   ```

5. Apifox 会自动识别这是 OpenAPI 3.0 格式并完成导入

### 方法二：文件导入

1. 将 `docs/openapi.json` 或 `docs/openapi.yaml` 文件保存到本地

2. 在 Apifox 中选择"从文件导入"

3. 选择保存的文件即可

## 🚀 动态生成系统的优势

### 💡 解决的核心问题
✅ **消除重复定义**：不再需要在代码和文档中分别定义接口  
✅ **自动同步更新**：修改 Handler 代码，OpenAPI 文档立即更新  
✅ **类 NestJS 体验**：通过反射和约定实现注解驱动的文档生成  
✅ **零维护成本**：无需手动维护静态的 JSON/YAML 文件  

### 🎯 工作原理
1. **反射扫描**：系统启动时自动扫描 Handler 的所有方法
2. **约定识别**：根据方法名自动识别 HTTP 方法和路径
3. **元数据提取**：从方法签名和命名约定中提取 API 元数据
4. **动态生成**：每次请求时实时生成最新的 OpenAPI 3.0 文档

### 🔧 技术实现
- **pkg/openapi/registry.go**：端点注册表和反射扫描
- **pkg/openapi/generator.go**：OpenAPI 3.0 规范生成器
- **pkg/openapi/handlers.go**：HTTP 处理器
- **cmd/server/main.go**：系统初始化和集成

## API 功能概览

我们的 OpenAPI 3.0 文档包含以下 API 端点：

### 🔐 用户管理
- `POST /api/register` - 用户注册
- `POST /api/login` - 用户登录  
- `GET /api/profile` - 获取用户资料
- `GET /api/users/online` - 获取在线用户

### 💬 消息管理
- `POST /api/messages` - 发送消息
- `GET /api/messages/history` - 获取消息历史

### 🔌 实时通信
- `WS /ws` - WebSocket 连接

## 身份验证

API 使用 JWT Bearer Token 进行身份验证：

```
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

在 Apifox 中，你可以：
1. 在项目设置中配置全局 Authorization
2. 或在每个请求中单独设置 Authorization header

## 数据模型

OpenAPI 3.0 文档包含完整的数据模型定义：
- `User` - 用户信息
- `Message` - 消息结构
- `RegisterRequest` - 注册请求
- `LoginRequest` - 登录请求
- `AuthResponse` - 认证响应
- `SendMessageRequest` - 发送消息请求
- `APIResponse` - 通用 API 响应

## 验证与测试

你可以在 Apifox 中：
1. 直接测试所有 API 端点
2. 查看请求/响应示例
3. 验证数据格式
4. 生成测试用例
5. 模拟 API 响应

## 🔨 如何添加新的 API 端点

### 步骤 1：在 Handler 中添加方法
```go
// 在 internal/server/handler/handler.go 中添加
func (h *Handler) GetUserSettings(w http.ResponseWriter, r *http.Request) {
    // 你的业务逻辑
}
```

### 步骤 2：在注册表中配置元数据
```go
// 在 pkg/openapi/registry.go 的 extractEndpointMetadata 函数中添加
case "GetUserSettings":
    endpoint.Method = "GET"
    endpoint.Path = "/api/user/settings"
    endpoint.Tags = []string{"用户管理"}
    endpoint.Summary = "获取用户设置"
    endpoint.Description = "获取当前用户的个人设置"
    endpoint.Security = []string{"BearerAuth"}
    // ... 其他配置
```

### 步骤 3：添加路由
```go
// 在 cmd/server/main.go 的 setupRoutes 函数中添加
http.HandleFunc("/api/user/settings", h.AuthMiddleware(h.GetUserSettings))
```

### 步骤 4：重启服务器
```bash
go run cmd/server/main.go
```

🎉 **完成！** OpenAPI 文档会自动包含新的端点，无需手动维护任何 JSON/YAML 文件！

## 💡 维护建议

### 开发流程
1. **遵循约定**：使用清晰的方法名（如 `GetUserProfile`、`CreatePost`）
2. **及时更新**：添加新方法时，同步更新注册表配置
3. **自动同步**：在 Apifox 中设置从 URL 定期同步
4. **版本管理**：整个系统都在代码中，天然支持版本控制

## 故障排除

### Q: Apifox 无法访问 openapi.json？
A: 确保 Go-QQ 服务器正在运行，并且端口 8080 未被占用

### Q: 导入后接口显示不完整？
A: 检查 OpenAPI 文档格式是否正确，可以使用在线验证工具验证

### Q: 身份验证在 Apifox 中不工作？
A: 确保在 Apifox 项目设置中正确配置了 Bearer Token

---

现在你拥有了一个完全符合 OpenAPI 3.0 标准的 API 文档系统，可以完美地与 Apifox 集成，就像 NestJS 项目一样！🎉