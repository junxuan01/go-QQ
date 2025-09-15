# Go-QQ 开发工作流

## 实时文档更新解决方案

由于 swaggo 生成的是静态文件，不支持真正的"实时"更新，我们创建了一个开发工作流来解决这个问题。

## 使用方法

### 1. 开发模式（推荐）
```bash
make dev
```
这个命令会：
1. 自动重新生成 Swagger 文档
2. 启动 Go-QQ 服务器
3. 确保文档与代码注释同步

### 2. 仅生成文档
```bash
make docs
```
只重新生成 Swagger 文档，不启动服务器。

### 3. 使用脚本
```bash
./scripts/dev.sh
```
与 `make dev` 功能相同的脚本版本。

## 开发流程

1. **修改代码和注释**：在 `internal/server/handler/handler.go` 中修改 swaggo 注释
2. **重启开发服务**：使用 `make dev` 重新启动服务器
3. **查看更新**：访问 http://localhost:8080/swagger/index.html 查看更新后的文档

## 注释示例

```go
// Login 用户登录
// @Summary 用户登录
// @Description 用户登录获取访问令牌
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param request body models.LoginRequest true "登录请求"
// @Success 200 {object} models.APIResponse{data=models.AuthResponse} "登录成功"
// @Failure 401 {object} models.APIResponse "用户名或密码错误"
// @Router /api/login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
    // ...
}
```

## 重要提示

- 每次修改 swaggo 注释后，必须重新运行 `make dev` 才能看到文档更新
- 这不是真正的"实时"更新，而是启动时的自动更新
- 文档访问地址：http://localhost:8080/swagger/index.html
- JSON 格式：http://localhost:8080/swagger/doc.json
- 导入到 Apifox：使用 JSON 格式的 URL

## Apifox 集成

1. 在 Apifox 中选择"导入数据"
2. 选择"URL导入"
3. 输入：`http://localhost:8080/swagger/doc.json`
4. 每次重启开发服务后，在 Apifox 中重新导入即可获得最新文档

这样就实现了类似 NestJS 的注释驱动文档开发体验！