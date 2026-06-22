# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

这是一个基于 Gin 框架的 Go Web 服务，采用领域驱动设计（DDD）架构，使用 GORM 与 MySQL 数据库交互，Redis 作为任务队列，实现了任务管理的 REST API。

## 常用命令

### 运行服务
```bash
# 使用 Makefile
make run

# 或直接运行
go run cmd/server/main.go
```
服务将在 `http://localhost:8080` 启动。

### 开发工具
```bash
# 查看所有可用命令
make help

# 整理依赖
make tidy

# 格式化代码
make fmt

# 静态检查
make vet

# 开发前准备（整理依赖、格式化、检查）
make dev

# 构建
make build

# 清理
make clean
```

## 架构设计

项目采用 DDD（领域驱动设计）四层架构：

```
cmd/server/          - 应用程序入口
internal/
  ├── domain/        - 领域层（核心业务逻辑）
  ├── application/   - 应用层（用例编排）
  ├── infrastructure/- 基础设施层（技术实现）
  └── interfaces/    - 接口层（外部交互）
pkg/                 - 公共包
```

### 层级职责

#### 1. Domain Layer（领域层）
- **位置**: `internal/domain/`
- **职责**: 核心业务逻辑和规则，不依赖外层
- **组件**:
  - `task/task.go`: 任务聚合根，封装业务规则和不变性约束
  - `repository/task_repository.go`: 仓储接口定义（依赖倒置）

#### 2. Application Layer（应用层）
- **位置**: `internal/application/`
- **职责**: 用例编排，协调领域对象完成业务流程
- **组件**:
  - `task_service.go`: 任务应用服务，处理创建、查询等用例

#### 3. Infrastructure Layer（基础设施层）
- **位置**: `internal/infrastructure/`
- **职责**: 技术实现细节，为上层提供技术能力
- **组件**:
  - `config/`: 配置管理，支持环境变量
  - `persistence/database.go`: 数据库和 Redis 连接管理
  - `persistence/task_po.go`: 持久化对象（PO）
  - `persistence/task_repository_impl.go`: 仓储接口实现
  - `persistence/task_queue.go`: 任务队列实现

#### 4. Interface Layer（接口层）
- **位置**: `internal/interfaces/`
- **职责**: 外部交互，HTTP 请求处理
- **组件**:
  - `http/task_handler.go`: 任务 HTTP 处理器
  - `http/router.go`: 路由注册

### 依赖关系

```
接口层 → 应用层 → 领域层 ← 基础设施层
```

- 依赖方向：外层依赖内层
- 领域层是核心，不依赖任何外层
- 基础设施层实现领域层定义的接口（依赖倒置）

### 数据流转

1. **HTTP 请求** → `TaskHandler` (接口层)
2. **参数绑定** → `CreateTaskRequest` (DTO)
3. **调用应用服务** → `TaskService.CreateTask` (应用层)
4. **创建领域对象** → `task.NewTask()` (领域层)
5. **持久化** → `TaskRepository.Save()` (基础设施层)
6. **返回 DTO** → `TaskDTO` (应用层)
7. **响应** → `Response` (接口层)

### 关键设计模式

#### 1. 聚合根模式
- `Task` 是聚合根，所有业务操作通过它完成
- 封装内部状态，只暴露行为方法

#### 2. 仓储模式
- 接口定义在领域层 (`repository.TaskRepository`)
- 实现在基础设施层 (`TaskRepositoryImpl`)
- 解耦领域逻辑和数据访问

#### 3. 值对象模式
- 使用工厂方法 `NewTask()` 创建，确保对象有效性
- 使用 `Reconstitute()` 从持久化数据重建

### 初始化流程

1. `main()` 加载配置 (`config.LoadConfig()`)
2. 初始化数据库 (`persistence.NewDatabase()`)
3. 初始化任务队列 (`persistence.NewTaskQueue()`)
4. 创建仓储实现 (`persistence.NewTaskRepository()`)
5. 创建应用服务 (`application.NewTaskService()`)
6. 创建 HTTP 处理器 (`http.NewTaskHandler()`)
7. 注册路由 (`router.RegisterRoutes()`)
8. 启动 HTTP 服务器
9. 监听中断信号，优雅关闭

### 配置管理

- **配置文件**: `internal/infrastructure/config/config.go`
- **配置加载**: 使用 `godotenv` 自动加载 `.env` 文件
- **优先级**: 系统环境变量 > .env 文件 > 默认值
- **环境变量**:
  - `SERVER_PORT`: 服务端口（默认 8080）
  - `DB_DSN`: MySQL 连接字符串
  - `REDIS_ADDR`: Redis 地址
  - `REDIS_PASSWORD`: Redis 密码

