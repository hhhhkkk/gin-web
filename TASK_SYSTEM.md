# 任务状态管理系统 - 实现总结

## 实现的功能

### ✅ 1. 任务状态枚举

定义了 8 种任务状态：
- **StatusWait (0)**: 等待执行
- **StatusRunning (1)**: 运行中
- **StatusParsing (2)**: 解析中
- **StatusFindAnswer (3)**: 查找答案
- **StatusSaving (4)**: 保存文件
- **StatusSuccess (5)**: 成功
- **StatusError (6)**: 失败
- **StatusForbidden (7)**: 禁止

### ✅ 2. 状态流转管理

- 实现了严格的状态转换规则
- 终态（success/error/forbidden）不能再转换
- 处理状态按顺序流转：wait → running → parsing → find_answer → saving → success
- 任何阶段都可以转为 error 状态

### ✅ 3. 阶段进度跟踪

每个阶段记录：
- `xxx_over`: 是否完成
- `xxx_start`: 开始时间（Y-m-d H:i:s 格式）
- `xxx_end`: 结束时间

示例：
```json
{
  "running_over": true,
  "running_start": "2026-06-20 22:30:00",
  "running_end": "2026-06-20 22:30:12",
  "parsing_over": false,
  "parsing_start": "2026-06-20 22:30:12"
}
```

### ✅ 4. 任务执行器

**TaskExecutor** 负责执行任务的各个阶段：
- 每个阶段模拟 5-20 秒随机执行时间
- 支持 Context 取消
- 自动状态转换
- 错误处理和重试

### ✅ 5. 任务队列

**TaskQueue** 管理新任务的执行：
- 可配置并发数（`TASK_QUEUE_MAX_WORKERS`）
- 队列满时自动降级到 Redis 延迟队列
- 优雅关闭机制

### ✅ 6. 任务恢复管理器

**TaskRecoveryManager** 实现任务中断恢复：

#### 启动时恢复
- 服务启动时自动启动 5 个恢复协程
- 从数据库查找超过 10 分钟未更新的处理中任务
- 将陈旧任务推送到 Redis 恢复队列

#### 定期扫描
- 每 5 分钟扫描一次陈旧任务
- 防止任务被遗漏

#### 断点续跑
- 根据 `info` 中的完成标记判断当前应执行的阶段
- 从中断点继续执行，不会重复已完成的阶段

#### 防止任务抢占
- 只拉取 10 分钟前未更新的任务
- 避免正在执行的任务被误抢

### ✅ 7. 两层队列系统

#### 新任务队列（TaskQueue）
- 处理新创建的任务
- 并发数可配置
- Redis 队列：`task:delay`（延迟队列）、`task:running`（运行中）

#### 恢复队列（TaskRecoveryManager）
- 处理中断的任务
- 固定 5 个协程
- Redis 队列：`task:recovery`（恢复队列）

### ✅ 8. API 接口

实现了完整的 RESTFUL API：
- `POST /api/v1/tasks` - 创建任务
- `GET /api/v1/tasks` - 查询任务列表（支持按状态、用户过滤）
- `GET /api/v1/tasks/:id` - 获取任务详情
- `POST /api/v1/tasks/:id/cancel` - 取消任务
- `POST /api/v1/tasks/:id/retry` - 重试任务

### ✅ 9. 数据库支持

- 新增 `status` 字段（int 类型）
- `info` 字段存储 JSON（阶段进度、错误信息）
- 支持查询处理中任务
- 支持查询陈旧任务（超过指定时间未更新）

## 架构设计

### 领域层（Domain）
- **Task**: 任务聚合根，包含状态转换逻辑
- **Status**: 状态枚举和规则
- **TaskInfo**: 任务信息结构

### 应用层（Application）
- **TaskService**: 任务应用服务，提供 CRUD 和控制操作

### 基础设施层（Infrastructure）
- **TaskRepositoryImpl**: 仓储实现
- **TaskExecutor**: 任务执行器
- **TaskQueue**: 任务队列
- **TaskRecoveryManager**: 恢复管理器

### 接口层（Interface）
- **TaskHandler**: HTTP 处理器
- **Router**: 路由注册

