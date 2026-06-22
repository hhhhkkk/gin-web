package task

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hhhhkkk/gin-web/pkg/errors"
	"gorm.io/datatypes"
)

// TaskInfo 任务信息结构
type TaskInfo struct {
	// 运行阶段
	RunningOver  bool   `json:"running_over,omitempty"`
	RunningStart string `json:"running_start,omitempty"`
	RunningEnd   string `json:"running_end,omitempty"`

	// 解析阶段
	ParsingOver  bool   `json:"parsing_over,omitempty"`
	ParsingStart string `json:"parsing_start,omitempty"`
	ParsingEnd   string `json:"parsing_end,omitempty"`

	// 查找答案阶段
	FindAnswerOver  bool   `json:"find_answer_over,omitempty"`
	FindAnswerStart string `json:"find_answer_start,omitempty"`
	FindAnswerEnd   string `json:"find_answer_end,omitempty"`

	// 保存阶段
	SavingOver  bool   `json:"saving_over,omitempty"`
	SavingStart string `json:"saving_start,omitempty"`
	SavingEnd   string `json:"saving_end,omitempty"`

	// 错误信息
	ErrorMessage string `json:"error_message,omitempty"`

	// 其他自定义信息
	Extra map[string]interface{} `json:"extra,omitempty"`
}

// Task 领域模型 - 聚合根
type Task struct {
	id        uint
	filename  string
	filepath  string
	uid       int
	status    Status
	info      TaskInfo
	createdAt time.Time
	updatedAt time.Time
}

// NewTask 创建新任务
func NewTask(filename, filepath string, uid int) (*Task, error) {
	if err := validateTaskData(filename, filepath, uid); err != nil {
		return nil, err
	}

	return &Task{
		filename:  filename,
		filepath:  filepath,
		uid:       uid,
		status:    StatusWait,
		info:      TaskInfo{Extra: make(map[string]interface{})},
		createdAt: time.Now(),
		updatedAt: time.Now(),
	}, nil
}

// Reconstitute 从持久化数据重建领域对象
func Reconstitute(id uint, filename, filepath string, uid int, status Status, infoJSON datatypes.JSON, createdAt, updatedAt time.Time) (*Task, error) {
	var info TaskInfo
	if len(infoJSON) > 0 {
		if err := json.Unmarshal(infoJSON, &info); err != nil {
			// 如果解析失败，使用空信息
			info = TaskInfo{Extra: make(map[string]interface{})}
		}
	} else {
		info = TaskInfo{Extra: make(map[string]interface{})}
	}

	return &Task{
		id:        id,
		filename:  filename,
		filepath:  filepath,
		uid:       uid,
		status:    status,
		info:      info,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}, nil
}

// 验证任务数据
func validateTaskData(filename, filepath string, uid int) error {
	if filename == "" {
		return errors.ErrInvalidFileName
	}
	if filepath == "" {
		return errors.ErrInvalidFilePath
	}
	if uid <= 0 {
		return errors.ErrInvalidUserId
	}
	return nil
}

// Getters
func (t *Task) ID() uint {
	return t.id
}

func (t *Task) Filename() string {
	return t.filename
}

func (t *Task) Filepath() string {
	return t.filepath
}

func (t *Task) UID() int {
	return t.uid
}

func (t *Task) Status() Status {
	return t.status
}

func (t *Task) Info() TaskInfo {
	return t.info
}

func (t *Task) InfoJSON() (datatypes.JSON, error) {
	data, err := json.Marshal(t.info)
	if err != nil {
		return nil, err
	}
	return datatypes.JSON(data), nil
}

func (t *Task) CreatedAt() time.Time {
	return t.createdAt
}

func (t *Task) UpdatedAt() time.Time {
	return t.updatedAt
}

// UpdateFilename 更新文件名
func (t *Task) UpdateFilename(filename string) error {
	if filename == "" {
		return errors.ErrInvalidFileName
	}
	t.filename = filename
	t.updatedAt = time.Now()
	return nil
}

// TransitionTo 状态转换
func (t *Task) TransitionTo(newStatus Status) error {
	if !t.status.CanTransitionTo(newStatus) {
		return fmt.Errorf("cannot transition from %s to %s", t.status, newStatus)
	}

	now := time.Now().Format("2006-01-02 15:04:05")

	// 记录阶段开始和结束时间
	switch newStatus {
	case StatusRunning:
		t.info.RunningStart = now
		t.info.RunningOver = false
	case StatusParsing:
		t.info.RunningEnd = now
		t.info.RunningOver = true
		t.info.ParsingStart = now
		t.info.ParsingOver = false
	case StatusFindAnswer:
		t.info.ParsingEnd = now
		t.info.ParsingOver = true
		t.info.FindAnswerStart = now
		t.info.FindAnswerOver = false
	case StatusSaving:
		t.info.FindAnswerEnd = now
		t.info.FindAnswerOver = true
		t.info.SavingStart = now
		t.info.SavingOver = false
	case StatusSuccess:
		// 标记当前阶段完成
		if t.status == StatusSaving {
			t.info.SavingEnd = now
			t.info.SavingOver = true
		}
	case StatusError:
		// 错误状态不更新阶段完成标记
	}

	t.status = newStatus
	t.updatedAt = time.Now()
	return nil
}

// SetError 设置错误信息
func (t *Task) SetError(errMsg string) {
	t.info.ErrorMessage = errMsg
	t.updatedAt = time.Now()
}

// ShouldResume 判断任务是否需要恢复
// 如果任务处于处理中状态，且超过 10 分钟没有更新，则需要恢复
func (t *Task) ShouldResume(staleMinutes int) bool {
	if !t.status.IsProcessing() {
		return false
	}

	// 检查是否超过指定分钟没有更新
	return time.Since(t.updatedAt) > time.Duration(staleMinutes)*time.Minute
}

// GetCurrentPhase 获取当前应该执行的阶段
func (t *Task) GetCurrentPhase() Status {
	// 如果已经是终态，不需要执行
	if t.status.IsTerminal() {
		return t.status
	}

	// 根据 info 中的完成标记判断当前阶段
	if !t.info.RunningOver {
		return StatusRunning
	}
	if !t.info.ParsingOver {
		return StatusParsing
	}
	if !t.info.FindAnswerOver {
		return StatusFindAnswer
	}
	if !t.info.SavingOver {
		return StatusSaving
	}

	// 都完成了，应该转为成功
	return StatusSuccess
}
