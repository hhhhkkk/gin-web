# 任务管理 API 文档

## 概述

任务管理系统实现了完整的任务生命周期管理，包括创建、执行、状态跟踪、取消、重试和自动恢复功能。

## 任务状态

任务有以下几种状态：

| 状态码 | 状态名 | 说明 |
|-------|--------|------|
| 0 | wait | 等待执行 |
| 1 | running | 运行中 |
| 2 | parsing | 解析中 |
| 3 | find_answer | 查找答案 |
| 4 | saving | 保存文件 |
| 5 | success | 成功 |
| 6 | error | 失败 |
| 7 | forbidden | 禁止 |

### 状态流转

```
wait → running → parsing → find_answer → saving → success
                ↓           ↓              ↓        ↓
                └───────────┴──────────────┴────→ error
```

## API 接口

### 1. 创建任务

**接口**: `POST /api/v1/tasks`

**请求体**:
```json
{
  "filename": "test.txt",
  "filepath": "/path/to/test.txt",
  "uid": 1
}
```

**成功响应**:
```json
{
  "code": 200,
  "message": "创建成功",
  "data": {
    "id": 1,
    "filename": "test.txt",
    "filepath": "/path/to/test.txt",
    "uid": 1,
    "status": "wait",
    "status_int": 0,
    "info": {
      "running_over": false,
      "parsing_over": false,
      "find_answer_over": false,
      "saving_over": false
    },
    "created_at": 1718894400,
    "updated_at": 1718894400
  }
}
```

**示例**:
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "filename": "test.txt",
    "filepath": "/path/to/test.txt",
    "uid": 1
  }'
```

### 2. 查询任务列表

**接口**: `GET /api/v1/tasks`

**查询参数**:
- `filename` (可选): 文件名（模糊查询）
- `filepath` (可选): 文件路径（精确查询）
- `uid` (可选): 用户 ID
- `status` (可选): 任务状态（0-7）
- `page` (可选): 页码，默认 1
- `size` (可选): 每页数量，默认 10，最大 100

**成功响应**:
```json
{
  "code": 200,
  "message": "查询成功",
  "data": [
    {
      "id": 1,
      "filename": "test.txt",
      "filepath": "/path/to/test.txt",
      "uid": 1,
      "status": "running",
      "status_int": 1,
      "info": {
        "running_over": false,
        "running_start": "2026-06-20 22:30:00",
        "parsing_over": false,
        "find_answer_over": false,
        "saving_over": false
      },
      "created_at": 1718894400,
      "updated_at": 1718894410
    }
  ],
  "page": 1,
  "size": 10
}
```

**示例**:
```bash
# 查询所有任务
curl "http://localhost:8080/api/v1/tasks?page=1&size=10"

# 按状态查询（查询运行中的任务）
curl "http://localhost:8080/api/v1/tasks?status=1"

# 按用户 ID 查询
curl "http://localhost:8080/api/v1/tasks?uid=1"

