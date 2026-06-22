package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config 应用配置
type Config struct {
	Server    ServerConfig
	Database  DatabaseConfig
	Redis     RedisConfig
	TaskQueue TaskQueueConfig
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	DSN string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type TaskQueueConfig struct {
	MaxWorkers int // 最大并发数
}

// LoadConfig 加载配置
// 1. 尝试从 .env 文件加载（如果存在）
// 2. 从环境变量读取（优先级最高）
// 3. 使用默认值
func LoadConfig() *Config {
	// 尝试加载 .env 文件，如果文件不存在也不会报错
	if err := godotenv.Load(); err != nil {
		log.Println("未找到 .env 文件，将使用环境变量或默认配置")
	}

	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
		},
		Database: DatabaseConfig{
			DSN: getEnv("DB_DSN", "mini-blog:HMdkNy24PbtwSaNP@tcp(124.223.90.6:3333)/mini-blog?charset=utf8mb4&parseTime=True&loc=Local"),
		},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "124.223.90.6:63790"),
			Password: getEnv("REDIS_PASSWORD", "redis_hrQMsZ"),
			DB:       0,
		},
		TaskQueue: TaskQueueConfig{
			MaxWorkers: getEnvAsInt("TASK_QUEUE_MAX_WORKERS", 10),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		log.Printf("警告: 环境变量 %s 的值 '%s' 不是有效的整数，使用默认值 %d", key, valueStr, defaultValue)
		return defaultValue
	}

	// 验证范围（1-1000）
	if value < 1 {
		log.Printf("警告: %s 不能小于 1，使用默认值 %d", key, defaultValue)
		return defaultValue
	}
	if value > 1000 {
		log.Printf("警告: %s 不能大于 1000，使用默认值 %d", key, defaultValue)
		return defaultValue
	}

	return value
}
