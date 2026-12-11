// Package config 负责从环境变量读取运行时配置。
package config

import (
	"os"
	"path/filepath"
	"strconv"
)

// Config 是应用运行时配置。
type Config struct {
	Port       string // HTTP 监听端口，环境变量 PORT，默认 8080
	DBPath     string // SQLite 数据库文件路径，环境变量 DB_PATH
	MaxUploadM int64  // Excel 上传大小上限（MB），环境变量 MAX_UPLOAD_MB
}

// Load 读取配置；所有配置项都有合理默认值，保证开箱即用。
func Load() Config {
	return Config{
		Port:       envOr("PORT", "8080"),
		DBPath:     envOr("DB_PATH", defaultDBPath()),
		MaxUploadM: int64(envIntOr("MAX_UPLOAD_MB", 10)),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envIntOr(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

// defaultDBPath 把数据库放在可执行文件同目录，便于单文件部署。
func defaultDBPath() string {
	exe, err := os.Executable()
	if err == nil {
		dir := filepath.Dir(exe)
		if dir != "" {
			return filepath.Join(dir, "data", "exam.db")
		}
	}
	return filepath.Join("data", "exam.db")
}
