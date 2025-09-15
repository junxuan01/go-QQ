#!/bin/bash

# Go-QQ 开发启动脚本
# 每次启动时自动重新生成 Swagger 文档，确保文档与代码同步

set -e

echo "🔄 重新生成 Swagger 文档..."
$HOME/go/bin/swag init -g cmd/server/main.go -o docs --parseInternal --parseDependency

echo "✅ Swagger 文档生成完成"
echo "📚 访问文档: http://localhost:8080/swagger/index.html"
echo ""
echo "🚀 启动 Go-QQ 服务器..."
go run cmd/server/main.go