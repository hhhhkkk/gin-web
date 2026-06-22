package task

// Status 任务状态
type Status int

const (
	StatusWait       Status = 0 // 等待执行
	StatusRunning    Status = 1 // 运行中
	StatusParsing    Status = 2 // 解析中
	StatusFindAnswer Status = 3 // 查找答案
	StatusSaving     Status = 4 // 保存文件
	StatusSuccess    Status = 5 // 成功
	StatusError      Status = 6 // 失败
	StatusForbidden  Status = 7 // 禁止
)

// String 状态转字符串
func (s Status) String() string {
	switch s {
	case StatusWait:
		return "wait"
	case StatusRunning:
		return "running"
	case StatusParsing:
		return "parsing"
	case StatusFindAnswer:
		return "find_answer"
	case StatusSaving:
		return "saving"
	case StatusSuccess:
		return "success"
	case StatusError:
		return "error"
	case StatusForbidden:
		return "forbidden"
	default:
		return "unknown"
	}
}

// IsProcessing 是否正在处理中
func (s Status) IsProcessing() bool {
	return s >= StatusRunning && s <= StatusSaving
}

// IsTerminal 是否是终态
func (s Status) IsTerminal() bool {
	return s == StatusSuccess || s == StatusError || s == StatusForbidden
}

// CanTransitionTo 是否可以转换到目标状态
func (s Status) CanTransitionTo(target Status) bool {
	// 终态不能再转换
	if s.IsTerminal() {
		return false
	}

	// 等待状态只能转到运行中
	if s == StatusWait {
		return target == StatusRunning
	}

	// 处理状态按顺序流转
	if s.IsProcessing() {
		// 可以转到下一个状态或者错误状态
		return target == s+1 || target == StatusError || target == StatusSuccess
	}

	return false
}
