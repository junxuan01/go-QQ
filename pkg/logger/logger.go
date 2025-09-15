package logger

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// Logger 日志器接口
type Logger interface {
	Debug(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Error(msg string, args ...interface{})
}

// Level 日志级别
type Level int

const (
	DebugLevel Level = iota
	InfoLevel
	WarnLevel
	ErrorLevel
)

// SimpleLogger 简单日志器实现
type SimpleLogger struct {
	level  Level
	logger *log.Logger
}

// NewSimpleLogger 创建简单日志器
func NewSimpleLogger(level string, output string, filePath string) (Logger, error) {
	var logLevel Level
	switch level {
	case "debug":
		logLevel = DebugLevel
	case "info":
		logLevel = InfoLevel
	case "warn":
		logLevel = WarnLevel
	case "error":
		logLevel = ErrorLevel
	default:
		logLevel = InfoLevel
	}

	var logger *log.Logger
	if output == "file" {
		// 确保目录存在
		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			return nil, fmt.Errorf("创建日志目录失败: %w", err)
		}

		file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return nil, fmt.Errorf("打开日志文件失败: %w", err)
		}

		logger = log.New(file, "", log.LstdFlags|log.Lshortfile)
	} else {
		logger = log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile)
	}

	return &SimpleLogger{
		level:  logLevel,
		logger: logger,
	}, nil
}

func (l *SimpleLogger) Debug(msg string, args ...interface{}) {
	if l.level <= DebugLevel {
		l.logger.Printf("[DEBUG] "+msg, args...)
	}
}

func (l *SimpleLogger) Info(msg string, args ...interface{}) {
	if l.level <= InfoLevel {
		l.logger.Printf("[INFO] "+msg, args...)
	}
}

func (l *SimpleLogger) Warn(msg string, args ...interface{}) {
	if l.level <= WarnLevel {
		l.logger.Printf("[WARN] "+msg, args...)
	}
}

func (l *SimpleLogger) Error(msg string, args ...interface{}) {
	if l.level <= ErrorLevel {
		l.logger.Printf("[ERROR] "+msg, args...)
	}
}
