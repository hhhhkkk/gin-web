package persistence

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/hhhhkkk/gin-web/internal/domain/repository"
)

// TaskRecoveryManager 任务恢复管理器
type TaskRecoveryManager struct {
	taskRepo     repository.TaskRepository
	taskExecutor *TaskExecutor
	redis        *redis.Client
	workers      int
	ctx          context.Context
	cancel       context.CancelFunc
	wg           sync.WaitGroup
}

// NewTaskRecoveryManager 创建任务恢复管理器
func NewTaskRecoveryManager(
	taskRepo repository.TaskRepository,
	taskExecutor *TaskExecutor,
	redis *redis.Client,
	workers int,
) *TaskRecoveryManager {
	ctx, cancel := context.WithCancel(context.Background())

	if workers <= 0 {
		workers = 5 // 默认 5 个协程
	}

	return &TaskRecoveryManager{
		taskRepo:     taskRepo,
		taskExecutor: taskExecutor,
		redis:        redis,
		workers:      workers,
		ctx:          ctx,
		cancel:       cancel,
	}
}

// Start 启动恢复管理器
func (m *TaskRecoveryManager) Start() {
	log.Printf("[TaskRecoveryManager] 启动任务恢复管理器，工作协程数: %d", m.workers)

	// 启动多个工作协程
	for i := 0; i < m.workers; i++ {
		m.wg.Add(1)
		go m.recoveryWorker(i)
	}

	// 启动一个协程定期扫描陈旧任务
	m.wg.Add(1)
	go m.staleTaskScanner()
}

// Stop 停止恢复管理器
func (m *TaskRecoveryManager) Stop() {
	log.Println("[TaskRecoveryManager] 正在停止任务恢复管理器...")
	m.cancel()
	m.wg.Wait()
	log.Println("[TaskRecoveryManager] 任务恢复管理器已停止")
}

// recoveryWorker 恢复工作协程
func (m *TaskRecoveryManager) recoveryWorker(workerID int) {
	defer m.wg.Done()

	log.Printf("[TaskRecoveryManager] Worker #%d 启动", workerID)

	for {
		select {
		case <-m.ctx.Done():
			log.Printf("[TaskRecoveryManager] Worker #%d 退出", workerID)
			return
		default:
			// 从 Redis 队列获取任务
			taskID, err := m.popTaskFromRedis()
			if err != nil {
				// 没有任务或出错，从数据库拉取
				m.fetchTasksFromDB()
				continue
			}

			// 执行任务
			m.executeTask(workerID, taskID)
		}
	}
}

// popTaskFromRedis 从 Redis 队列弹出任务 ID
func (m *TaskRecoveryManager) popTaskFromRedis() (uint, error) {
	// 尝试从恢复队列获取任务
	result, err := m.redis.RPop(m.ctx, "task:recovery").Result()
	if err != nil {
		return 0, err
	}

	var taskID uint
	_, parseErr := fmt.Sscanf(result, "%d", &taskID)
	if parseErr != nil {
		log.Printf("[TaskRecoveryManager] 解析任务 ID 失败: %v", parseErr)
		return 0, parseErr
	}

	return taskID, nil
}

// fetchTasksFromDB 从数据库拉取陈旧任务
func (m *TaskRecoveryManager) fetchTasksFromDB() {
	// 查找超过 10 分钟未更新的处理中任务
	tasks, err := m.taskRepo.FindStaleProcessingTasks(m.ctx, 10, 50)
	if err != nil {
		log.Printf("[TaskRecoveryManager] 查找陈旧任务失败: %v", err)
		return
	}

	if len(tasks) == 0 {
		// 没有陈旧任务，休息一会
		select {
		case <-time.After(10 * time.Second):
		case <-m.ctx.Done():
		}
		return
	}

	log.Printf("[TaskRecoveryManager] 从数据库拉取了 %d 个陈旧任务", len(tasks))

	// 将任务 ID 推送到 Redis 队列
	for _, t := range tasks {
		err := m.redis.LPush(m.ctx, "task:recovery", t.ID()).Err()
		if err != nil {
			log.Printf("[TaskRecoveryManager] 推送任务 #%d 到 Redis 失败: %v", t.ID(), err)
		}
	}
}

// executeTask 执行任务
func (m *TaskRecoveryManager) executeTask(workerID int, taskID uint) {
	log.Printf("[TaskRecoveryManager] Worker #%d 开始执行任务 #%d", workerID, taskID)

	// 从数据库加载任务
	t, err := m.taskRepo.FindByID(m.ctx, taskID)
	if err != nil {
		log.Printf("[TaskRecoveryManager] Worker #%d 加载任务 #%d 失败: %v", workerID, taskID, err)
		return
	}

	// 检查任务是否需要恢复
	if !t.ShouldResume(10) {
		log.Printf("[TaskRecoveryManager] Worker #%d 任务 #%d 不需要恢复（状态: %s）", workerID, taskID, t.Status())
		return
	}

	// 执行任务
	err = m.taskExecutor.ExecuteComplete(m.ctx, t)
	if err != nil {
		log.Printf("[TaskRecoveryManager] Worker #%d 执行任务 #%d 失败: %v", workerID, taskID, err)
		return
	}

	log.Printf("[TaskRecoveryManager] Worker #%d 任务 #%d 执行完成", workerID, taskID)
}

// staleTaskScanner 定期扫描陈旧任务
func (m *TaskRecoveryManager) staleTaskScanner() {
	defer m.wg.Done()

	log.Println("[TaskRecoveryManager] 陈旧任务扫描器启动")

	ticker := time.NewTicker(5 * time.Minute) // 每 5 分钟扫描一次
	defer ticker.Stop()

	for {
		select {
		case <-m.ctx.Done():
			log.Println("[TaskRecoveryManager] 陈旧任务扫描器退出")
			return
		case <-ticker.C:
			log.Println("[TaskRecoveryManager] 开始扫描陈旧任务...")
			m.fetchTasksFromDB()
		}
	}
}
