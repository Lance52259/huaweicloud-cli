# ListOperationalTaskDetail

获取运维任务执行信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/operational-tasks/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --category
    optional    string    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    VacuumFull
    **默认取值**：
    VacuumFull
  --end_time
    optional    string    query    **参数解释**：
    结束日期。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页查询，每页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    100
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0
    **默认取值**：
    0
  --start_time
    optional    string    query    **参数解释**：
    开始日期。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --status
    optional    string    query    **参数解释**：
    状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    running、waiting、finished、canceled
    **默认取值**：
    不涉及。
  --task_id
    optional    string    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ListOperationalTaskDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListOperationalTaskDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "status": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud DWS ListOperationalTaskDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].task_id
    string    **参数解释**：
    任务ID。
    **默认取值**：
    不涉及。
  data.[N].task_dead_line
    string    **参数解释**：
    任务截止时间。
    **默认取值**：
    不涉及。
  data.[N].category
    string    **参数解释**：
    分类信息。
    **默认取值**：
    VacuumFull
  data.[N].status
    string    **参数解释**：
    状态。
    **默认取值**：
    不涉及。
  data.[N].time_left
    string    **参数解释**：
    剩余时间。
    **默认取值**：
    不涉及。
  data.[N].start_time
    string    **参数解释**：
    开始时间。
    **默认取值**：
    不涉及。
  data.[N].end_time
    string    **参数解释**：
    结束时间。
    **默认取值**：
    不涉及。
  data.[N].finished_percentage
    string    **参数解释**：
    完成百分比。
    **默认取值**：
    不涉及。
  data.[N].vacuumed_space
    string    **参数解释**：
    任务ID。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_info.vacuum_running_info.[N].database_name
    string    **参数解释**：
    数据库名称。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_info.vacuum_running_info.[N].schema_name
    string    **参数解释**：
    模式名。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_info.vacuum_running_info.[N].table_name
    string    **参数解释**：
    表名。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_info.vacuum_waiting_info.[N].database_name
    string    **参数解释**：
    数据库名称。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_info.vacuum_waiting_info.[N].schema_name
    string    **参数解释**：
    模式名。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_info.vacuum_waiting_info.[N].table_name
    string    **参数解释**：
    表名。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_info.vacuum_finished_info.[N].database_name
    string    **参数解释**：
    数据库名称。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_info.vacuum_finished_info.[N].schema_name
    string    **参数解释**：
    模式名。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_info.vacuum_finished_info.[N].table_name
    string    **参数解释**：
    表名。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_info.vacuum_canceled_info.[N].database_name
    string    **参数解释**：
    数据库名称。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_info.vacuum_canceled_info.[N].schema_name
    string    **参数解释**：
    模式名。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_info.vacuum_canceled_info.[N].table_name
    string    **参数解释**：
    表名。
    **默认取值**：
    不涉及。
  data.[N].vacuum_info.[N]
    array<object>    **参数解释**：
    Vacuum信息。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_num_info.waiting_num
    integer    **参数解释**：
    等待的表数量。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_num_info.running_num
    integer    **参数解释**：
    运行中的表数量。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_num_info.finished_num
    integer    **参数解释**：
    已完成的表数量。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_num_info.canceled_num
    integer    **参数解释**：
    取消的表数量。
    **默认取值**：
    不涉及。
  data.[N].table_vacuum_num_info.total_num
    integer    **参数解释**：
    总数。
    **默认取值**：
    不涉及。
  count
    integer    **参数解释**：
    总条数。
    **默认取值**：
    0
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "category": "VacuumFull",
      "end_time": "2026-01-08T09:00:42Z",
      "finished_percentage": "0",
      "start_time": "2026-01-07T09:00:42Z",
      "status": "Waiting",
      "table_vacuum_info": {
        "vacuum_canceled_info": [],
        "vacuum_finished_info": [],
        "vacuum_running_info": [],
        "vacuum_waiting_info": []
      },
      "table_vacuum_num_info": {
        "canceled_num": 0,
        "finished_num": 0,
        "running_num": 0,
        "waiting_num": 0
      },
      "task_dead_line": "2026-01-07 09:00:42,2026-01-08 09:00:42",
      "task_id": "VacuumFull_h5dUUB0XA2PYQ0I1xg7cvP",
      "time_left": "16h 0m 33s",
      "vacuum_info": [],
      "vacuumed_space": "0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
