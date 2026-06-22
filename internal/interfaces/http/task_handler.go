package http

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/hhhhkkk/gin-web/internal/application"
	"github.com/hhhhkkk/gin-web/internal/domain/task"
	apperrors "github.com/hhhhkkk/gin-web/pkg/errors"
)

// TaskHandler 任务 HTTP 处理器
type TaskHandler struct {
	taskService *application.TaskService
}

// NewTaskHandler 创建任务处理器
func NewTaskHandler(taskService *application.TaskService) *TaskHandler {
	return &TaskHandler{
		taskService: taskService,
	}
}

// CreateTaskRequest 创建任务请求
type CreateTaskRequest struct {
	Filename string `json:"filename" binding:"required"`
	Filepath string `json:"filepath" binding:"required"`
	UID      int    `json:"uid" binding:"required,gt=0"`
}

// ListTaskRequest 查询任务列表请求
type ListTaskRequest struct {
	Filename string `form:"filename"`
	Filepath string `form:"filepath"`
	UID      int    `form:"uid"`
	Status   *int   `form:"status"`
	Page     int    `form:"page,default=1" binding:"omitempty,gt=0"`
	Size     int    `form:"size,default=10" binding:"omitempty,gt=0,lte=100"`
}

// Response 统一响应格式
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ListResponse 列表响应
type ListResponse struct {
	Code    int                   `json:"code"`
	Message string                `json:"message"`
	Data    []application.TaskDTO `json:"data"`
	Page    int                   `json:"page"`
	Size    int                   `json:"size"`
}

// CreateTask 创建任务
func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    http.StatusBadRequest,
			Message: "参数错误: " + err.Error(),
		})
		return
	}

	cmd := application.CreateTaskCommand{
		Filename: req.Filename,
		Filepath: req.Filepath,
		UID:      req.UID,
	}

	task, err := h.taskService.CreateTask(c.Request.Context(), cmd)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    http.StatusOK,
		Message: "创建成功",
		Data:    task,
	})
}

// ListTasks 查询任务列表
func (h *TaskHandler) ListTasks(c *gin.Context) {
	var req ListTaskRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    http.StatusBadRequest,
			Message: "参数错误: " + err.Error(),
		})
		return
	}

	// 设置默认值
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Size < 1 {
		req.Size = 10
	}

	var status *task.Status
	if req.Status != nil {
		s := task.Status(*req.Status)
		status = &s
	}

	query := application.ListTaskQuery{
		Filename: req.Filename,
		Filepath: req.Filepath,
		UID:      req.UID,
		Status:   status,
		Page:     req.Page,
		Size:     req.Size,
	}

	tasks, err := h.taskService.ListTasks(c.Request.Context(), query)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, ListResponse{
		Code:    http.StatusOK,
		Message: "查询成功",
		Data:    tasks,
		Page:    req.Page,
		Size:    req.Size,
	})
}

// GetTask 根据 ID 获取任务
func (h *TaskHandler) GetTask(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    http.StatusBadRequest,
			Message: "无效的任务 ID",
		})
		return
	}

	task, err := h.taskService.GetTaskByID(c.Request.Context(), uint(id))
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    http.StatusOK,
		Message: "查询成功",
		Data:    task,
	})
}

// CancelTask 取消任务
func (h *TaskHandler) CancelTask(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    http.StatusBadRequest,
			Message: "无效的任务 ID",
		})
		return
	}

	err = h.taskService.CancelTask(c.Request.Context(), uint(id))
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    http.StatusOK,
		Message: "取消成功",
	})
}

// RetryTask 重试任务
func (h *TaskHandler) RetryTask(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    http.StatusBadRequest,
			Message: "无效的任务 ID",
		})
		return
	}

	err = h.taskService.RetryTask(c.Request.Context(), uint(id))
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    http.StatusOK,
		Message: "重试成功",
	})
}

// handleError 统一错误处理
func (h *TaskHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, apperrors.ErrTaskNotFound):
		c.JSON(http.StatusNotFound, Response{
			Code:    http.StatusNotFound,
			Message: "任务不存在",
		})
	case errors.Is(err, apperrors.ErrInvalidFileName),
		errors.Is(err, apperrors.ErrInvalidFilePath),
		errors.Is(err, apperrors.ErrInvalidUserId),
		errors.Is(err, apperrors.ErrInvalidRequest):
		c.JSON(http.StatusBadRequest, Response{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
	default:
		c.JSON(http.StatusInternalServerError, Response{
			Code:    http.StatusInternalServerError,
			Message: "服务器内部错误",
		})
		// 记录详细错误日志
		c.Error(err)
	}
}
