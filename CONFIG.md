# 配置说明

## 配置优先级

项目配置按以下优先级加载（从高到低）：

1. **系统环境变量**（优先级最高）
2. **`.env` 文件**
3. **代码默认值**（优先级最低）

## 配置方式

### 方式 1：使用 .env 文件（推荐）

创建 `.env` 文件：

```bash
cp .env.example .env
```

编辑 `.env` 文件：

```bash
# 服务器配置
SERVER_PORT=8080

# 数据库配置
DB_DSN=username:password@tcp(host:port)/database?charset=utf8mb4&parseTime=True&loc=Local

# Redis 配置
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=your_password
REDIS_DB=0
```

### 方式 2：使用系统环境变量

```bash
export SERVER_PORT=8080
export DB_DSN="username:password@tcp(host:port)/database"
export REDIS_ADDR="localhost:6379"
export REDIS_PASSWORD="your_password"
```

### 方式 3：使用默认配置

如果不设置任何配置，程序将使用代码中的默认值。

## 配置项说明

### SERVER_PORT
- **说明**: HTTP 服务监听端口
- **默认值**: `8080`
- **示例**: `8080`, `9090`

### DB_DSN
- **说明**: MySQL 数据库连接字符串
- **格式**: `username:password@tcp(host:port)/database?charset=utf8mb4&parseTime=True&loc=Local`
- **默认值**: 内置测试数据库配置
- **示例**: 
  - 本地: `root:password@tcp(127.0.0.1:3306)/mydb?charset=utf8mb4&parseTime=True&loc=Local`
  - 远程: `user:pass@tcp(192.168.1.100:3306)/mydb?charset=utf8mb4&parseTime=True&loc=Local`

### REDIS_ADDR
- **说明**: Redis 服务器地址
- **格式**: `host:port`
- **默认值**: 内置测试 Redis 配置
- **示例**: 
  - 本地: `localhost:6379`
  - 远程: `192.168.1.100:6379`

### REDIS_PASSWORD
- **说明**: Redis 密码
- **默认值**: 内置测试密码
- **示例**: `your_redis_password`（留空表示无密码）

### REDIS_DB
- **说明**: Redis 数据库编号
- **默认值**: `0`
- **示例**: `0`, `1`, `2`

### TASK_QUEUE_MAX_WORKERS
- **说明**: 任务队列最大并发工作数
- **类型**: 整数
- **范围**: 1-1000
- **默认值**: `10`
- **示例**: `10`, `20`, `50`
- **注意**: 
  - 设置过小会导致任务处理缓慢
  - 设置过大会消耗过多系统资源
  - 建议根据服务器 CPU 核心数调整
  - 如果值无效（非整数、超出范围），将使用默认值并输出警告日志

## 配置加载流程

1. 程序启动时调用 `config.LoadConfig()`
2. 尝试加载当前目录的 `.env` 文件（如果不存在会提示但不会报错）
3. 读取环境变量（会覆盖 `.env` 中的值）
4. 如果环境变量为空，使用默认值

## 安全建议

### 开发环境
- ✅ 使用 `.env` 文件
- ✅ `.env` 文件已加入 `.gitignore`
- ✅ 提供 `.env.example` 作为模板

### 生产环境
- ✅ 使用系统环境变量（不要使用 .env 文件）
- ✅ 不要在代码中硬编码敏感信息
- ✅ 使用密钥管理服务（如 AWS Secrets Manager、HashiCorp Vault）
- ✅ 定期轮换密码和密钥

## 示例

### 本地开发

```bash
# .env 文件
SERVER_PORT=8080
DB_DSN=root:123456@tcp(localhost:3306)/gin_web?charset=utf8mb4&parseTime=True&loc=Local
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
TASK_QUEUE_MAX_WORKERS=10
```

### Docker 部署

```yaml
# docker-compose.yml
services:
  app:
    image: gin-web:latest
    environment:
      - SERVER_PORT=8080
      - DB_DSN=root:password@tcp(mysql:3306)/gin_web
      - REDIS_ADDR=redis:6379
      - REDIS_PASSWORD=
      - TASK_QUEUE_MAX_WORKERS=20
```

### Kubernetes 部署

```yaml
# deployment.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
data:
  SERVER_PORT: "8080"
  REDIS_ADDR: "redis:6379"
  TASK_QUEUE_MAX_WORKERS: "20"
---
apiVersion: v1
kind: Secret
metadata:
  name: app-secret
type: Opaque
stringData:
  DB_DSN: "root:password@tcp(mysql:3306)/gin_web"
  REDIS_PASSWORD: "redis_password"
```

## 故障排查

### 配置未生效

检查配置加载顺序：
```bash
# 1. 查看 .env 文件是否存在
ls -la .env

# 2. 查看环境变量
env | grep -E "SERVER_PORT|DB_DSN|REDIS"

# 3. 查看程序日志
# 如果没有找到 .env 文件，会输出：
# "未找到 .env 文件，将使用环境变量或默认配置"
```

### 数据库连接失败

```bash
# 检查 DSN 格式
# 正确: username:password@tcp(host:port)/database?charset=utf8mb4&parseTime=True&loc=Local
# 错误: username:password@host:port/database

# 测试数据库连接
mysql -h host -P port -u username -p database
```

### Redis 连接失败

```bash
# 测试 Redis 连接
redis-cli -h host -p port -a password ping
```

## 参考

- [godotenv 文档](https://github.com/joho/godotenv)
- [GORM 连接字符串](https://gorm.io/docs/connecting_to_the_database.html)
- [go-redis 文档](https://redis.uptrace.dev/)
