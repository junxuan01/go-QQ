# Go-QQ Makefile
# 注意：初学者建议直接使用 go run cmd/server/main.go 来学习

.PHONY: build run test clean help server client

# 默认目标
.DEFAULT_GOAL := help

# 变量定义
BINARY_NAME=go-qq
SERVER_BINARY=go-qq-server
CLIENT_BINARY=go-qq-client
BUILD_DIR=./build

# 快速运行（推荐给初学者）
run:
	@echo "启动服务端（等同于：go run cmd/server/main.go）"
	@go run cmd/server/main.go

# 开发模式 - 自动重新生成文档并启动服务（推荐）
dev:
	@echo "🔄 重新生成 Swagger 文档..."
	@$$HOME/go/bin/swag init -g cmd/server/main.go -o docs --parseInternal --parseDependency
	@echo "✅ Swagger 文档生成完成"
	@echo "📚 访问文档: http://localhost:8080/swagger/index.html"
	@echo ""
	@echo "🚀 启动 Go-QQ 服务器..."
	@go run cmd/server/main.go

# 快速开发脚本
dev-script:
	@./scripts/dev.sh

# 生成API文档
docs:
	@echo "🔄 生成 Swagger 文档..."
	@$$HOME/go/bin/swag init -g cmd/server/main.go -o docs --parseInternal --parseDependency
	@echo "✅ Swagger 文档生成完成"

# 构建服务端
build-server:
	@echo "构建服务端..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(SERVER_BINARY) ./cmd/server

# 构建客户端
build-client:
	@echo "构建客户端..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(CLIENT_BINARY) ./cmd/client

# 构建所有
build: build-server build-client
	@echo "构建完成！"

# 运行服务端（传统方式）
run-server:
	@echo "启动服务端..."
	@go run ./cmd/server

# 运行客户端
run-client:
	@echo "启动客户端..."
	@go run ./cmd/client

# 运行测试
test:
	@echo "运行测试..."
	@go test -v ./...

# 运行测试并生成覆盖率报告
test-coverage:
	@echo "运行测试并生成覆盖率报告..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html

# 格式化代码
fmt:
	@echo "格式化代码..."
	@go fmt ./...

# 代码检查
vet:
	@echo "进行代码检查..."
	@go vet ./...

# 生成 Swagger 文档
swagger:
	@echo "生成 Swagger 文档..."
	@swag init -g cmd/server/main.go -o docs/swagger

# 安装依赖
deps:
	@echo "安装依赖..."
	@go mod tidy
	@go mod download

# 清理构建文件
clean:
	@echo "清理构建文件..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html

# 显示帮助信息
help:
	@echo "Go-QQ 可用命令:"
	@echo ""
	@echo "初学者推荐："
	@echo "  run            快速启动服务端 (= go run cmd/server/main.go)"
	@echo "  test           运行测试 (= go test ./...)"
	@echo "  deps           安装依赖 (= go mod tidy)"
	@echo "  sync-apifox    一键同步到 Apifox"
	@echo ""
	@echo "进阶命令："
	@echo "  build-server    构建服务端"
	@echo "  build-client    构建客户端" 
	@echo "  build          构建所有组件"
	@echo "  run-server     运行服务端"
	@echo "  run-client     运行客户端"
	@echo "  swagger        生成 Swagger API 文档"
	@echo "  test-coverage  运行测试并生成覆盖率报告"
	@echo "  fmt            格式化代码"
	@echo "  vet            代码检查"
	@echo "  clean          清理构建文件"
	@echo ""
	@echo "💡 提示：学习阶段直接用 'go run cmd/server/main.go' 也很好！"