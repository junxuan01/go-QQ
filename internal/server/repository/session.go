package repository

import (
	"sync"
	"time"

	"github.com/guoxiangwen/go-QQ/internal/models"
)

// MemorySessionRepository 内存实现的会话数据访问
type MemorySessionRepository struct {
	sessions map[string]*models.Session
	mutex    sync.RWMutex
}

// NewMemorySessionRepository 创建内存会话仓库
func NewMemorySessionRepository() SessionRepository {
	return &MemorySessionRepository{
		sessions: make(map[string]*models.Session),
	}
}

func (r *MemorySessionRepository) Create(session *models.Session) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	session.CreateAt = time.Now()
	r.sessions[session.ID] = session
	return nil
}

func (r *MemorySessionRepository) GetByToken(token string) (*models.Session, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	for _, session := range r.sessions {
		if session.Token == token {
			// 检查是否过期
			if time.Now().After(session.ExpireAt) {
				return nil, ErrSessionNotFound
			}
			return session, nil
		}
	}
	return nil, ErrSessionNotFound
}

func (r *MemorySessionRepository) GetByUserID(userID string) (*models.Session, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	for _, session := range r.sessions {
		if session.UserID == userID {
			// 检查是否过期
			if time.Now().After(session.ExpireAt) {
				return nil, ErrSessionNotFound
			}
			return session, nil
		}
	}
	return nil, ErrSessionNotFound
}

func (r *MemorySessionRepository) Update(session *models.Session) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, exists := r.sessions[session.ID]; !exists {
		return ErrSessionNotFound
	}

	r.sessions[session.ID] = session
	return nil
}

func (r *MemorySessionRepository) Delete(id string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, exists := r.sessions[id]; !exists {
		return ErrSessionNotFound
	}

	delete(r.sessions, id)
	return nil
}

func (r *MemorySessionRepository) DeleteExpired() error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	now := time.Now()
	for id, session := range r.sessions {
		if now.After(session.ExpireAt) {
			delete(r.sessions, id)
		}
	}
	return nil
}
