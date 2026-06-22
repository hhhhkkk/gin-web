package persistence

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/hhhhkkk/gin-web/internal/infrastructure/config"
	apperrors "github.com/hhhhkkk/gin-web/pkg/errors"
)

// Database 数据库连接管理
type Database struct {
	db  *gorm.DB
	rdb *redis.Client
}

// NewDatabase 创建数据库连接
func NewDatabase(cfg *config.Config) (*Database, error) {
	// 连接 MySQL
	db, err := gorm.Open(mysql.Open(cfg.Database.DSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", apperrors.ErrDatabaseConnection, err)
	}

	// 连接 Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// 测试 Redis 连接
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", apperrors.ErrRedisConnection, err)
	}

	// 自动迁移
	if err := db.AutoMigrate(&TaskPO{}); err != nil {
		return nil, fmt.Errorf("auto migrate failed: %w", err)
	}

	return &Database{
		db:  db,
		rdb: rdb,
	}, nil
}

// GetDB 获取数据库连接
func (d *Database) GetDB() *gorm.DB {
	return d.db
}

// GetRedis 获取 Redis 连接
func (d *Database) GetRedis() *redis.Client {
	return d.rdb
}

// Close 关闭所有连接
func (d *Database) Close() error {
	// 关闭 Redis
	if err := d.rdb.Close(); err != nil {
		return fmt.Errorf("close redis failed: %w", err)
	}

	// 关闭 MySQL
	sqlDB, err := d.db.DB()
	if err != nil {
		return fmt.Errorf("get sql.DB failed: %w", err)
	}
	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("close mysql failed: %w", err)
	}

	return nil
}
