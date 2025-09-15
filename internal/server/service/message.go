package service

import (
	"fmt"
	"time"

	"github.com/guoxiangwen/go-QQ/internal/models"
	"github.com/guoxiangwen/go-QQ/internal/server/repository"
)

// MessageService 消息服务接口
type MessageService interface {
	SendMessage(req *models.SendMessageRequest, fromUserID string) (*models.Message, error)
	GetMessageHistory(userID string, otherUserID string, limit, offset int) ([]*models.Message, error)
	GetRoomMessages(roomID string, limit, offset int) ([]*models.Message, error)
	MarkAsRead(messageID string, userID string) error
}

// messageService 消息服务实现
type messageService struct {
	messageRepo repository.MessageRepository
	userRepo    repository.UserRepository
}

// NewMessageService 创建消息服务
func NewMessageService(messageRepo repository.MessageRepository, userRepo repository.UserRepository) MessageService {
	return &messageService{
		messageRepo: messageRepo,
		userRepo:    userRepo,
	}
}

func (s *messageService) SendMessage(req *models.SendMessageRequest, fromUserID string) (*models.Message, error) {
	// 验证发送者存在
	_, err := s.userRepo.GetByID(fromUserID)
	if err != nil {
		return nil, fmt.Errorf("发送者不存在: %w", err)
	}

	// 如果是私聊，验证接收者存在
	if req.ToUserID != "" {
		_, err := s.userRepo.GetByID(req.ToUserID)
		if err != nil {
			return nil, fmt.Errorf("接收者不存在: %w", err)
		}
	}

	// 创建消息
	message := &models.Message{
		ID:         generateID(),
		FromUserID: fromUserID,
		ToUserID:   req.ToUserID,
		RoomID:     req.RoomID,
		Content:    req.Content,
		Type:       req.Type,
		Status:     "sent",
		CreateAt:   time.Now(),
	}

	if err := s.messageRepo.Create(message); err != nil {
		return nil, fmt.Errorf("保存消息失败: %w", err)
	}

	return message, nil
}

func (s *messageService) GetMessageHistory(userID string, otherUserID string, limit, offset int) ([]*models.Message, error) {
	// 验证用户存在
	_, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("用户不存在: %w", err)
	}

	_, err = s.userRepo.GetByID(otherUserID)
	if err != nil {
		return nil, fmt.Errorf("对方用户不存在: %w", err)
	}

	// 获取用户相关的消息
	messages, err := s.messageRepo.GetByUserID(userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("获取消息历史失败: %w", err)
	}

	// 过滤出与指定用户的对话
	var filteredMessages []*models.Message
	for _, message := range messages {
		if (message.FromUserID == userID && message.ToUserID == otherUserID) ||
			(message.FromUserID == otherUserID && message.ToUserID == userID) {
			filteredMessages = append(filteredMessages, message)
		}
	}

	return filteredMessages, nil
}

func (s *messageService) GetRoomMessages(roomID string, limit, offset int) ([]*models.Message, error) {
	messages, err := s.messageRepo.GetByRoomID(roomID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("获取房间消息失败: %w", err)
	}

	return messages, nil
}

func (s *messageService) MarkAsRead(messageID string, userID string) error {
	message, err := s.messageRepo.GetByID(messageID)
	if err != nil {
		return fmt.Errorf("消息不存在: %w", err)
	}

	// 只有消息接收者才能标记为已读
	if message.ToUserID != userID {
		return fmt.Errorf("无权限标记此消息为已读")
	}

	message.Status = "read"
	if err := s.messageRepo.Update(message); err != nil {
		return fmt.Errorf("更新消息状态失败: %w", err)
	}

	return nil
}
