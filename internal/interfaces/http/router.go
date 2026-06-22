package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Router 路由管理
type Router struct {
	taskHandler *TaskHandler
}

// NewRouter 创建路由
func NewRouter(taskHandler *TaskHandler) *Router {
	return &Router{
		taskHandler: taskHandler,
	}
}

// RegisterRoutes 注册路由
func (r *Router) RegisterRoutes(engine *gin.Engine) {
	// 健康检查
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	// API v1 分组
	v1 := engine.Group("/api/v1")
	{
		// 任务相关路由
		tasks := v1.Group("/tasks")
		{
			tasks.POST("", r.taskHandler.CreateTask)            // 创建任务
			tasks.GET("", r.taskHandler.ListTasks)              // 查询任务列表
			tasks.GET("/:id", r.taskHandler.GetTask)            // 获取任务详情
			tasks.POST("/:id/cancel", r.taskHandler.CancelTask) // 取消任务
			tasks.POST("/:id/retry", r.taskHandler.RetryTask)   // 重试任务
		}
	}
}
