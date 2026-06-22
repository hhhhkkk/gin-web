package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/hhhhkkk/gin-web/internal/application"
	"github.com/hhhhkkk/gin-web/internal/infrastructure/config"
	"github.com/hhhhkkk/gin-web/internal/infrastructure/persistence"
	httpHandler "github.com/hhhhkkk/gin-web/internal/interfaces/http"
)

func main() {
	// 加载配置
	cfg := config.LoadConfig()

	// 初始化数据库
	database, err := persistence.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			log.Printf("关闭数据库连接失败: %v", err)
		}
	}()

	// 初始化仓储
	taskRepo := persistence.NewTaskRepository(database)

	// 初始化任务队列
	taskQueue := persistence.NewTaskQueue(database, taskRepo, cfg.TaskQueue.MaxWorkers)
	defer func() {
		if err := taskQueue.Close(); err != nil {
			log.Printf("关闭任务队列失败: %v", err)
		}
	}()

	log.Printf("任务队列初始化完成，最大并发数: %d", cfg.TaskQueue.MaxWorkers)

	// 初始化任务恢复管理器
	taskExecutor := persistence.NewTaskExecutor(taskRepo)
	recoveryManager := persistence.NewTaskRecoveryManager(
		taskRepo,
		taskExecutor,
		database.GetRedis(),
		5, // 5 个恢复协程
	)
	recoveryManager.Start()
	defer recoveryManager.Stop()

	log.Println("任务恢复管理器启动，恢复协程数: 5")

	// 初始化应用服务
	taskService := application.NewTaskService(taskRepo, taskQueue)

	// 初始化 HTTP 处理器
	taskHandler := httpHandler.NewTaskHandler(taskService)

	// 初始化路由
	router := httpHandler.NewRouter(taskHandler)

	// 创建 Gin 引擎
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.Use(gin.Logger())
	engine.Use(gin.Recovery())

	// 注册路由
	router.RegisterRoutes(engine)

	// 创建 HTTP 服务器
	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: engine,
	}

	// 启动服务器
	go func() {
		log.Printf("服务器启动在端口 %s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("服务器启动失败: %v", err)
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("正在关闭服务器...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("服务器强制关闭: %v", err)
	}

	log.Println("服务器已关闭")
}
