// Package main Go-QQ 聊天服务器
//
// @title Go-QQ API
// @version 1.0
// @description 一个使用 Go 语言开发的简单聊天软件 API
// @termsOfService https://github.com/guoxiangwen/go-QQ
//
// @contact.name guoxiangwen
// @contact.url https://github.com/guoxiangwen/go-QQ
// @contact.email your-email@example.com
//
// @license.name MIT
// @license.url https://opensource.org/licenses/MIT
//
// @host localhost:8080
// @BasePath /
// @schemes http https
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
package main

import (
	"fmt"
	"log"
	"net/http"

	_ "github.com/guoxiangwen/go-QQ/docs" // swagger docs
	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/guoxiangwen/go-QQ/internal/config"
	"github.com/guoxiangwen/go-QQ/internal/server/handler"
	"github.com/guoxiangwen/go-QQ/internal/server/repository"
	"github.com/guoxiangwen/go-QQ/internal/server/service"
	"github.com/guoxiangwen/go-QQ/pkg/websocket"
)

func main() {
	// 加载配置
	cfg := config.LoadConfig()
	log.Printf("服务器配置加载完成: %s:%d", cfg.Server.Host, cfg.Server.Port)

	// 初始化数据仓库
	userRepo := repository.NewMemoryUserRepository()
	messageRepo := repository.NewMemoryMessageRepository()
	sessionRepo := repository.NewMemorySessionRepository()

	// 初始化服务
	userService := service.NewUserService(userRepo, sessionRepo, cfg)
	messageService := service.NewMessageService(messageRepo, userRepo)

	// 初始化WebSocket Hub
	hub := websocket.NewHub()
	go hub.Run()

	// 初始化HTTP处理器
	h := handler.NewHandler(userService, messageService, hub)

	// 设置路由
	setupRoutes(h)

	// 启动服务器
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Go-QQ 服务器启动在: http://%s", addr)
	log.Printf("WebSocket 端点: ws://%s/ws", addr)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}

// setupRoutes 设置路由
func setupRoutes(h *handler.Handler) {
	// API 文档路由 (Swagger UI) - 按照 Apifox 教程标准配置
	http.HandleFunc("/swagger/", httpSwagger.WrapHandler)

	// 提供 Swagger JSON 文件访问 - 用于 Apifox 导入
	http.HandleFunc("/swagger/doc.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		http.ServeFile(w, r, "docs/swagger.json")
	})

	wrap := func(f http.HandlerFunc) http.HandlerFunc { return h.LoggingMiddleware(h.CORSMiddleware(f)) }

	// 公开路由（不需要认证）
	http.HandleFunc("/api/register", wrap(h.Register))
	http.HandleFunc("/api/login", wrap(h.Login))

	// 需要认证的路由
	http.HandleFunc("/api/profile", wrap(h.AuthMiddleware(h.GetProfile)))
	http.HandleFunc("/api/messages", wrap(h.AuthMiddleware(h.HandleMessages)))
	http.HandleFunc("/api/messages/history", wrap(h.AuthMiddleware(h.GetMessages)))
	http.HandleFunc("/api/users/online", wrap(h.AuthMiddleware(h.GetOnlineUsers)))
	http.HandleFunc("/ws", h.LoggingMiddleware(h.AuthMiddleware(h.WebSocket))) // WebSocket 不需要CORS预检(不加CORS预检)

	// 静态文件服务（可选，用于提供简单的Web界面）
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "web/index.html")
		} else {
			http.FileServer(http.Dir("web/")).ServeHTTP(w, r)
		}
	})

	log.Println("路由设置完成:")
	log.Println("  📚 API 文档 (Swagger 注释驱动):")
	log.Println("    GET  /swagger/index.html - Swagger UI 界面")
	log.Println("    GET  /swagger/doc.json   - Swagger JSON 文件 (用于 Apifox 导入)")
	log.Println("  🔐 用户管理:")
	log.Println("    POST /api/register     - 用户注册")
	log.Println("    POST /api/login        - 用户登录")
	log.Println("    GET  /api/profile      - 获取用户资料")
	log.Println("  💬 消息管理:")
	log.Println("    POST /api/messages     - 发送消息")
	log.Println("    GET  /api/messages/history - 获取消息历史")
	log.Println("    GET  /api/users/online - 获取在线用户")
	log.Println("  🔌 实时通信:")
	log.Println("    WS   /ws               - WebSocket连接")
}