**配置加载流程**：
1. `LoadConfig()` 首先尝试加载 `.env` 文件（如果存在）
2. 从环境变量读取配置（会覆盖 .env 中的值）
3. 如果都没有，使用代码中的默认值

### 数据库连接

- 连接管理在 `internal/infrastructure/persistence/database.go`
- 通过 `NewDatabase()` 初始化
- 自动执行数据库迁移 (`AutoMigrate`)
- 支持优雅关闭 (`Close()` 方法)

### 路由结构

当前注册的路由（基于 `/api/v1` 前缀）：

- `GET /health` - 健康检查
- `POST /api/v1/tasks` - 创建任务
- `GET /api/v1/tasks` - 查询任务列表（支持分页和过滤）
- `GET /api/v1/tasks/:id` - 获取任务详情

### Task 领域模型

**位置**: `internal/domain/task/task.go`

**核心概念**:
- 聚合根，封装任务的业务规则
- 私有字段 + 公开方法（信息隐藏）
- 通过工厂方法创建，保证对象有效性

**字段**:
- `id`: 主键（数据库生成）
- `filename`: 文件名
- `filepath`: 文件路径（唯一）
- `uid`: 用户 ID
- `info`: JSON 信息
- `createdAt`/`updatedAt`: 时间戳

**验证规则**:
- `filename` 不能为空
- `filepath` 不能为空
- `uid` 必须大于 0

### 任务队列

**位置**: `internal/infrastructure/persistence/task_queue.go`

**特性**:
- 基于 channel 的并发控制
- 支持延迟队列（队列满时降级）
- 优雅关闭，等待所有任务完成
- Redis 持久化运行状态

### 错误处理

**位置**: `pkg/errors/errors.go`

**分类**:
- 领域错误：业务规则违反
- 基础设施错误：数据库、Redis 连接失败
- 应用错误：请求参数错误、服务器内部错误

**统一错误响应**:
```json
{
  "code": 400,
  "message": "错误描述"
}
```

## 代码规范

### 命名约定
- **Domain Object**: 领域对象，如 `Task`
- **PO (Persistent Object)**: 持久化对象，如 `TaskPO`
- **DTO (Data Transfer Object)**: 数据传输对象，如 `TaskDTO`
- **Command**: 应用层命令，如 `CreateTaskCommand`
- **Query**: 应用层查询，如 `ListTaskQuery`

### 包导入别名
```go
import (
    apperrors "github.com/hhhhkkk/gin-web/pkg/errors"
    httpHandler "github.com/hhhhkkk/gin-web/internal/interfaces/http"
)
```

### 依赖注入
- 构造函数注入，通过 `NewXxx()` 函数
- 不使用全局变量
- 接口类型参数，便于测试

## 改进记录

### 架构改进
✅ 从三层架构重构为 DDD 四层架构  
✅ 引入聚合根和仓储模式  
✅ 依赖倒置，领域层定义接口  

### 代码质量
✅ 修复所有错误处理问题（无 return、逻辑错误）  
✅ 统一错误定义和处理  
✅ 添加完整的参数验证  
✅ 规范化 HTTP 响应格式  

### 资源管理
✅ 优雅关闭数据库连接  
✅ 优雅关闭 Redis 连接  
✅ 优雅关闭任务队列  
✅ 信号中断处理  

### 配置管理
✅ 支持环境变量配置  
✅ 移除硬编码配置  
✅ 配置集中管理  

### 并发安全
✅ 修复 Context 使用问题  
✅ 任务队列支持优雅关闭  
✅ 避免 goroutine 泄漏  

## 开发建议

### 添加新功能
1. 在 `internal/domain/` 定义领域模型和规则
2. 在 `internal/domain/repository/` 定义仓储接口
3. 在 `internal/infrastructure/persistence/` 实现仓储
4. 在 `internal/application/` 实现应用服务
5. 在 `internal/interfaces/http/` 实现 HTTP 处理器
6. 在 `router.go` 注册路由

### 测试策略
- **单元测试**: 领域模型、应用服务（使用 mock 仓储）
- **集成测试**: 仓储实现（使用测试数据库）
- **端到端测试**: HTTP 接口（使用 httptest）

### 扩展方向
- [ ] 实现领域事件和事件总线
- [ ] 添加 CQRS（命令查询分离）
- [ ] 实现分布式事务（Saga 模式）
- [ ] 添加缓存层
- [ ] 实现 API 限流和熔断
- [ ] 添加日志追踪（分布式追踪）
- [ ] 实现认证和授权
- [ ] API 文档（Swagger/OpenAPI）
