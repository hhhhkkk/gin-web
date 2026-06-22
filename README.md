# Gin Web - DDD 架构示例

这是一个基于 Gin 框架和领域驱动设计（DDD）的 Go Web 服务。

## 项目结构

```
.
├── cmd/
│   └── server/           # 应用入口
│       └── main.go
├── internal/
│   ├── domain/           # 领域层
│   │   ├── task/         # 任务聚合根
│   │   └── repository/   # 仓储接口
│   ├── application/      # 应用层
│   │   └── task_service.go
│   ├── infrastructure/   # 基础设施层
│   │   ├── config/       # 配置管理
│   │   └── persistence/  # 数据持久化
│   └── interfaces/       # 接口层
│       └── http/         # HTTP 接口
├── pkg/                  # 公共包
│   └── errors/           # 错误定义
└── go.mod
```

## DDD 分层说明

### Domain Layer (领域层)
- **task/task.go**: 任务聚合根，包含业务规则和验证逻辑
- **repository/**: 仓储接口定义，不包含具体实现

### Application Layer (应用层)
- **task_service.go**: 任务应用服务，编排领域对象和仓储，处理业务流程

### Infrastructure Layer (基础设施层)
- **config/**: 配置管理，支持环境变量
- **persistence/**: 数据持久化实现
  - `database.go`: 数据库连接管理
  - `task_po.go`: 持久化对象
  - `task_repository_impl.go`: 仓储接口实现
  - `task_queue.go`: 任务队列

### Interface Layer (接口层)
- **http/**: HTTP 接口实现
  - `task_handler.go`: 任务 HTTP 处理器
  - `router.go`: 路由注册

## 快速开始

### 运行服务

```bash
# 使用默认配置
go run cmd/server/main.go

# 使用环境变量
export DB_DSN="user:pass@tcp(host:port)/dbname?charset=utf8mb4&parseTime=True"
export REDIS_ADDR="localhost:6379"
export REDIS_PASSWORD=""
export SERVER_PORT="8080"
go run cmd/server/main.go
```

### 构建

```bash
go build -o bin/server cmd/server/main.go
./bin/server
```

## API 文档

### 健康检查
```
GET /health
```

### 创建任务
```
POST /api/v1/tasks
Content-Type: application/json

{
  "filename": "test.txt",
  "filepath": "/path/to/test.txt",
  "uid": 1
}
```

### 查询任务列表
```
GET /api/v1/tasks?page=1&size=10&filename=test&uid=1
```

### 获取任务详情
```
GET /api/v1/tasks/:id
```

## 配置说明

支持三种配置方式，**优先级从高到低**：

1. **系统环境变量**（优先级最高）
2. **`.env` 文件**（推荐用于开发环境）
3. **默认配置**（代码中的 fallback 值）

### 配置项

- `SERVER_PORT`: 服务端口（默认: 8080）
- `DB_DSN`: MySQL 连接字符串
- `REDIS_ADDR`: Redis 地址
- `REDIS_PASSWORD`: Redis 密码
- `TASK_QUEUE_MAX_WORKERS`: 任务队列最大并发数（默认: 10，范围: 1-1000）

### 使用 .env 文件

```bash
# 复制示例配置
cp .env.example .env

# 编辑配置
vim .env
```

> **注意**：`.env` 文件会被自动加载，已加入 `.gitignore`，不会被提交到版本控制。

## 主要改进

### 1. 架构改进
- 采用 DDD 分层架构，职责清晰
- 领域模型封装业务规则
- 仓储模式解耦数据访问
- 依赖倒置，面向接口编程

### 2. 代码质量
- 修复所有错误处理问题
- 统一错误定义和处理
- 添加参数验证
- 规范化响应格式

### 3. 资源管理
- 优雅关闭数据库连接
- 优雅关闭 Redis 连接
- 优雅关闭任务队列
- 支持信号中断

### 4. 配置管理
- 支持环境变量配置
- 移除硬编码配置
- 配置集中管理

### 5. 并发安全
- 修复 Context 使用问题
- 任务队列支持优雅关闭
- 避免 goroutine 泄漏

## 依赖

```bash
go mod tidy
```

主要依赖：
- github.com/gin-gonic/gin - Web 框架
- gorm.io/gorm - ORM 框架
- gorm.io/driver/mysql - MySQL 驱动
- github.com/redis/go-redis/v9 - Redis 客户端
- gorm.io/datatypes - GORM JSON 数据类型
- github.com/joho/godotenv - .env 文件加载
