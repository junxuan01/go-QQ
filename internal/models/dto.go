package models

// APIResponse 统一API响应格式
type APIResponse struct {
	Code    int         `json:"code"`           // 响应码
	Message string      `json:"message"`        // 响应消息
	Data    interface{} `json:"data,omitempty"` // 响应数据
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" validate:"required"` // 用户名
	Password string `json:"password" validate:"required"` // 密码
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" validate:"required,min=3,max=20"` // 用户名
	Password string `json:"password" validate:"required,min=6"`        // 密码
	Nickname string `json:"nickname" validate:"required,min=1,max=50"` // 昵称
}

// AuthResponse 认证响应
type AuthResponse struct {
	Token    string `json:"token"`     // JWT令牌
	User     *User  `json:"user"`      // 用户信息
	ExpireAt int64  `json:"expire_at"` // 过期时间戳
}

// SendMessageRequest 发送消息请求
type SendMessageRequest struct {
	ToUserID string `json:"to_user_id,omitempty"`                           // 接收者ID（私聊）
	RoomID   string `json:"room_id,omitempty"`                              // 房间ID（群聊）
	Content  string `json:"content" validate:"required,max=1000"`           // 消息内容
	Type     string `json:"type" validate:"required,oneof=text image file"` // 消息类型
}

// WebSocketMessage WebSocket消息格式
type WebSocketMessage struct {
	Type string      `json:"type"` // 消息类型：message, notification, system
	Data interface{} `json:"data"` // 消息数据
}

// NotificationMessage 通知消息
type NotificationMessage struct {
	Type    string `json:"type"`              // 通知类型：user_online, user_offline, new_message
	Message string `json:"message"`           // 通知内容
	UserID  string `json:"user_id,omitempty"` // 相关用户ID
}

// OnlineUsersResponse 在线用户列表响应
type OnlineUsersResponse struct {
	Users []User `json:"users"` // 在线用户列表
	Count int    `json:"count"` // 在线用户数量
}
