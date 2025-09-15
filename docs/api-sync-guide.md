# Go-QQ API 文档同步指南

## 🎯 实现目标

通过 Swagger/OpenAPI 规范，实现代码与 API 文档的自动同步，让前端开发者能够实时查看最新的接口文档。

## 🛠️ 技术方案

### 方案一：Swagger/OpenAPI（推荐，已实现）

**优势：**
- ✅ 生态成熟，工具丰富
- ✅ 支持 Apifox、Postman 导入
- ✅ 代码注释即文档
- ✅ 支持在线调试

**使用方式：**
```bash
# 1. 安装 swag 工具
go install github.com/swaggo/swag/cmd/swag@latest

# 2. 生成文档
make swagger
# 或者
swag init -g cmd/server/main.go -o docs/swagger

# 3. 启动服务器
go run cmd/server/main.go

# 4. 访问文档
http://localhost:8080/swagger/index.html
```

### 方案二：自定义 JSON 导出

**特点：**
- 🎯 针对特定需求定制
- 📝 更灵活的文档格式
- 🔄 可自定义同步机制

## 📚 Swagger 注释语法

### API 基本信息（在 main.go 中）
```go
// @title Go-QQ API
// @version 1.0
// @description 一个使用 Go 语言开发的简单聊天软件 API
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
```

### 接口注释（在 handler 中）
```go
// @Summary 用户注册
// @Description 创建新用户账户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param request body models.RegisterRequest true "注册请求"
// @Success 201 {object} models.APIResponse{data=models.User} "注册成功"
// @Failure 400 {object} models.APIResponse "请求参数错误"
// @Router /api/register [post]
```

### 标签说明

| 标签 | 说明 | 示例 |
|------|------|------|
| `@Summary` | 接口简要描述 | `@Summary 用户登录` |
| `@Description` | 接口详细描述 | `@Description 用户登录获取访问令牌` |
| `@Tags` | 接口分组 | `@Tags 用户管理` |
| `@Accept` | 接受的内容类型 | `@Accept json` |
| `@Produce` | 返回的内容类型 | `@Produce json` |
| `@Param` | 参数定义 | `@Param request body models.LoginRequest true "登录请求"` |
| `@Success` | 成功响应 | `@Success 200 {object} models.APIResponse` |
| `@Failure` | 错误响应 | `@Failure 400 {object} models.APIResponse` |
| `@Router` | 路由定义 | `@Router /api/login [post]` |
| `@Security` | 安全认证 | `@Security BearerAuth` |

## 🔄 工作流程

### 1. 开发阶段
```bash
# 1. 编写业务代码
# 2. 添加 Swagger 注释
# 3. 生成文档
make swagger

# 4. 启动服务器
go run cmd/server/main.go
```

### 2. 文档查看
访问以下地址查看 API 文档：
- **Swagger UI**: http://localhost:8080/swagger/index.html
- **JSON 格式**: http://localhost:8080/swagger/swagger.json
- **YAML 格式**: http://localhost:8080/swagger/swagger.yaml

### 3. 导入到 Apifox
1. 打开 Apifox
2. 创建新项目或打开现有项目
3. 点击「导入」→「OpenAPI」
4. 输入 URL: `http://localhost:8080/swagger/swagger.json`
5. 选择导入方式（覆盖/合并）
6. 完成导入

### 4. 自动同步（高级）
```bash
# 创建监听文件变化的脚本
#!/bin/bash
# watch_and_sync.sh

while true; do
    # 监听文件变化
    fswatch -o . | while read f; do
        echo "检测到文件变化，重新生成文档..."
        make swagger
        echo "文档已更新: $(date)"
    done
done
```

## 📊 支持的导出格式

### 1. OpenAPI/Swagger JSON
```json
{
  "swagger": "2.0",
  "info": {
    "title": "Go-QQ API",
    "version": "1.0"
  },
  "paths": {
    "/api/register": {
      "post": {
        "summary": "用户注册"
      }
    }
  }
}
```

### 2. OpenAPI/Swagger YAML
```yaml
swagger: "2.0"
info:
  title: "Go-QQ API"
  version: "1.0"
paths:
  /api/register:
    post:
      summary: "用户注册"
```

### 3. Postman Collection (可转换)
通过在线工具或 Apifox 可以将 OpenAPI 格式转换为 Postman Collection。

## 🚀 高级特性

### 1. 自定义响应模型
```go
// 定义复杂的响应结构
type UserListResponse struct {
    Users []User `json:"users"`
    Total int    `json:"total"`
    Page  int    `json:"page"`
}

// @Success 200 {object} UserListResponse "用户列表"
```

### 2. 文件上传接口
```go
// @Summary 上传头像
// @Accept multipart/form-data
// @Param avatar formData file true "头像文件"
// @Success 200 {object} models.APIResponse
// @Router /api/upload/avatar [post]
```

### 3. 查询参数
```go
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(20)
// @Param keyword query string false "搜索关键词"
```

## 🔧 CI/CD 集成

### GitHub Actions 示例
```yaml
name: Update API Docs
on:
  push:
    branches: [ main ]

jobs:
  docs:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v2
    - uses: actions/setup-go@v2
      with:
        go-version: 1.25.0
    
    - name: Install swag
      run: go install github.com/swaggo/swag/cmd/swag@latest
    
    - name: Generate docs
      run: swag init -g cmd/server/main.go -o docs/swagger
    
    - name: Deploy to documentation site
      run: |
        # 部署到文档服务器或更新 Apifox
```

## 📝 最佳实践

### 1. 注释规范
- ✅ 每个公开接口都要有 Swagger 注释
- ✅ 使用有意义的 Summary 和 Description
- ✅ 正确定义请求和响应模型
- ✅ 添加适当的错误响应

### 2. 版本管理
```go
// @version 1.0
// 在 models 中使用版本标记
type UserV1 struct {
    // ...
}

type UserV2 struct {
    // ...
}
```

### 3. 安全定义
```go
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
```

## 🎉 使用效果

完成配置后，你将获得：

1. **实时同步的 API 文档** - 代码变更立即反映在文档中
2. **可交互的文档界面** - 直接在浏览器中测试 API
3. **多格式导出** - 支持 JSON、YAML、Postman 等格式
4. **团队协作友好** - 前端开发者可以随时获取最新接口信息

访问 http://localhost:8080/swagger/index.html 查看效果！