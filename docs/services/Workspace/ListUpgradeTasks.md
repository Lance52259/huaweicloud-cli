# ListUpgradeTasks

分页查询升级任务列表。
- 支持按任务名称（模糊）、任务类型、执行周期类型、启用状态、上次执行状态条件查询
- 默认按创建时间倒序排序

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/upgrade-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --is_enable
    optional    integer    query    启用状态：0-未启用 1-启用
  --last_execute_status
    optional    string    query    上次执行状态
  --limit
    optional    integer    query    每页数量，默认10，最大100
  --offset
    optional    integer    query    偏移量，默认0
  --scheduled_type
    optional    string    query    执行周期类型：FIXED_TIME-指定时间 DAY-按天 WEEK-按周 MONTH-按月
  --task_id
    optional    string    query    任务id
  --task_name
    optional    string    query    任务名称（支持模糊查询）
  --task_type
    optional    integer    query    任务类型：0-云桌面 1-应用服务器 2-镜像
```

## 请求示例

1. 执行 `hcloud Workspace ListUpgradeTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListUpgradeTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "is_enable": 1,
    "last_execute_status": "value",
    "limit": 1,
    "offset": 1,
    "scheduled_type": "value",
    "task_id": "value",
    "task_name": "value",
    "task_type": 1
  }
}
```

```bash
hcloud Workspace ListUpgradeTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  tasks.[N].id
    string    任务ID
  tasks.[N].task_name
    string    任务名称
  tasks.[N].task_type
    integer    任务类型：0-云桌面 1-应用服务器 2-镜像
  tasks.[N].scheduled_type
    string    执行周期类型：FIXED_TIME-指定时间 DAY-按天 WEEK-按周 MONTH-按月
  tasks.[N].timezone
    string    时区
  tasks.[N].last_execute_status
    string    最近一次执行情况：SUCCESS-成功 FAILED-失败 RUNNING-执行中 WAITING-等待
  tasks.[N].next_execute_time
    string    下次执行时间
  tasks.[N].is_enable
    integer    启用状态：0-未启用 1-启用
  tasks.[N].target_version
    string    目标版本
  tasks.[N].execute_strategy
    integer    执行策略：0-全量下发 1-灰度下发
  tasks.[N].description
    string    任务描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "description": "每日凌晨2点执行桌面升级",
      "execute_strategy": 0,
      "id": "task-001",
      "is_enable": 1,
      "last_execute_status": "SUCCESS",
      "next_execute_time": "2026-05-09T02:00:00Z",
      "scheduled_type": "DAY",
      "target_version": "24.6.3",
      "task_name": "每日桌面升级任务",
      "task_type": 0,
      "timezone": "Asia/Shanghai"
    }
  ],
  "total": 100
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
