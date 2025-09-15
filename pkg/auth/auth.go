package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// TokenManager JWT令牌管理器
type TokenManager struct {
	secret []byte
	issuer string
	expiry time.Duration
}

// NewTokenManager 创建令牌管理器
func NewTokenManager(secret, issuer string, expiry time.Duration) *TokenManager {
	return &TokenManager{
		secret: []byte(secret),
		issuer: issuer,
		expiry: expiry,
	}
}

// GenerateToken 生成JWT令牌
func (tm *TokenManager) GenerateToken(userID string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"user_id": userID,
		"iss":     tm.issuer,
		"exp":     now.Add(tm.expiry).Unix(),
		"iat":     now.Unix(),
		"nbf":     now.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(tm.secret)
}

// ValidateToken 验证JWT令牌
func (tm *TokenManager) ValidateToken(tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("意外的签名方法: %v", token.Header["alg"])
		}
		return tm.secret, nil
	})

	if err != nil {
		return "", fmt.Errorf("令牌解析失败: %w", err)
	}

	if !token.Valid {
		return "", fmt.Errorf("无效的令牌")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", fmt.Errorf("无效的令牌声明")
	}

	userID, ok := claims["user_id"].(string)
	if !ok {
		return "", fmt.Errorf("令牌中缺少用户ID")
	}

	return userID, nil
}

// HashPassword 密码哈希
func HashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("密码哈希失败: %w", err)
	}
	return string(hashedBytes), nil
}

// CheckPassword 验证密码
func CheckPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// GenerateSecureToken 生成安全令牌
func GenerateSecureToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("生成随机令牌失败: %w", err)
	}
	return hex.EncodeToString(bytes), nil
}

// GenerateUserID 生成用户ID
func GenerateUserID() (string, error) {
	return GenerateSecureToken(16)
}

// GenerateSessionID 生成会话ID
func GenerateSessionID() (string, error) {
	return GenerateSecureToken(32)
}
