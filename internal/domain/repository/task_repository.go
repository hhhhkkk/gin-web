package repository

import (
	"context"

	"github.com/hhhhkkk/gin-web/internal/domain/task"
)

// TaskRepository 任务仓储接口
type TaskRepository interface {
	// Save 保存任务（创建或更新）
	Save(ctx context.Context, task *task.Task) error

	// FindByID 根据 ID 查找任务
	FindByID(ctx context.Context, id uint) (*task.Task, error)

	// FindByFilepath 根据文件路径查找任务
	FindByFilepath(ctx context.Context, filepath string) (*task.Task, error)

	// FindAll 查询任务列表
	FindAll(ctx context.Context, query TaskQuery) ([]*task.Task, error)

	// Exists 检查任务是否存在
	Exists(ctx context.Context, filepath string) (bool, error)

	// FindStaleProcessingTasks 查找超过指定时间未更新的处理中任务
	// staleMinutes: 超过多少分钟视为陈旧
	// limit: 最多返回多少条
	FindStaleProcessingTasks(ctx context.Context, staleMinutes int, limit int) ([]*task.Task, error)

	// FindProcessingTaskIDs 查找所有处理中的任务 ID
	FindProcessingTaskIDs(ctx context.Context) ([]uint, error)
}

// TaskQuery 任务查询条件
type TaskQuery struct {
	Filepath string
	Filename string
	UID      int
	Status   *task.Status
	Page     int
	Size     int
}
