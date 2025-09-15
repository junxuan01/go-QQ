package websocket

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"github.com/guoxiangwen/go-QQ/internal/models"
)

// Client WebSocket客户端
type Client struct {
	ID     string          // 客户端ID
	UserID string          // 用户ID
	Conn   *websocket.Conn // WebSocket连接
	Send   chan []byte     // 发送消息通道
}

// Hub WebSocket连接管理器
type Hub struct {
	clients    map[*Client]bool   // 已连接的客户端
	clientsMap map[string]*Client // 用户ID到客户端的映射
	broadcast  chan []byte        // 广播消息通道
	register   chan *Client       // 注册客户端通道
	unregister chan *Client       // 注销客户端通道
	mutex      sync.RWMutex       // 读写锁
}

// 配置WebSocket升级器
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// 在生产环境中应该检查Origin
		return true
	},
}

// NewHub 创建新的Hub
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		clientsMap: make(map[string]*Client),
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// Run 启动Hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mutex.Lock()
			h.clients[client] = true
			h.clientsMap[client.UserID] = client
			h.mutex.Unlock()

			log.Printf("用户 %s 已连接", client.UserID)

			// 发送连接成功消息
			notification := models.WebSocketMessage{
				Type: "notification",
				Data: models.NotificationMessage{
					Type:    "connected",
					Message: "连接成功",
				},
			}
			if data, err := json.Marshal(notification); err == nil {
				select {
				case client.Send <- data:
				default:
					close(client.Send)
					delete(h.clients, client)
					delete(h.clientsMap, client.UserID)
				}
			}

		case client := <-h.unregister:
			h.mutex.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				delete(h.clientsMap, client.UserID)
				close(client.Send)
				log.Printf("用户 %s 已断开连接", client.UserID)
			}
			h.mutex.Unlock()

		case message := <-h.broadcast:
			h.mutex.RLock()
			for client := range h.clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(h.clients, client)
					delete(h.clientsMap, client.UserID)
				}
			}
			h.mutex.RUnlock()
		}
	}
}

// SendToUser 发送消息给指定用户
func (h *Hub) SendToUser(userID string, message []byte) error {
	h.mutex.RLock()
	client, exists := h.clientsMap[userID]
	h.mutex.RUnlock()

	if !exists {
		return nil // 用户不在线，静默忽略
	}

	select {
	case client.Send <- message:
		return nil
	default:
		// 发送失败，清理连接
		h.mutex.Lock()
		delete(h.clients, client)
		delete(h.clientsMap, userID)
		close(client.Send)
		h.mutex.Unlock()
		return nil
	}
}

// BroadcastMessage 广播消息给所有用户
func (h *Hub) BroadcastMessage(message []byte) {
	select {
	case h.broadcast <- message:
	default:
		// 广播通道满了，丢弃消息
	}
}

// GetOnlineUsers 获取在线用户列表
func (h *Hub) GetOnlineUsers() []string {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	users := make([]string, 0, len(h.clientsMap))
	for userID := range h.clientsMap {
		users = append(users, userID)
	}
	return users
}

// IsUserOnline 检查用户是否在线
func (h *Hub) IsUserOnline(userID string) bool {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	_, exists := h.clientsMap[userID]
	return exists
}

// GetClientCount 获取在线客户端数量
func (h *Hub) GetClientCount() int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	return len(h.clients)
}

// ServeWS 处理WebSocket连接
func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request, userID string) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket升级失败: %v", err)
		return
	}

	client := &Client{
		ID:     generateClientID(),
		UserID: userID,
		Conn:   conn,
		Send:   make(chan []byte, 256),
	}

	// 注册客户端
	h.register <- client

	// 启动客户端的读写协程
	go client.writePump()
	go client.readPump(h)
}

// readPump 处理从WebSocket连接读取消息
func (c *Client) readPump(hub *Hub) {
	defer func() {
		hub.unregister <- c
		c.Conn.Close()
	}()

	// 设置读取限制和超时
	c.Conn.SetReadLimit(512)
	c.Conn.SetPongHandler(func(string) error {
		return nil
	})

	for {
		_, _, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket错误: %v", err)
			}
			break
		}
	}
}

// writePump 处理向WebSocket连接写入消息
func (c *Client) writePump() {
	defer c.Conn.Close()

	for message := range c.Send {
		if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
			log.Printf("写入消息失败: %v", err)
			return
		}
	}

	// 通道关闭时发送关闭消息
	c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
}

// generateClientID 生成客户端ID
func generateClientID() string {
	// 简单的ID生成，生产环境应使用更复杂的方法
	return fmt.Sprintf("client_%d", time.Now().UnixNano())
}
