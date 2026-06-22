package persistence

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/redis/go-redis/v9"

	"github.com/hhhhkkk/gin-web/internal/domain/repository"
)

const (
	delayQueue   = "task:delay"
	runningQueue = "task:running"
)

// TaskQueue 任务队列管理
type TaskQueue struct {
	taskRepo     repository.TaskRepository
	taskExecutor *TaskExecutor
	redis        *redis.Client
	pool         chan uint
	wg           sync.WaitGroup
	ctx          context.Context
	cancel       context.CancelFunc
	maxPool      int
}

// NewTaskQueue 创建任务队列
func NewTaskQueue(database *Database, taskRepo repository.TaskRepository, maxPool int) *TaskQueue {
	ctx, cancel := context.WithCancel(context.Background())

	if maxPool <= 0 {
		maxPool = 10 // 默认并发数
	}

	taskExecutor := NewTaskExecutor(taskRepo)

	tq := &TaskQueue{
		taskRepo:     taskRepo,
		taskExecutor: taskExecutor,
		redis:        database.GetRedis(),
		pool:         make(chan uint, maxPool),
		ctx:          ctx,
		cancel:       cancel,
		maxPool:      maxPool,
	}

	// 启动工作协程
	tq.wg.Add(1)
	go tq.worker()

	return tq
}

// worker 工作协程
func (tq *TaskQueue) worker() {
	defer tq.wg.Done()

	for {
		select {
		case <-tq.ctx.Done():
			return
		case taskID, ok := <-tq.pool:
			if !ok {
				return
			}
			tq.processTask(taskID)
		}
	}
}

// processTask 处理任务
func (tq *TaskQueue) processTask(taskID uint) {
	// 将任务标记为运行中
	err := tq.redis.LPush(tq.ctx, runningQueue, taskID).Err()
	if err != nil {
		log.Printf("[TaskQueue] 将任务 #%d 标记为运行中失败: %v", taskID, err)
		return
	}

	log.Printf("[TaskQueue] 开始处理任务 #%d", taskID)

	// 从数据库加载任务
	t, err := tq.taskRepo.FindByID(tq.ctx, taskID)
	if err != nil {
		log.Printf("[TaskQueue] 加载任务 #%d 失败: %v", taskID, err)
		tq.removeFromRunningQueue(taskID)
		return
	}

	// 执行任务
	err = tq.taskExecutor.ExecuteComplete(tq.ctx, t)
	if err != nil {
		log.Printf("[TaskQueue] 执行任务 #%d 失败: %v", taskID, err)
	} else {
		log.Printf("[TaskQueue] 任务 #%d 处理完成", taskID)
	}

	// 从运行队列移除
	tq.removeFromRunningQueue(taskID)
}

// removeFromRunningQueue 从运行队列移除任务
func (tq *TaskQueue) removeFromRunningQueue(taskID uint) {
	err := tq.redis.LRem(tq.ctx, runningQueue, 1, taskID).Err()
	if err != nil {
		log.Printf("[TaskQueue] 从运行队列移除任务 #%d 失败: %v", taskID, err)
	}
}

// AddTask 添加任务到队列
func (tq *TaskQueue) AddTask(taskID uint) error {
	select {
	case tq.pool <- taskID:
		return nil
	case <-tq.ctx.Done():
		return fmt.Errorf("task queue is shutting down")
	default:
		// 队列满，将任务放入延迟队列
		err := tq.redis.LPush(tq.ctx, delayQueue, taskID).Err()
		if err != nil {
			return fmt.Errorf("failed to push task to delay queue: %w", err)
		}
		log.Printf("[TaskQueue] 任务 #%d 加入延迟队列（队列已满）", taskID)
		return nil
	}
}

// Close 关闭任务队列
func (tq *TaskQueue) Close() error {
	log.Println("[TaskQueue] 正在关闭任务队列...")
	tq.cancel()
	close(tq.pool)
	tq.wg.Wait()
	log.Println("[TaskQueue] 任务队列已关闭")
	return nil
}
