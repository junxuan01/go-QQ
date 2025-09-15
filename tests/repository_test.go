package tests

import (
	"testing"
	"time"

	"github.com/guoxiangwen/go-QQ/internal/models"
	"github.com/guoxiangwen/go-QQ/internal/server/repository"
)

func TestUserRepository(t *testing.T) {
	repo := repository.NewMemoryUserRepository()

	// 测试创建用户
	user := &models.User{
		ID:       "test-user-1",
		Username: "testuser",
		Password: "hashedpassword",
		Nickname: "测试用户",
		Status:   "offline",
	}

	err := repo.Create(user)
	if err != nil {
		t.Fatalf("创建用户失败: %v", err)
	}

	// 测试根据ID获取用户
	retrievedUser, err := repo.GetByID("test-user-1")
	if err != nil {
		t.Fatalf("获取用户失败: %v", err)
	}

	if retrievedUser.Username != "testuser" {
		t.Errorf("期望用户名 'testuser', 得到 '%s'", retrievedUser.Username)
	}

	// 测试根据用户名获取用户
	userByUsername, err := repo.GetByUsername("testuser")
	if err != nil {
		t.Fatalf("根据用户名获取用户失败: %v", err)
	}

	if userByUsername.ID != "test-user-1" {
		t.Errorf("期望用户ID 'test-user-1', 得到 '%s'", userByUsername.ID)
	}

	// 测试重复用户名
	duplicateUser := &models.User{
		ID:       "test-user-2",
		Username: "testuser", // 重复用户名
		Password: "hashedpassword",
		Nickname: "重复用户",
		Status:   "offline",
	}

	err = repo.Create(duplicateUser)
	if err != repository.ErrUserExists {
		t.Errorf("期望错误 'ErrUserExists', 得到 %v", err)
	}

	// 测试更新用户
	user.Nickname = "更新后的昵称"
	err = repo.Update(user)
	if err != nil {
		t.Fatalf("更新用户失败: %v", err)
	}

	updatedUser, err := repo.GetByID("test-user-1")
	if err != nil {
		t.Fatalf("获取更新后的用户失败: %v", err)
	}

	if updatedUser.Nickname != "更新后的昵称" {
		t.Errorf("期望昵称 '更新后的昵称', 得到 '%s'", updatedUser.Nickname)
	}

	// 测试获取用户列表
	users, err := repo.List()
	if err != nil {
		t.Fatalf("获取用户列表失败: %v", err)
	}

	if len(users) != 1 {
		t.Errorf("期望用户数量 1, 得到 %d", len(users))
	}

	// 测试删除用户
	err = repo.Delete("test-user-1")
	if err != nil {
		t.Fatalf("删除用户失败: %v", err)
	}

	_, err = repo.GetByID("test-user-1")
	if err != repository.ErrUserNotFound {
		t.Errorf("期望错误 'ErrUserNotFound', 得到 %v", err)
	}
}

func TestMessageRepository(t *testing.T) {
	repo := repository.NewMemoryMessageRepository()

	// 测试创建消息
	message := &models.Message{
		ID:         "test-message-1",
		FromUserID: "user-1",
		ToUserID:   "user-2",
		Content:    "Hello, World!",
		Type:       "text",
		Status:     "sent",
		CreateAt:   time.Now(),
	}

	err := repo.Create(message)
	if err != nil {
		t.Fatalf("创建消息失败: %v", err)
	}

	// 测试根据ID获取消息
	retrievedMessage, err := repo.GetByID("test-message-1")
	if err != nil {
		t.Fatalf("获取消息失败: %v", err)
	}

	if retrievedMessage.Content != "Hello, World!" {
		t.Errorf("期望消息内容 'Hello, World!', 得到 '%s'", retrievedMessage.Content)
	}

	// 测试根据用户ID获取消息
	messages, err := repo.GetByUserID("user-1", 10, 0)
	if err != nil {
		t.Fatalf("根据用户ID获取消息失败: %v", err)
	}

	if len(messages) != 1 {
		t.Errorf("期望消息数量 1, 得到 %d", len(messages))
	}

	// 测试更新消息状态
	message.Status = "read"
	err = repo.Update(message)
	if err != nil {
		t.Fatalf("更新消息失败: %v", err)
	}

	updatedMessage, err := repo.GetByID("test-message-1")
	if err != nil {
		t.Fatalf("获取更新后的消息失败: %v", err)
	}

	if updatedMessage.Status != "read" {
		t.Errorf("期望消息状态 'read', 得到 '%s'", updatedMessage.Status)
	}

	// 测试删除消息
	err = repo.Delete("test-message-1")
	if err != nil {
		t.Fatalf("删除消息失败: %v", err)
	}

	_, err = repo.GetByID("test-message-1")
	if err != repository.ErrMessageNotFound {
		t.Errorf("期望错误 'ErrMessageNotFound', 得到 %v", err)
	}
}
