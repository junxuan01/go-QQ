package repository

import (
	"sync"
	"time"

	"github.com/guoxiangwen/go-QQ/internal/models"
)

// MemoryMessageRepository 内存实现的消息数据访问
type MemoryMessageRepository struct {
	messages map[string]*models.Message
	mutex    sync.RWMutex
}

// NewMemoryMessageRepository 创建内存消息仓库
func NewMemoryMessageRepository() MessageRepository {
	return &MemoryMessageRepository{
		messages: make(map[string]*models.Message),
	}
}

func (r *MemoryMessageRepository) Create(message *models.Message) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	message.CreateAt = time.Now()
	r.messages[message.ID] = message
	return nil
}

func (r *MemoryMessageRepository) GetByID(id string) (*models.Message, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	message, exists := r.messages[id]
	if !exists {
		return nil, ErrMessageNotFound
	}
	return message, nil
}

func (r *MemoryMessageRepository) GetByUserID(userID string, limit, offset int) ([]*models.Message, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var messages []*models.Message
	for _, message := range r.messages {
		if message.FromUserID == userID || message.ToUserID == userID {
			messages = append(messages, message)
		}
	}

	// 简单的分页处理
	start := offset
	if start > len(messages) {
		start = len(messages)
	}

	end := start + limit
	if end > len(messages) {
		end = len(messages)
	}

	return messages[start:end], nil
}

func (r *MemoryMessageRepository) GetByRoomID(roomID string, limit, offset int) ([]*models.Message, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var messages []*models.Message
	for _, message := range r.messages {
		if message.RoomID == roomID {
			messages = append(messages, message)
		}
	}

	// 简单的分页处理
	start := offset
	if start > len(messages) {
		start = len(messages)
	}

	end := start + limit
	if end > len(messages) {
		end = len(messages)
	}

	return messages[start:end], nil
}

func (r *MemoryMessageRepository) Update(message *models.Message) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, exists := r.messages[message.ID]; !exists {
		return ErrMessageNotFound
	}

	r.messages[message.ID] = message
	return nil
}

func (r *MemoryMessageRepository) Delete(id string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, exists := r.messages[id]; !exists {
		return ErrMessageNotFound
	}

	delete(r.messages, id)
	return nil
}
