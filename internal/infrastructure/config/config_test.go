package config

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// 保存原始环境变量
	originalPort := os.Getenv("SERVER_PORT")
	originalDSN := os.Getenv("DB_DSN")
	originalWorkers := os.Getenv("TASK_QUEUE_MAX_WORKERS")
	defer func() {
		os.Setenv("SERVER_PORT", originalPort)
		os.Setenv("DB_DSN", originalDSN)
		os.Setenv("TASK_QUEUE_MAX_WORKERS", originalWorkers)
	}()

	// 测试环境变量优先级
	t.Run("环境变量优先级最高", func(t *testing.T) {
		os.Setenv("SERVER_PORT", "9999")
		cfg := LoadConfig()
		if cfg.Server.Port != "9999" {
			t.Errorf("期望端口为 9999，实际为 %s", cfg.Server.Port)
		}
	})

	// 测试默认值
	t.Run("使用默认值", func(t *testing.T) {
		os.Unsetenv("SERVER_PORT")
		cfg := LoadConfig()
		if cfg.Server.Port != "8080" {
			t.Errorf("期望默认端口为 8080，实际为 %s", cfg.Server.Port)
		}
	})

	// 测试任务队列并发数配置
	t.Run("任务队列并发数配置", func(t *testing.T) {
		os.Setenv("TASK_QUEUE_MAX_WORKERS", "20")
		cfg := LoadConfig()
		if cfg.TaskQueue.MaxWorkers != 20 {
			t.Errorf("期望并发数为 20，实际为 %d", cfg.TaskQueue.MaxWorkers)
		}
	})

	// 测试任务队列并发数默认值
	t.Run("任务队列并发数默认值", func(t *testing.T) {
		os.Unsetenv("TASK_QUEUE_MAX_WORKERS")
		cfg := LoadConfig()
		if cfg.TaskQueue.MaxWorkers != 10 {
			t.Errorf("期望默认并发数为 10，实际为 %d", cfg.TaskQueue.MaxWorkers)
		}
	})
}

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		expected     string
	}{
		{
			name:         "环境变量存在",
			key:          "TEST_KEY",
			defaultValue: "default",
			envValue:     "custom",
			expected:     "custom",
		},
		{
			name:         "环境变量不存在",
			key:          "NONEXISTENT_KEY",
			defaultValue: "default",
			envValue:     "",
			expected:     "default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			}

			result := getEnv(tt.key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("期望 %s，实际 %s", tt.expected, result)
			}
		})
	}
}

func TestGetEnvAsInt(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue int
		envValue     string
		expected     int
	}{
		{
			name:         "有效的整数",
			key:          "TEST_INT",
			defaultValue: 10,
			envValue:     "20",
			expected:     20,
		},
		{
			name:         "无效的整数",
			key:          "TEST_INT",
			defaultValue: 10,
			envValue:     "invalid",
			expected:     10,
		},
		{
			name:         "空值使用默认值",
			key:          "TEST_INT",
			defaultValue: 10,
			envValue:     "",
			expected:     10,
		},
		{
			name:         "小于最小值",
			key:          "TEST_INT",
			defaultValue: 10,
			envValue:     "0",
			expected:     10,
		},
		{
			name:         "大于最大值",
			key:          "TEST_INT",
			defaultValue: 10,
			envValue:     "1001",
			expected:     10,
		},
		{
			name:         "边界值 - 最小",
			key:          "TEST_INT",
			defaultValue: 10,
			envValue:     "1",
			expected:     1,
		},
		{
			name:         "边界值 - 最大",
			key:          "TEST_INT",
			defaultValue: 10,
			envValue:     "1000",
			expected:     1000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
			} else {
				os.Unsetenv(tt.key)
			}
			defer os.Unsetenv(tt.key)

			result := getEnvAsInt(tt.key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("期望 %d，实际 %d", tt.expected, result)
			}
		})
	}
}
