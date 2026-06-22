# 快速启动指南

## 前置要求

- Go 1.19+
- MySQL 5.7+
- Redis 5.0+

## 快速开始

### 1. 克隆项目（如果需要）
```bash
git clone <repository-url>
cd gin-web
```

### 2. 安装依赖
```bash
go mod tidy
```

### 3. 配置环境变量

项目支持三种配置方式，优先级从高到低：

**优先级 1: 系统环境变量**（优先级最高）
```bash
export SERVER_PORT=9090
export DB_DSN="username:password@tcp(host:port)/database?charset=utf8mb4&parseTime=True&loc=Local"
export REDIS_ADDR="localhost:6379"
export REDIS_PASSWORD=""
```

**优先级 2: .env 文件**（推荐）
```bash
# 复制示例配置
cp .env.example .env

# 编辑 .env 文件
vim .env
```

`.env` 文件示例：
```bash
# 服务器配置
SERVER_PORT=8080

# 数据库配置
DB_DSN=username:password@tcp(host:port)/database?charset=utf8mb4&parseTime=True&loc=Local

# Redis 配置
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0

# 任务队列配置
TASK_QUEUE_MAX_WORKERS=10
```

**优先级 3: 默认配置**（优先级最低）
如果既没有环境变量也没有 `.env` 文件，将使用代码中的默认配置（见 `internal/infrastructure/config/config.go`）。

> **注意**：`.env` 文件已被加入 `.gitignore`，不会被提交到版本控制。

### 4. 运行服务

使用 Makefile（推荐）：
```bash
make run
```

或直接运行：
```bash
go run cmd/server/main.go
```

### 5. 验证服务

健康检查：
```bash
curl http://localhost:8080/health
```

预期响应：
```json
{
  "status": "ok"
}
```

## API 使用示例

### 创建任务
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "filename": "example.txt",
    "filepath": "/home/user/example.txt",
    "uid": 123
  }'
```

成功响应：
```json
{
  "code": 200,
  "message": "创建成功",
  "data": {
    "id": 1,
    "filename": "example.txt",
    "filepath": "/home/user/example.txt",
    "uid": 123,
    "info": "",
    "created_at": 1718894400,
    "updated_at": 1718894400
  }
}
```

### 查询任务列表
```bash
# 基本查询
curl "http://localhost:8080/api/v1/tasks?page=1&size=10"

# 按文件名过滤
curl "http://localhost:8080/api/v1/tasks?filename=example&page=1&size=10"

# 按用户 ID 过滤
curl "http://localhost:8080/api/v1/tasks?uid=123&page=1&size=10"

# 组合过滤
curl "http://localhost:8080/api/v1/tasks?filename=example&uid=123&page=1&size=10"
```

成功响应：
```json
{
  "code": 200,
  "message": "查询成功",
  "data": [
    {
      "id": 1,
      "filename": "example.txt",
      "filepath": "/home/user/example.txt",
      "uid": 123,
      "info": "{}",
      "created_at": 1718894400,
      "updated_at": 1718894400
    }
  ],
  "page": 1,
  "size": 10
}
```

### 获取任务详情
```bash
curl http://localhost:8080/api/v1/tasks/1
```

成功响应：
```json
{
  "code": 200,
  "message": "查询成功",
  "data": {
    "id": 1,
    "filename": "example.txt",
    "filepath": "/home/user/example.txt",
    "uid": 123,
    "info": "{}",
    "created_at": 1718894400,
    "updated_at": 1718894400
  }
}
```

## 开发工具

查看所有可用命令：
```bash
make help
```

常用命令：
```bash
make dev      # 开发前准备（格式化、检查、整理依赖）
make build    # 编译项目
make test     # 运行测试
make fmt      # 格式化代码
make vet      # 静态检查
make clean    # 清理构建产物
```

## 故障排查

### 数据库连接失败
- 检查 MySQL 是否运行：`mysql -h <host> -P <port> -u <user> -p`
- 检查数据库是否存在
- 验证连接字符串格式
- 检查网络连接和防火墙

### Redis 连接失败
- 检查 Redis 是否运行：`redis-cli -h <host> -p <port> ping`
- 验证密码是否正确
- 检查网络连接和防火墙

### 端口被占用
```bash
# 查看端口占用
lsof -i :8080

# 使用其他端口
export SERVER_PORT=9090
make run
```

## 项目结构

```
gin-web/
├── cmd/server/              # 应用入口
├── internal/
│   ├── domain/             # 领域层（业务逻辑）
│   ├── application/        # 应用层（用例编排）
│   ├── infrastructure/     # 基础设施层（技术实现）
│   └── interfaces/         # 接口层（HTTP API）
├── pkg/                    # 公共包
└── Makefile               # 开发工具
```

详细架构说明请查看 [CLAUDE.md](CLAUDE.md) 和 [REFACTORING.md](REFACTORING.md)。

## 测试

运行所有测试：
```bash
make test
```

运行特定包的测试：
```bash
go test ./internal/domain/task/... -v
```

## 优雅关闭

服务支持优雅关闭，按 `Ctrl+C` 或发送 `SIGTERM` 信号时：
1. 停止接受新请求
2. 等待现有请求完成（最多 10 秒）
3. 关闭任务队列
4. 关闭数据库连接
5. 关闭 Redis 连接

## 生产部署建议

1. **使用环境变量配置**，不要硬编码敏感信息
2. **启用日志记录**，便于问题排查
3. **配置监控和告警**
4. **使用进程管理器**（如 systemd、supervisor）
5. **配置反向代理**（如 Nginx）
6. **启用 HTTPS**
7. **定期备份数据库**
8. **配置适当的资源限制**（连接池大小、并发数等）

## 更多资源

- [README.md](README.md) - 项目概述和特性
- [CLAUDE.md](CLAUDE.md) - 详细架构文档
- [REFACTORING.md](REFACTORING.md) - 重构总结
- `.env.example` - 配置示例
