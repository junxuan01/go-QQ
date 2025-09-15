package config

import (
	"os"
	"strconv"
	"time"
)

// Config 应用程序配置
type Config struct {
	Server   ServerConfig   `json:"server"`
	Database DatabaseConfig `json:"database"`
	JWT      JWTConfig      `json:"jwt"`
	Logger   LoggerConfig   `json:"logger"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host         string        `json:"host"`          // 服务器地址
	Port         int           `json:"port"`          // 服务器端口
	ReadTimeout  time.Duration `json:"read_timeout"`  // 读取超时
	WriteTimeout time.Duration `json:"write_timeout"` // 写入超时
	IdleTimeout  time.Duration `json:"idle_timeout"`  // 空闲超时
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Type     string `json:"type"`      // 数据库类型：memory, sqlite, mysql, postgres
	Host     string `json:"host"`      // 数据库地址
	Port     int    `json:"port"`      // 数据库端口
	Username string `json:"username"`  // 用户名
	Password string `json:"password"`  // 密码
	Database string `json:"database"`  // 数据库名
	FilePath string `json:"file_path"` // SQLite文件路径（仅SQLite使用）
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret    string        `json:"secret"`     // JWT密钥
	ExpireDur time.Duration `json:"expire_dur"` // 过期时间
	Issuer    string        `json:"issuer"`     // 发行者
}

// LoggerConfig 日志配置
type LoggerConfig struct {
	Level    string `json:"level"`     // 日志级别：debug, info, warn, error
	Format   string `json:"format"`    // 日志格式：text, json
	Output   string `json:"output"`    // 输出方式：stdout, file
	FilePath string `json:"file_path"` // 日志文件路径（仅文件输出使用）
}

// LoadConfig 加载配置
func LoadConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host:         getEnv("SERVER_HOST", "localhost"),
			Port:         getEnvAsInt("SERVER_PORT", 8080),
			ReadTimeout:  getEnvAsDuration("READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getEnvAsDuration("WRITE_TIMEOUT", 30*time.Second),
			IdleTimeout:  getEnvAsDuration("IDLE_TIMEOUT", 120*time.Second),
		},
		Database: DatabaseConfig{
			Type:     getEnv("DB_TYPE", "memory"),
			Host:     getEnv("DB_HOST", ""),
			Port:     getEnvAsInt("DB_PORT", 0),
			Username: getEnv("DB_USERNAME", ""),
			Password: getEnv("DB_PASSWORD", ""),
			Database: getEnv("DB_DATABASE", ""),
			FilePath: getEnv("DB_FILE_PATH", "go-qq.db"),
		},
		JWT: JWTConfig{
			Secret:    getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
			ExpireDur: getEnvAsDuration("JWT_EXPIRE_DUR", 24*time.Hour),
			Issuer:    getEnv("JWT_ISSUER", "go-qq"),
		},
		Logger: LoggerConfig{
			Level:    getEnv("LOG_LEVEL", "info"),
			Format:   getEnv("LOG_FORMAT", "text"),
			Output:   getEnv("LOG_OUTPUT", "stdout"),
			FilePath: getEnv("LOG_FILE_PATH", "logs/app.log"),
		},
	}
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt 获取整数类型环境变量，如果不存在或转换失败则返回默认值
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

// getEnvAsDuration 获取时间间隔类型环境变量，如果不存在或转换失败则返回默认值
func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