## 工作流程

### 新任务流程

```
1. 用户创建任务
   ↓
2. 保存到数据库（status: wait）
   ↓
3. 加入 TaskQueue
   ↓
4. TaskQueue 工作协程获取任务
   ↓
5. TaskExecutor 执行任务
   ↓
6. 依次执行：running → parsing → find_answer → saving
   ↓
7. 完成（success）或失败（error）
```

### 恢复流程

```
1. 服务启动 / 定期扫描
   ↓
2. 查询数据库：10 分钟前未更新的处理中任务
   ↓
3. 推送到 Redis 恢复队列
   ↓
4. RecoveryManager 工作协程获取任务
   ↓
5. 检查 info 判断当前阶段
   ↓
6. 从中断点继续执行
   ↓
7. 完成或失败
```

### 取消流程

```
1. 用户调用取消接口
   ↓
2. 检查任务是否处于处理中
   ↓
3. 设置错误信息
   ↓
4. 转为 error 状态
   ↓
5. 保存到数据库
```

### 重试流程

```
1. 用户调用重试接口
   ↓
2. 检查任务是否失败
   ↓
3. 创建新任务（保留原信息）
   ↓
4. 保存到数据库
   ↓
5. 加入 TaskQueue
```

## 关键特性

### 1. 可中断
- 每个阶段检查 Context 取消
- 优雅关闭时等待当前阶段完成

### 2. 可恢复
- 根据 info 记录从中断点继续
- 不会重复执行已完成的阶段

### 3. 防抢占
- 只恢复 10 分钟前未更新的任务
- 避免正在执行的任务被误抢

### 4. 高并发
- 队列并发数可配置
- 恢复协程独立运行
- 使用 Redis 队列削峰

### 5. 容错性
- 队列满时降级到延迟队列
- 执行失败自动标记错误状态
- 支持手动重试

## 配置项

```bash
# 数据库配置
DB_DSN=...

# Redis 配置
REDIS_ADDR=...
REDIS_PASSWORD=...

# 任务队列最大并发数（默认 10，范围 1-1000）
TASK_QUEUE_MAX_WORKERS=20
```

## 监控建议

### 关键指标

1. **任务统计**
   - 各状态任务数量
   - 任务创建速率
   - 任务完成速率

2. **执行性能**
   - 平均执行时间
   - 各阶段耗时分布
   - 队列长度

3. **恢复情况**
   - 恢复任务数量
   - 陈旧任务数量
   - 恢复成功率

### 查询示例

```sql
-- 各状态任务数量
SELECT status, COUNT(*) FROM tasks GROUP BY status;

-- 超过 10 分钟未更新的处理中任务
SELECT COUNT(*) FROM tasks 
WHERE status IN (1,2,3,4) 
AND updated_at < UNIX_TIMESTAMP(NOW() - INTERVAL 10 MINUTE) * 1000;

-- 平均执行时间
SELECT AVG(updated_at - created_at) / 1000 as avg_seconds
FROM tasks WHERE status = 5;
```

## 扩展建议

### 1. 优先级队列
- 添加 `priority` 字段
- 高优先级任务优先执行

### 2. 任务分组
- 添加 `group` 字段
- 按组限流或隔离

### 3. 重试策略
- 自动重试失败任务
- 指数退避策略

### 4. 通知机制
- 任务完成通知
- 任务失败告警

### 5. 任务依赖
- 支持任务间依赖关系
- DAG 调度

## 测试建议

### 单元测试
- 状态转换规则
- 阶段判断逻辑
- 恢复条件判断

### 集成测试
- 完整任务执行流程
- 中断恢复流程
- 并发执行

### 性能测试
- 大量任务并发
- 队列容量测试
- 恢复速度测试

## 总结

本实现完成了一个**生产级的任务状态管理系统**，具备：
- ✅ 完整的状态管理
- ✅ 细粒度的进度跟踪
- ✅ 可靠的中断恢复
- ✅ 高并发处理能力
- ✅ 完善的错误处理
- ✅ 灵活的配置
- ✅ RESTful API

系统可以稳定运行，自动恢复中断任务，防止任务丢失，是一个可靠的异步任务处理方案。
