package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/guoxiangwen/go-QQ/internal/models"
	"github.com/guoxiangwen/go-QQ/internal/server/service"
	applogger "github.com/guoxiangwen/go-QQ/pkg/logger"
	"github.com/guoxiangwen/go-QQ/pkg/websocket"
)

// Handler HTTP处理器
type Handler struct {
	userService    service.UserService
	messageService service.MessageService
	hub            *websocket.Hub
	logger         applogger.Logger
}

// NewHandler 创建新的处理器
func NewHandler(userService service.UserService, messageService service.MessageService, hub *websocket.Hub) *Handler {
	// 默认创建一个简单日志器（info级别，输出到stdout）。后续可从配置注入。
	l, _ := applogger.NewSimpleLogger("info", "stdout", "")
	return &Handler{
		userService:    userService,
		messageService: messageService,
		hub:            hub,
		logger:         l,
	}
}

// WithLogger 允许外部注入自定义 logger
func (h *Handler) WithLogger(l applogger.Logger) *Handler {
	if l != nil {
		h.logger = l
	}
	return h
}

// CORSMiddleware CORS中间件
func (h *Handler) CORSMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 设置CORS头部 - 允许所有源（开发环境）
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, Accept, Origin")
		w.Header().Set("Access-Control-Max-Age", "86400") // 24小时

		// 处理预检请求
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			h.logger.Debug("CORS 预检请求: %s %s", r.Method, r.URL.Path)
			return
		}

		next(w, r)
	}
}

// LoggingMiddleware 请求日志中间件
func (h *Handler) LoggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 包装ResponseWriter以捕获状态码
		lrw := &loggingResponseWriter{ResponseWriter: w, status: http.StatusOK}

		next(lrw, r)

		duration := time.Since(start)
		userID := r.Header.Get("X-User-ID")
		h.logger.Info("%s %s status=%d duration=%s user=%s ua=%s", r.Method, r.URL.Path, lrw.status, duration, userID, r.UserAgent())
	}
}

type loggingResponseWriter struct {
	http.ResponseWriter
	status int
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	lrw.status = code
	lrw.ResponseWriter.WriteHeader(code)
}

// Register 用户注册
// @Summary 用户注册
// @Description 创建新用户账户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param request body models.RegisterRequest true "注册请求"
// @Success 201 {object} models.APIResponse{data=models.User} "注册成功"
// @Failure 400 {object} models.APIResponse "请求参数错误"
// @Router /api/register [post]
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}

	h.logger.Debug("尝试注册用户: %s", req.Username)
	user, err := h.userService.Register(&req)
	if err != nil {
		h.logger.Warn("注册失败 user=%s err=%s", req.Username, err.Error())
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.logger.Info("注册成功 user=%s id=%s", user.Username, user.ID)
	h.writeResponse(w, http.StatusCreated, "注册成功", user)
}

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
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}

	h.logger.Debug("尝试登录 user=%s", req.Username)
	authResp, err := h.userService.Login(&req)
	if err != nil {
		h.logger.Warn("登录失败 user=%s err=%s", req.Username, err.Error())
		h.writeError(w, http.StatusUnauthorized, err.Error())
		return
	}

	h.logger.Info("登录成功 user=%s", req.Username)
	h.writeResponse(w, http.StatusOK, "登录成功", authResp)
}

// GetProfile 获取用户资料
// @Summary 获取用户资料
// @Description 获取当前登录用户的详细信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.APIResponse{data=models.User} "获取成功"
// @Failure 401 {object} models.APIResponse "未授权"
// @Router /api/profile [get]
func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	userID := h.getUserIDFromContext(r)
	if userID == "" {
		h.writeError(w, http.StatusUnauthorized, "未授权")
		return
	}

	user, err := h.userService.GetProfile(userID)
	if err != nil {
		h.writeError(w, http.StatusNotFound, err.Error())
		return
	}

	h.writeResponse(w, http.StatusOK, "获取成功", user)
}

// SendMessage 发送消息
// @Summary 发送消息
// @Description 向指定用户或群组发送消息
// @Tags 消息管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.SendMessageRequest true "消息发送请求"
// @Success 201 {object} models.APIResponse{data=models.Message} "消息发送成功"
// @Failure 400 {object} models.APIResponse "请求参数错误"
// @Failure 401 {object} models.APIResponse "未授权"
// @Router /api/messages [post]
func (h *Handler) SendMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	userID := h.getUserIDFromContext(r)
	if userID == "" {
		h.writeError(w, http.StatusUnauthorized, "未授权")
		return
	}

	var req models.SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}

	h.logger.Debug("发送消息 from=%s to=%s", userID, req.ToUserID)
	message, err := h.messageService.SendMessage(&req, userID)
	if err != nil {
		h.logger.Warn("发送消息失败 from=%s to=%s err=%s", userID, req.ToUserID, err.Error())
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// 通过WebSocket发送消息给接收者
	if req.ToUserID != "" {
		wsMessage := models.WebSocketMessage{
			Type: "message",
			Data: message,
		}
		if data, err := json.Marshal(wsMessage); err == nil {
			h.hub.SendToUser(req.ToUserID, data)
		}
	}

	h.logger.Info("消息发送成功 id=%s from=%s to=%s", message.ID, message.FromUserID, message.ToUserID)
	h.writeResponse(w, http.StatusCreated, "消息发送成功", message)
}

