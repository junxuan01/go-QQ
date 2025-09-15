package models

import (
	"time"
)

// User 用户模型
type User struct {
	ID       string    `json:"id"`        // 用户唯一标识
	Username string    `json:"username"`  // 用户名
	Password string    `json:"-"`         // 密码，JSON序列化时忽略
	Nickname string    `json:"nickname"`  // 昵称
	Avatar   string    `json:"avatar"`    // 头像URL
	Status   string    `json:"status"`    // 在线状态：online, offline, away
	CreateAt time.Time `json:"create_at"` // 创建时间
	UpdateAt time.Time `json:"update_at"` // 更新时间
}

// Message 消息模型
type Message struct {
	ID         string    `json:"id"`           // 消息唯一标识
	FromUserID string    `json:"from_user_id"` // 发送者ID
	ToUserID   string    `json:"to_user_id"`   // 接收者ID（私聊）
	RoomID     string    `json:"room_id"`      // 房间ID（群聊，可选）
	Content    string    `json:"content"`      // 消息内容
	Type       string    `json:"type"`         // 消息类型：text, image, file
	Status     string    `json:"status"`       // 消息状态：sent, delivered, read
	CreateAt   time.Time `json:"create_at"`    // 发送时间
}

// Room 聊天室模型（群聊）
type Room struct {
	ID          string    `json:"id"`          // 房间唯一标识
	Name        string    `json:"name"`        // 房间名称
	Description string    `json:"description"` // 房间描述
	OwnerID     string    `json:"owner_id"`    // 房间创建者ID
	Members     []string  `json:"members"`     // 成员ID列表
	CreateAt    time.Time `json:"create_at"`   // 创建时间
	UpdateAt    time.Time `json:"update_at"`   // 更新时间
}

// Session 会话模型
type Session struct {
	ID       string    `json:"id"`        // 会话唯一标识
	UserID   string    `json:"user_id"`   // 用户ID
	Token    string    `json:"token"`     // JWT Token
	ExpireAt time.Time `json:"expire_at"` // 过期时间
	CreateAt time.Time `json:"create_at"` // 创建时间
}

// Connection WebSocket连接信息
type Connection struct {
	UserID     string    `json:"user_id"`     // 用户ID
	ConnID     string    `json:"conn_id"`     // 连接唯一标识
	RemoteAddr string    `json:"remote_addr"` // 客户端地址
	UserAgent  string    `json:"user_agent"`  // 用户代理
	ConnectAt  time.Time `json:"connect_at"`  // 连接时间
}
