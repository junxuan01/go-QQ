#!/bin/bash

# Go-QQ 开发脚本 - 自动生成 Swagger 文档并启动服务器

echo "🔄 正在生成 Swagger 文档..."
$HOME/go/bin/swag init -g cmd/server/main.go -o docs --parseInternal --parseDependency

if [ $? -eq 0 ]; then
    echo "✅ Swagger 文档生成成功！"
    echo ""
    echo "📚 API 文档访问地址："
    echo "   - Swagger UI: http://localhost:8080/api/docs/"
    echo "   - JSON 格式:  http://localhost:8080/api/docs/swagger.json"
    echo "   - YAML 格式:  http://localhost:8080/api/docs/swagger.yaml"
    echo ""
    echo "🚀 正在启动服务器..."
    go run cmd/server/main.go
else
    echo "❌ Swagger 文档生成失败！"
    exit 1
fi