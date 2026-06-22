package persistence

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/hhhhkkk/gin-web/internal/domain/repository"
	"github.com/hhhhkkk/gin-web/internal/domain/task"
	apperrors "github.com/hhhhkkk/gin-web/pkg/errors"
)

// TaskRepositoryImpl 任务仓储实现
type TaskRepositoryImpl struct {
	db *gorm.DB
}

// NewTaskRepository 创建任务仓储
func NewTaskRepository(database *Database) repository.TaskRepository {
	return &TaskRepositoryImpl{
		db: database.GetDB(),
	}
}

// Save 保存任务
func (r *TaskRepositoryImpl) Save(ctx context.Context, t *task.Task) error {
	infoJSON, err := t.InfoJSON()
	if err != nil {
		return fmt.Errorf("marshal task info failed: %w", err)
	}

	po := &TaskPO{
		ID:        t.ID(),
		Filename:  t.Filename(),
		Filepath:  t.Filepath(),
		Uid:       t.UID(),
		Status:    StatusEnum(t.Status()),
		Info:      infoJSON,
		CreatedAt: t.CreatedAt().UnixMilli(),
		UpdatedAt: t.UpdatedAt().UnixMilli(),
	}

	var dbErr error
	if po.ID == 0 {
		// 创建新记录
		dbErr = r.db.WithContext(ctx).Create(po).Error
	} else {
		// 更新现有记录
		dbErr = r.db.WithContext(ctx).Save(po).Error
	}

	if dbErr != nil {
		return fmt.Errorf("%w: %v", apperrors.ErrRepositoryOperation, dbErr)
	}
	return nil
}

// FindByID 根据 ID 查找任务
func (r *TaskRepositoryImpl) FindByID(ctx context.Context, id uint) (*task.Task, error) {
	var po TaskPO
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&po).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrTaskNotFound
		}
		return nil, fmt.Errorf("%w: %v", apperrors.ErrRepositoryOperation, err)
	}
	return r.toDomain(&po)
}

// FindByFilepath 根据文件路径查找任务
func (r *TaskRepositoryImpl) FindByFilepath(ctx context.Context, filepath string) (*task.Task, error) {
	var po TaskPO
	err := r.db.WithContext(ctx).Where("filepath = ?", filepath).First(&po).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrTaskNotFound
		}
		return nil, fmt.Errorf("%w: %v", apperrors.ErrRepositoryOperation, err)
	}
	return r.toDomain(&po)
}

// FindAll 查询任务列表
func (r *TaskRepositoryImpl) FindAll(ctx context.Context, query repository.TaskQuery) ([]*task.Task, error) {
	var pos []TaskPO

	db := r.db.WithContext(ctx).Model(&TaskPO{})

	// 构建查询条件
	if query.Filepath != "" {
		db = db.Where("filepath = ?", query.Filepath)
	}
	if query.Filename != "" {
		db = db.Where("filename LIKE ?", "%"+query.Filename+"%")
	}
	if query.UID > 0 {
		db = db.Where("uid = ?", query.UID)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}

	// 分页
	if query.Page > 0 && query.Size > 0 {
		offset := (query.Page - 1) * query.Size
		db = db.Offset(offset).Limit(query.Size)
	}

	err := db.Order("updated_at DESC").Find(&pos).Error
	if err != nil {
		return nil, fmt.Errorf("%w: %v", apperrors.ErrRepositoryOperation, err)
	}

	tasks := make([]*task.Task, 0, len(pos))
	for _, po := range pos {
		t, err := r.toDomain(&po)
		if err != nil {
			// 跳过无法转换的任务
			continue
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// Exists 检查任务是否存在
func (r *TaskRepositoryImpl) Exists(ctx context.Context, filepath string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&TaskPO{}).Where("filepath = ?", filepath).Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("%w: %v", apperrors.ErrRepositoryOperation, err)
	}
	return count > 0, nil
}

// FindStaleProcessingTasks 查找超过指定时间未更新的处理中任务
func (r *TaskRepositoryImpl) FindStaleProcessingTasks(ctx context.Context, staleMinutes int, limit int) ([]*task.Task, error) {
	var pos []TaskPO

	// 计算陈旧时间点（当前时间 - staleMinutes）
	staleTime := time.Now().Add(-time.Duration(staleMinutes) * time.Minute).UnixMilli()

	// 查询处于处理中状态（1-4）且更新时间早于陈旧时间点的任务
	err := r.db.WithContext(ctx).
		Where("status IN ?", []int{
			int(task.StatusRunning),
			int(task.StatusParsing),
			int(task.StatusFindAnswer),
			int(task.StatusSaving),
		}).
		Where("updated_at < ?", staleTime).
		Order("updated_at ASC"). // 最旧的优先
		Limit(limit).
		Find(&pos).Error

	if err != nil {
		return nil, fmt.Errorf("%w: %v", apperrors.ErrRepositoryOperation, err)
	}

	tasks := make([]*task.Task, 0, len(pos))
	for _, po := range pos {
		t, err := r.toDomain(&po)
		if err != nil {
			// 跳过无法转换的任务
			continue
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// FindProcessingTaskIDs 查找所有处理中的任务 ID
func (r *TaskRepositoryImpl) FindProcessingTaskIDs(ctx context.Context) ([]uint, error) {
	var ids []uint

	err := r.db.WithContext(ctx).
		Model(&TaskPO{}).
		Where("status IN ?", []int{
			int(task.StatusRunning),
			int(task.StatusParsing),
			int(task.StatusFindAnswer),
			int(task.StatusSaving),
		}).
		Pluck("id", &ids).Error

	if err != nil {
		return nil, fmt.Errorf("%w: %v", apperrors.ErrRepositoryOperation, err)
	}

	return ids, nil
}

// toDomain 将 PO 转换为领域对象
func (r *TaskRepositoryImpl) toDomain(po *TaskPO) (*task.Task, error) {
	return task.Reconstitute(
		po.ID,
		po.Filename,
		po.Filepath,
		po.Uid,
		task.Status(po.Status),
		po.Info,
		time.UnixMilli(po.CreatedAt),
		time.UnixMilli(po.UpdatedAt),
	)
}