// GetMessages 获取消息历史
// @Summary 获取消息历史
// @Description 获取与指定用户的聊天消息历史记录
// @Tags 消息管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param other_user_id query string true "对方用户ID"
// @Param limit query int false "返回消息数量限制，默认20，最大100"
// @Param offset query int false "偏移量，默认0"
// @Success 200 {object} models.APIResponse{data=[]models.Message} "获取成功"
// @Failure 400 {object} models.APIResponse "请求参数错误"
// @Failure 401 {object} models.APIResponse "未授权"
// @Failure 500 {object} models.APIResponse "服务器内部错误"
// @Router /api/messages [get]
func (h *Handler) GetMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	userID := h.getUserIDFromContext(r)
	if userID == "" {
		h.writeError(w, http.StatusUnauthorized, "未授权")
		return
	}

	otherUserID := r.URL.Query().Get("other_user_id")
	if otherUserID == "" {
		h.writeError(w, http.StatusBadRequest, "缺少对方用户ID")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	messages, err := h.messageService.GetMessageHistory(userID, otherUserID, limit, offset)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeResponse(w, http.StatusOK, "获取成功", messages)
}

// GetOnlineUsers 获取在线用户列表
// @Summary 获取在线用户列表
// @Description 获取当前在线的所有用户信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.APIResponse{data=models.OnlineUsersResponse} "获取成功"
// @Failure 401 {object} models.APIResponse "未授权"
// @Failure 500 {object} models.APIResponse "服务器内部错误"
// @Router /api/users/online [get]
func (h *Handler) GetOnlineUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	userID := h.getUserIDFromContext(r)
	if userID == "" {
		h.writeError(w, http.StatusUnauthorized, "未授权")
		return
	}

	users, err := h.userService.GetOnlineUsers()
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := models.OnlineUsersResponse{
		Users: make([]models.User, len(users)),
		Count: len(users),
	}

	for i, user := range users {
		response.Users[i] = *user
	}

	h.writeResponse(w, http.StatusOK, "获取成功", response)
}

// WebSocket WebSocket连接处理
// @Summary WebSocket连接
// @Description 建立WebSocket连接，用于实时消息推送
// @Tags WebSocket
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 101 {string} string "升级到WebSocket协议"
// @Failure 401 {object} models.APIResponse "未授权"
// @Router /api/ws [get]
func (h *Handler) WebSocket(w http.ResponseWriter, r *http.Request) {
	userID := h.getUserIDFromContext(r)
	if userID == "" {
		h.writeError(w, http.StatusUnauthorized, "未授权")
		return
	}

	h.hub.ServeWS(w, r, userID)
}

// AuthMiddleware 认证中间件
func (h *Handler) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			h.writeError(w, http.StatusUnauthorized, "缺少认证令牌")
			return
		}

		// 提取Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			h.writeError(w, http.StatusUnauthorized, "认证令牌格式错误")
			return
		}

		token := parts[1]
		user, err := h.userService.ValidateToken(token)
		if err != nil {
			h.writeError(w, http.StatusUnauthorized, "无效的认证令牌")
			return
		}

		// 将用户ID存储到请求上下文中（这里简化处理，使用Header）
		r.Header.Set("X-User-ID", user.ID)
		next(w, r)
	}
}

// writeResponse 写入成功响应
func (h *Handler) writeResponse(w http.ResponseWriter, statusCode int, message string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := models.APIResponse{
		Code:    statusCode,
		Message: message,
		Data:    data,
	}

	json.NewEncoder(w).Encode(response)
}

// writeError 写入错误响应
func (h *Handler) writeError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := models.APIResponse{
		Code:    statusCode,
		Message: message,
	}

	json.NewEncoder(w).Encode(response)
}

// getUserIDFromContext 从请求上下文获取用户ID
func (h *Handler) getUserIDFromContext(r *http.Request) string {
	return r.Header.Get("X-User-ID")
}

// HandleMessages 处理消息相关请求（根据HTTP方法路由）
func (h *Handler) HandleMessages(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.SendMessage(w, r)
	case http.MethodGet:
		h.GetMessages(w, r)
	default:
		h.writeError(w, http.StatusMethodNotAllowed, "方法不允许")
	}
}
