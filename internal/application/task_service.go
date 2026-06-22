package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/hhhhkkk/gin-web/internal/domain/repository"
	"github.com/hhhhkkk/gin-web/internal/domain/task"
	"github.com/hhhhkkk/gin-web/internal/infrastructure/persistence"
	apperrors "github.com/hhhhkkk/gin-web/pkg/errors"
)

// CreateTaskCommand 创建任务命令
type CreateTaskCommand struct {
	Filename string
	Filepath string
	UID      int
}

// ListTaskQuery 查询任务列表
type ListTaskQuery struct {
	Filename string
	Filepath string
	UID      int
	Status   *task.Status
	Page     int
	Size     int
}

// TaskDTO 任务数据传输对象
type TaskDTO struct {
	ID        uint          `json:"id"`
	Filename  string        `json:"filename"`
	Filepath  string        `json:"filepath"`
	UID       int           `json:"uid"`
	Status    string        `json:"status"`
	StatusInt int           `json:"status_int"`
	Info      task.TaskInfo `json:"info"`
	CreatedAt int64         `json:"created_at"`
	UpdatedAt int64         `json:"updated_at"`
}

// TaskService 任务应用服务
type TaskService struct {
	taskRepo  repository.TaskRepository
	taskQueue *persistence.TaskQueue
}

// NewTaskService 创建任务服务
func NewTaskService(taskRepo repository.TaskRepository, taskQueue *persistence.TaskQueue) *TaskService {
	return &TaskService{
		taskRepo:  taskRepo,
		taskQueue: taskQueue,
	}
}

// CreateTask 创建任务
func (s *TaskService) CreateTask(ctx context.Context, cmd CreateTaskCommand) (*TaskDTO, error) {
	// 检查任务是否已存在
	exists, err := s.taskRepo.Exists(ctx, cmd.Filepath)
	if err != nil {
		return nil, fmt.Errorf("check task exists failed: %w", err)
	}
	if exists {
		// 如果已存在，返回现有任务
		existingTask, err := s.taskRepo.FindByFilepath(ctx, cmd.Filepath)
		if err != nil {
			return nil, fmt.Errorf("find existing task failed: %w", err)
		}
		return s.toDTO(existingTask), nil
	}

	// 创建新任务
	newTask, err := task.NewTask(cmd.Filename, cmd.Filepath, cmd.UID)
	if err != nil {
		return nil, fmt.Errorf("create task domain failed: %w", err)
	}

	// 保存到数据库
	if err := s.taskRepo.Save(ctx, newTask); err != nil {
		return nil, fmt.Errorf("save task failed: %w", err)
	}

	// 重新查询获取 ID（因为 ID 是数据库生成的）
	savedTask, err := s.taskRepo.FindByFilepath(ctx, cmd.Filepath)
	if err != nil {
		return nil, fmt.Errorf("find saved task failed: %w", err)
	}

	// 添加到任务队列
	if err := s.taskQueue.AddTask(savedTask.ID()); err != nil {
		// 队列添加失败不影响任务创建
		fmt.Printf("Warning: add task to queue failed: %v\n", err)
	}

	return s.toDTO(savedTask), nil
}

// ListTasks 查询任务列表
func (s *TaskService) ListTasks(ctx context.Context, query ListTaskQuery) ([]TaskDTO, error) {
	// 参数校验
	if query.Page < 1 {
		query.Page = 1
	}
	if query.Size < 1 {
		query.Size = 10
	}
	if query.Size > 100 {
		query.Size = 100 // 限制最大查询数量
	}

	// 查询任务
	tasks, err := s.taskRepo.FindAll(ctx, repository.TaskQuery{
		Filepath: query.Filepath,
		Filename: query.Filename,
		UID:      query.UID,
		Status:   query.Status,
		Page:     query.Page,
		Size:     query.Size,
	})
	if err != nil {
		return nil, fmt.Errorf("find tasks failed: %w", err)
	}

	// 转换为 DTO
	dtos := make([]TaskDTO, len(tasks))
	for i, t := range tasks {
		dtos[i] = *s.toDTO(t)
	}
	return dtos, nil
}

// GetTaskByID 根据 ID 获取任务
func (s *TaskService) GetTaskByID(ctx context.Context, id uint) (*TaskDTO, error) {
	if id == 0 {
		return nil, apperrors.ErrInvalidRequest
	}

	t, err := s.taskRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, apperrors.ErrTaskNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("find task by id failed: %w", err)
	}

	return s.toDTO(t), nil
}

// CancelTask 取消任务（将处理中的任务标记为错误）
func (s *TaskService) CancelTask(ctx context.Context, id uint) error {
	t, err := s.taskRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("find task failed: %w", err)
	}

	// 只能取消处理中的任务
	if !t.Status().IsProcessing() {
		return fmt.Errorf("task is not processing, cannot cancel")
	}

	// 设置错误信息并转为错误状态
	t.SetError("用户取消任务")
	if err := t.TransitionTo(task.StatusError); err != nil {
		return fmt.Errorf("transition to error status failed: %w", err)
	}

	// 保存
	if err := s.taskRepo.Save(ctx, t); err != nil {
		return fmt.Errorf("save task failed: %w", err)
	}

	return nil
}

// RetryTask 重试失败的任务
func (s *TaskService) RetryTask(ctx context.Context, id uint) error {
	t, err := s.taskRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("find task failed: %w", err)
	}

	// 只能重试失败的任务
	if t.Status() != task.StatusError {
		return fmt.Errorf("task is not in error status, cannot retry")
	}

	// 重置为等待状态
	// 创建新任务来替代（保留原有信息）
	newTask, err := task.NewTask(t.Filename(), t.Filepath(), t.UID())
	if err != nil {
		return fmt.Errorf("create retry task failed: %w", err)
	}

	// 保存（会覆盖原任务，因为 filepath 唯一）
	if err := s.taskRepo.Save(ctx, newTask); err != nil {
		return fmt.Errorf("save retry task failed: %w", err)
	}

	// 重新查询获取 ID
	savedTask, err := s.taskRepo.FindByFilepath(ctx, newTask.Filepath())
	if err != nil {
		return fmt.Errorf("find retry task failed: %w", err)
	}

	// 添加到队列
	if err := s.taskQueue.AddTask(savedTask.ID()); err != nil {
		return fmt.Errorf("add retry task to queue failed: %w", err)
	}

	return nil
}

// toDTO 将领域对象转换为 DTO
func (s *TaskService) toDTO(t *task.Task) *TaskDTO {
	return &TaskDTO{
		ID:        t.ID(),
		Filename:  t.Filename(),
		Filepath:  t.Filepath(),
		UID:       t.UID(),
		Status:    t.Status().String(),
		StatusInt: int(t.Status()),
		Info:      t.Info(),
		CreatedAt: t.CreatedAt().Unix(),
		UpdatedAt: t.UpdatedAt().Unix(),
	}
}