# 组合查询
curl "http://localhost:8080/api/v1/tasks?uid=1&status=5&page=1&size=20"
```

### 3. 获取任务详情

**接口**: `GET /api/v1/tasks/:id`

**成功响应**:
```json
{
  "code": 200,
  "message": "查询成功",
  "data": {
    "id": 1,
    "filename": "test.txt",
    "filepath": "/path/to/test.txt",
    "uid": 1,
    "status": "parsing",
    "status_int": 2,
    "info": {
      "running_over": true,
      "running_start": "2026-06-20 22:30:00",
      "running_end": "2026-06-20 22:30:15",
      "parsing_over": false,
      "parsing_start": "2026-06-20 22:30:15",
      "find_answer_over": false,
      "saving_over": false
    },
    "created_at": 1718894400,
    "updated_at": 1718894415
  }
}
```

**示例**:
```bash
curl http://localhost:8080/api/v1/tasks/1
```

### 4. 取消任务

**接口**: `POST /api/v1/tasks/:id/cancel`

**说明**: 只能取消处理中（running、parsing、find_answer、saving）的任务。

**成功响应**:
```json
{
  "code": 200,
  "message": "取消成功"
}
```

**错误响应**:
```json
{
  "code": 500,
  "message": "task is not processing, cannot cancel"
}
```

**示例**:
```bash
curl -X POST http://localhost:8080/api/v1/tasks/1/cancel
```

### 5. 重试任务

**接口**: `POST /api/v1/tasks/:id/retry`

**说明**: 只能重试失败（error）状态的任务。重试会创建一个新的任务实例。

**成功响应**:
```json
{
  "code": 200,
  "message": "重试成功"
}
```

**错误响应**:
```json
{
  "code": 500,
  "message": "task is not in error status, cannot retry"
}
```

**示例**:
```bash
curl -X POST http://localhost:8080/api/v1/tasks/1/retry
```

## 任务执行流程

### 1. 创建任务

1. 用户通过 API 创建任务
2. 任务保存到数据库（状态: wait）
3. 任务 ID 加入执行队列

### 2. 任务执行

每个任务依次执行以下阶段：

1. **运行阶段** (running)
   - 模拟执行 5-20 秒
   - info 记录: `running_start`, `running_end`, `running_over`

2. **解析阶段** (parsing)
   - 模拟执行 5-20 秒
   - info 记录: `parsing_start`, `parsing_end`, `parsing_over`

3. **查找答案阶段** (find_answer)
   - 模拟执行 5-20 秒
   - info 记录: `find_answer_start`, `find_answer_end`, `find_answer_over`

4. **保存阶段** (saving)
   - 模拟执行 5-20 秒
   - info 记录: `saving_start`, `saving_end`, `saving_over`

5. **完成** (success)
   - 所有阶段完成

### 3. 任务中断与恢复

**中断情况**:
- 服务重启
- 进程崩溃
- 超时（超过 10 分钟未更新）

**恢复机制**:
1. 服务启动时，恢复管理器自动启动 5 个恢复协程
2. 定期扫描数据库，查找超过 10 分钟未更新的处理中任务
3. 将陈旧任务加入 Redis 恢复队列
4. 恢复协程从队列获取任务并继续执行
5. 根据 info 中的完成标记，从中断点继续执行

**示例**:

如果任务在 `parsing` 阶段中断：
```json
{
  "status": "parsing",
  "info": {
    "running_over": true,
    "parsing_over": false  // 解析未完成
  }
}
```

恢复后会从 `parsing` 阶段继续执行。

## Info 字段说明

任务的 `info` 字段记录了每个阶段的执行情况：

```json
{
  "running_over": true,                    // 运行阶段是否完成
  "running_start": "2026-06-20 22:30:00", // 运行阶段开始时间
  "running_end": "2026-06-20 22:30:12",   // 运行阶段结束时间
  
  "parsing_over": true,                    // 解析阶段是否完成
  "parsing_start": "2026-06-20 22:30:12",
  "parsing_end": "2026-06-20 22:30:25",
  
  "find_answer_over": true,
  "find_answer_start": "2026-06-20 22:30:25",
  "find_answer_end": "2026-06-20 22:30:38",
  
  "saving_over": true,
  "saving_start": "2026-06-20 22:30:38",
  "saving_end": "2026-06-20 22:30:50",
  
  "error_message": "",                     // 错误信息（失败时）
  "extra": {}                              // 自定义扩展字段
}
```

## 系统架构

### 组件

1. **TaskQueue**: 新任务执行队列（可配置并发数）
2. **TaskRecoveryManager**: 任务恢复管理器（固定 5 个协程）
3. **TaskExecutor**: 任务执行器（实际执行任务逻辑）
4. **Redis**: 
   - `task:delay`: 延迟队列（队列满时）
   - `task:running`: 运行中任务列表
   - `task:recovery`: 恢复队列

### 配置

```bash
# 任务队列最大并发数（默认 10）
TASK_QUEUE_MAX_WORKERS=20
```

### 监控指标

- 处理中任务数量
- 等待任务数量
- 成功任务数量
- 失败任务数量
- 平均执行时间
- 恢复任务数量

## 常见问题

### Q: 任务创建后多久开始执行？
A: 如果队列未满，立即开始执行。如果队列满了，会先进入延迟队列。

### Q: 任务执行失败后怎么办？
A: 可以通过 `/tasks/:id/retry` 接口重试任务。

### Q: 如何查看任务当前执行到哪个阶段？
A: 查看任务的 `status` 和 `info` 字段，`info` 中记录了每个阶段的完成情况。

### Q: 服务重启后，正在执行的任务会丢失吗？
A: 不会。恢复管理器会在启动后自动查找并恢复超过 10 分钟未更新的任务。

### Q: 如何增加任务处理速度？
A: 调整 `TASK_QUEUE_MAX_WORKERS` 环境变量，增加并发数。

### Q: 为什么有些任务一直处于运行中？
A: 可能是进程崩溃或长时间阻塞。等待 10 分钟后，恢复管理器会自动接管并重新执行。
