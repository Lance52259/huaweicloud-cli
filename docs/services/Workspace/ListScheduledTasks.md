# ListScheduledTasks

查询定时任务列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/scheduled-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    用于分页查询，每页返回的个数，取值范围0~50。
  --offset
    required    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --last_status
    optional    string    query    最近一次执行状态。SUCCESS：成功，SKIP：跳过，FAIL：失败。
  --life_cycle_type
    optional    string    query    触发场景类型。POST_CREATE_DESKTOP_SUCCESS：创建桌面成功后，POST_REBUILD_DESKTOP_SUCCESS：重建桌面成功后，POST_REATTACH_DESKTOP_SUCCESS：触发重建的分配用户任务成功后，POST_DESKTOP_DISCONNECTED：桌面断开连接后。
  --scheduled_type
    optional    string    query    执行周期类型。FIXED_TIME：指定时间，DAY：按天，WEEK：按周，MONTH：按月，LIFE_CYCLE：触发式。指定LIFE_CYCLE时，才返回触发式任务。
  --task_name
    optional    string    query    任务名称。
  --task_type
    optional    string    query    任务类型。START：开机，STOP：关机，REBOOT：重启，HIBERNATE：休眠，REBUILD：重建系统盘，EXECUTE_SCRIPT：执行脚本，CREATE_SNAPSHOT：创建EVS镜像。
```

## 请求示例

1. 执行 `hcloud Workspace ListScheduledTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListScheduledTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "last_status": "value",
    "life_cycle_type": "value",
    "limit": 1,
    "offset": 1,
    "scheduled_type": "value",
    "task_name": "value",
    "task_type": "value"
  }
}
```

```bash
hcloud Workspace ListScheduledTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  scheduled_tasks.[N].id
    string    任务id。
  scheduled_tasks.[N].task_name
    string    任务名称。
  scheduled_tasks.[N].task_type
    string    任务类型。START：开机，STOP：关机，REBOOT：重启，HIBERNATE：休眠，REBUILD：重建系统盘，EXECUTE_SCRIPT：执行脚本，CREATE_SNAPSHOT：创建快照，DELETE_BLACK_ECS：删除桌面
  scheduled_tasks.[N].scheduled_type
    string    执行周期。FIXED_TIME：指定时间，DAY：按天，WEEK：按周，MONTH：按月。
  scheduled_tasks.[N].life_cycle_type
    string    触发场景类型。
  scheduled_tasks.[N].life_cycle_exec_period
    integer    触发式任务执行周期，单位分钟。最小1分钟，最大10080分钟（7天），默认1440分钟（1天）。
  scheduled_tasks.[N].last_status
    string    最近一次执行状态。SUCCESS：成功，SKIP：跳过，FAIL：失败。
  scheduled_tasks.[N].next_execution_time
    string    下一次执行时间。格式为yyyy-MM-dd HH:mm:ss。
  scheduled_tasks.[N].expire_time
    string    到期时间，格式为yyyy-MM-dd HH:mm:ss。
  scheduled_tasks.[N].enable
    boolean    是否启用。
  scheduled_tasks.[N].description
    string    描述。
  scheduled_tasks.[N].priority
    integer    优先级。触发式任务使用。
  scheduled_tasks.[N].time_zone
    string    时区。
  scheduled_tasks.[N].wait_time
    integer    触发式任务触发后，等待时长。
  scheduled_tasks.[N].extra_params
    string    扩展参数，json格式。
  total_count
    integer    总个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "scheduled_tasks": [
    {
      "description": "一个描述。",
      "enable": true,
      "id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
      "last_status": "SUCCESS",
      "life_cycle_type": "string",
      "next_execution_time": "2022-12-23 09:00:00",
      "priority": 0,
      "scheduled_type": "FIXED_TIME",
      "task_name": "测试任务",
      "task_type": "START",
      "time_zone": "string",
      "wait_time": 0
    }
  ],
  "total_count": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
