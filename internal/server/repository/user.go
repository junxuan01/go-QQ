package repository

import (
	"errors"
	"sync"
	"time"

	"github.com/guoxiangwen/go-QQ/internal/models"
)

var (
	ErrUserNotFound    = errors.New("用户不存在")
	ErrUserExists      = errors.New("用户已存在")
	ErrInvalidPassword = errors.New("密码错误")
	ErrMessageNotFound = errors.New("消息不存在")
	ErrSessionNotFound = errors.New("会话不存在")
	ErrRoomNotFound    = errors.New("房间不存在")
)

// UserRepository 用户数据访问接口
type UserRepository interface {
	Create(user *models.User) error
	GetByID(id string) (*models.User, error)
	GetByUsername(username string) (*models.User, error)
	Update(user *models.User) error
	Delete(id string) error
	List() ([]*models.User, error)
}

// MessageRepository 消息数据访问接口
type MessageRepository interface {
	Create(message *models.Message) error
	GetByID(id string) (*models.Message, error)
	GetByUserID(userID string, limit, offset int) ([]*models.Message, error)
	GetByRoomID(roomID string, limit, offset int) ([]*models.Message, error)
	Update(message *models.Message) error
	Delete(id string) error
}

// SessionRepository 会话数据访问接口
type SessionRepository interface {
	Create(session *models.Session) error
	GetByToken(token string) (*models.Session, error)
	GetByUserID(userID string) (*models.Session, error)
	Update(session *models.Session) error
	Delete(id string) error
	DeleteExpired() error
}

// RoomRepository 房间数据访问接口
type RoomRepository interface {
	Create(room *models.Room) error
	GetByID(id string) (*models.Room, error)
	GetByUserID(userID string) ([]*models.Room, error)
	Update(room *models.Room) error
	Delete(id string) error
	AddMember(roomID, userID string) error
	RemoveMember(roomID, userID string) error
}

// MemoryUserRepository 内存实现的用户数据访问
type MemoryUserRepository struct {
	users map[string]*models.User
	mutex sync.RWMutex
}

// NewMemoryUserRepository 创建内存用户仓库
func NewMemoryUserRepository() UserRepository {
	return &MemoryUserRepository{
		users: make(map[string]*models.User),
	}
}

func (r *MemoryUserRepository) Create(user *models.User) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	// 检查用户名是否已存在
	for _, u := range r.users {
		if u.Username == user.Username {
			return ErrUserExists
		}
	}

	user.CreateAt = time.Now()
	user.UpdateAt = time.Now()
	r.users[user.ID] = user
	return nil
}

func (r *MemoryUserRepository) GetByID(id string) (*models.User, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (r *MemoryUserRepository) GetByUsername(username string) (*models.User, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	for _, user := range r.users {
		if user.Username == username {
			return user, nil
		}
	}
	return nil, ErrUserNotFound
}

func (r *MemoryUserRepository) Update(user *models.User) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, exists := r.users[user.ID]; !exists {
		return ErrUserNotFound
	}

	user.UpdateAt = time.Now()
	r.users[user.ID] = user
	return nil
}

func (r *MemoryUserRepository) Delete(id string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, exists := r.users[id]; !exists {
		return ErrUserNotFound
	}

	delete(r.users, id)
	return nil
}

func (r *MemoryUserRepository) List() ([]*models.User, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	users := make([]*models.User, 0, len(r.users))
	for _, user := range r.users {
		users = append(users, user)
	}
	return users, nil
}
