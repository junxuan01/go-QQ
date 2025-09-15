package service

import (
	"crypto/rand"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/guoxiangwen/go-QQ/internal/config"
	"github.com/guoxiangwen/go-QQ/internal/models"
	"github.com/guoxiangwen/go-QQ/internal/server/repository"
)

// UserService 用户服务接口
type UserService interface {
	Register(req *models.RegisterRequest) (*models.User, error)
	Login(req *models.LoginRequest) (*models.AuthResponse, error)
	GetProfile(userID string) (*models.User, error)
	UpdateProfile(user *models.User) error
	GetOnlineUsers() ([]*models.User, error)
	ValidateToken(tokenString string) (*models.User, error)
}

// userService 用户服务实现
type userService struct {
	userRepo    repository.UserRepository
	sessionRepo repository.SessionRepository
	config      *config.Config
}

// NewUserService 创建用户服务
func NewUserService(userRepo repository.UserRepository, sessionRepo repository.SessionRepository, cfg *config.Config) UserService {
	return &userService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		config:      cfg,
	}
}

func (s *userService) Register(req *models.RegisterRequest) (*models.User, error) {
	// 检查用户名是否已存在
	if _, err := s.userRepo.GetByUsername(req.Username); err == nil {
		return nil, repository.ErrUserExists
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	// 创建用户
	user := &models.User{
		ID:       generateID(),
		Username: req.Username,
		Password: string(hashedPassword),
		Nickname: req.Nickname,
		Status:   "offline",
		CreateAt: time.Now(),
		UpdateAt: time.Now(),
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("创建用户失败: %w", err)
	}

	// 清除密码字段
	user.Password = ""
	return user, nil
}

func (s *userService) Login(req *models.LoginRequest) (*models.AuthResponse, error) {
	// 查找用户
	user, err := s.userRepo.GetByUsername(req.Username)
	if err != nil {
		return nil, repository.ErrUserNotFound
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, repository.ErrInvalidPassword
	}

	// 生成JWT令牌
	token, err := s.generateJWT(user.ID)
	if err != nil {
		return nil, fmt.Errorf("生成令牌失败: %w", err)
	}

	// 更新用户状态为在线
	user.Status = "online"
	user.UpdateAt = time.Now()
	if err := s.userRepo.Update(user); err != nil {
		return nil, fmt.Errorf("更新用户状态失败: %w", err)
	}

	// 创建会话
	session := &models.Session{
		ID:       generateID(),
		UserID:   user.ID,
		Token:    token,
		ExpireAt: time.Now().Add(s.config.JWT.ExpireDur),
		CreateAt: time.Now(),
	}

	if err := s.sessionRepo.Create(session); err != nil {
		return nil, fmt.Errorf("创建会话失败: %w", err)
	}

	// 清除密码字段
	user.Password = ""

	return &models.AuthResponse{
		Token:    token,
		User:     user,
		ExpireAt: session.ExpireAt.Unix(),
	}, nil
}

func (s *userService) GetProfile(userID string) (*models.User, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	// 清除密码字段
	user.Password = ""
	return user, nil
}

func (s *userService) UpdateProfile(user *models.User) error {
	// 如果有新密码，进行加密
	if user.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("密码加密失败: %w", err)
		}
		user.Password = string(hashedPassword)
	}

	user.UpdateAt = time.Now()
	return s.userRepo.Update(user)
}

func (s *userService) GetOnlineUsers() ([]*models.User, error) {
	users, err := s.userRepo.List()
	if err != nil {
		return nil, err
	}

	var onlineUsers []*models.User
	for _, user := range users {
		if user.Status == "online" {
			// 清除密码字段
			user.Password = ""
			onlineUsers = append(onlineUsers, user)
		}
	}

	return onlineUsers, nil
}

func (s *userService) ValidateToken(tokenString string) (*models.User, error) {
	// 解析JWT令牌
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("意外的签名方法: %v", token.Header["alg"])
		}
		return []byte(s.config.JWT.Secret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("令牌解析失败: %w", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("无效的令牌")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("无效的令牌声明")
	}

	userID, ok := claims["user_id"].(string)
	if !ok {
		return nil, fmt.Errorf("令牌中缺少用户ID")
	}

	// 查找用户
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	// 清除密码字段
	user.Password = ""
	return user, nil
}

// generateJWT 生成JWT令牌
func (s *userService) generateJWT(userID string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"iss":     s.config.JWT.Issuer,
		"exp":     time.Now().Add(s.config.JWT.ExpireDur).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWT.Secret))
}

// generateID 生成唯一ID
func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}
