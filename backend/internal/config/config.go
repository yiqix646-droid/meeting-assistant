package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort  string
	GinMode     string
	DBHost      string
	DBPort      int
	DBUser      string
	DBPassword  string
	DBName      string
	StoragePath string

	FunASRAPIURL     string
	FunASRBatchSizeS int

	DashScopeAPIKey string
	QwenModel       string
	QwenBaseURL     string

	FFmpegPath string
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	_ = godotenv.Load("../.env")

	port, _ := strconv.Atoi(getEnv("DB_PORT", "1433"))
	funasrBatchSize, _ := strconv.Atoi(getEnv("FUNASR_BATCH_SIZE_S", "300"))

	cfg := &Config{
		ServerPort:       getEnv("SERVER_PORT", "8080"),
		GinMode:          getEnv("GIN_MODE", "debug"),
		DBHost:           getEnv("DB_HOST", "127.0.0.1"),
		DBPort:           port,
		DBUser:           getEnv("DB_USER", "sa"),
		DBPassword:       getEnv("DB_PASSWORD", "123456"),
		DBName:           getEnv("DB_NAME", "meeting_assistant"),
		StoragePath:      getEnv("STORAGE_PATH", "./storage"),
		FunASRAPIURL:     getEnv("FUNASR_API_URL", "http://127.0.0.1:8001"),
		FunASRBatchSizeS: funasrBatchSize,
		DashScopeAPIKey:  getEnv("DASHSCOPE_API_KEY", ""),
		QwenModel:        getEnv("QWEN_MODEL", "qwen-plus"),
		QwenBaseURL:      getEnv("QWEN_BASE_URL", "https://dashscope.aliyuncs.com/compatible-mode/v1"),
		FFmpegPath:       getEnv("FFMPEG_PATH", "ffmpeg"),
	}

	storagePath, err := filepath.Abs(cfg.StoragePath)
	if err != nil {
		return nil, fmt.Errorf("resolve STORAGE_PATH: %w", err)
	}
	cfg.StoragePath = storagePath

	return cfg, nil
}

func (c *Config) DSN() string {
	return fmt.Sprintf("sqlserver://%s:%s@%s:%d?database=%s&encrypt=disable",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
