package persistence

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/hhhhkkk/gin-web/internal/domain/repository"
	"github.com/hhhhkkk/gin-web/internal/domain/task"
)

// TaskExecutor 任务执行器
type TaskExecutor struct {
	taskRepo repository.TaskRepository
}

// NewTaskExecutor 创建任务执行器
func NewTaskExecutor(taskRepo repository.TaskRepository) *TaskExecutor {
	return &TaskExecutor{
		taskRepo: taskRepo,
	}
}

// Execute 执行任务的一个阶段
// 返回：是否继续执行、错误信息
func (e *TaskExecutor) Execute(ctx context.Context, t *task.Task) (bool, error) {
	// 获取当前应该执行的阶段
	currentPhase := t.GetCurrentPhase()

	// 如果已经是终态，不需要执行
	if currentPhase.IsTerminal() {
		return false, nil
	}

	log.Printf("[TaskExecutor] 执行任务 #%d 的阶段: %s", t.ID(), currentPhase)

	// 如果当前状态与应该执行的阶段不一致，先转换状态
	if t.Status() != currentPhase {
		if err := t.TransitionTo(currentPhase); err != nil {
			return false, fmt.Errorf("状态转换失败: %w", err)
		}
		if err := e.taskRepo.Save(ctx, t); err != nil {
			return false, fmt.Errorf("保存状态失败: %w", err)
		}
	}

	// 执行该阶段的工作
	var err error
	switch currentPhase {
	case task.StatusRunning:
		err = e.executeRunning(ctx, t)
	case task.StatusParsing:
		err = e.executeParsing(ctx, t)
	case task.StatusFindAnswer:
		err = e.executeFindAnswer(ctx, t)
	case task.StatusSaving:
		err = e.executeSaving(ctx, t)
	default:
		return false, fmt.Errorf("未知的执行阶段: %s", currentPhase)
	}

	if err != nil {
		// 执行失败，设置错误状态
		t.SetError(err.Error())
		if transErr := t.TransitionTo(task.StatusError); transErr != nil {
			log.Printf("[TaskExecutor] 转换到错误状态失败: %v", transErr)
		}
		if saveErr := e.taskRepo.Save(ctx, t); saveErr != nil {
			log.Printf("[TaskExecutor] 保存错误状态失败: %v", saveErr)
		}
		return false, err
	}

	// 保存任务状态
	if err := e.taskRepo.Save(ctx, t); err != nil {
		return false, fmt.Errorf("保存任务状态失败: %w", err)
	}

	// 检查是否还有下一个阶段
	nextPhase := t.GetCurrentPhase()
	if nextPhase == task.StatusSuccess {
		// 所有阶段完成，转为成功状态
		if err := t.TransitionTo(task.StatusSuccess); err != nil {
			return false, fmt.Errorf("转换到成功状态失败: %w", err)
		}
		if err := e.taskRepo.Save(ctx, t); err != nil {
			return false, fmt.Errorf("保存成功状态失败: %w", err)
		}
		log.Printf("[TaskExecutor] 任务 #%d 执行完成", t.ID())
		return false, nil
	}

	// 继续执行下一阶段
	return true, nil
}

// executeRunning 执行运行阶段
func (e *TaskExecutor) executeRunning(ctx context.Context, t *task.Task) error {
	log.Printf("[TaskExecutor] 任务 #%d 开始运行阶段", t.ID())

	// 模拟工作：随机 sleep 5-20 秒
	sleepDuration := time.Duration(5+rand.Intn(16)) * time.Second
	log.Printf("[TaskExecutor] 任务 #%d 运行阶段将持续 %v", t.ID(), sleepDuration)

	select {
	case <-time.After(sleepDuration):
		// 正常完成
		log.Printf("[TaskExecutor] 任务 #%d 运行阶段完成", t.ID())
		return nil
	case <-ctx.Done():
		// 被取消
		return ctx.Err()
	}
}

// executeParsing 执行解析阶段
func (e *TaskExecutor) executeParsing(ctx context.Context, t *task.Task) error {
	log.Printf("[TaskExecutor] 任务 #%d 开始解析阶段", t.ID())

	sleepDuration := time.Duration(5+rand.Intn(16)) * time.Second
	log.Printf("[TaskExecutor] 任务 #%d 解析阶段将持续 %v", t.ID(), sleepDuration)

	select {
	case <-time.After(sleepDuration):
		log.Printf("[TaskExecutor] 任务 #%d 解析阶段完成", t.ID())
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// executeFindAnswer 执行查找答案阶段
func (e *TaskExecutor) executeFindAnswer(ctx context.Context, t *task.Task) error {
	log.Printf("[TaskExecutor] 任务 #%d 开始查找答案阶段", t.ID())

	sleepDuration := time.Duration(5+rand.Intn(16)) * time.Second
	log.Printf("[TaskExecutor] 任务 #%d 查找答案阶段将持续 %v", t.ID(), sleepDuration)

	select {
	case <-time.After(sleepDuration):
		log.Printf("[TaskExecutor] 任务 #%d 查找答案阶段完成", t.ID())
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// executeSaving 执行保存阶段
func (e *TaskExecutor) executeSaving(ctx context.Context, t *task.Task) error {
	log.Printf("[TaskExecutor] 任务 #%d 开始保存阶段", t.ID())

	sleepDuration := time.Duration(5+rand.Intn(16)) * time.Second
	log.Printf("[TaskExecutor] 任务 #%d 保存阶段将持续 %v", t.ID(), sleepDuration)

	select {
	case <-time.After(sleepDuration):
		log.Printf("[TaskExecutor] 任务 #%d 保存阶段完成", t.ID())
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// ExecuteComplete 执行任务直到完成或出错
func (e *TaskExecutor) ExecuteComplete(ctx context.Context, t *task.Task) error {
	for {
		shouldContinue, err := e.Execute(ctx, t)
		if err != nil {
			return err
		}
		if !shouldContinue {
			return nil
		}

		// 检查是否被取消
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			// 继续执行
		}
	}
}
