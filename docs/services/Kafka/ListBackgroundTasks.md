# ListBackgroundTasks

查询实例的后台任务列表。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --begin_time
    optional    string    query    查询任务的最小时间，格式为YYYYMMDDHHmmss。
  --end_time
    optional    string    query    查询任务的最大时间，格式为YYYYMMDDHHmmss。
  --limit
    optional    integer    query    查询的任务个数。
  --start
    optional    integer    query    开启查询的任务编号。
```

## 请求示例

1. 执行 `hcloud Kafka ListBackgroundTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ListBackgroundTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "end_time": "value",
    "limit": 1,
    "start": 1
  }
}
```

```bash
hcloud Kafka ListBackgroundTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_count
    string    **参数解释**：
    任务数量。
    **取值范围**：
    不涉及。
  tasks.[N].id
    string    **参数解释**：
    任务ID。
    **取值范围**：
    不涉及。
  tasks.[N].name
    string    **参数解释**：
    任务名称。
    **取值范围**：
    不涉及。
  tasks.[N].user_name
    string    **参数解释**：
    用户名。
    **取值范围**：
    不涉及。
  tasks.[N].user_id
    string    **参数解释**：
    用户ID。
    **取值范围**：
    不涉及。
  tasks.[N].params
    string    **参数解释**：
    任务参数。
    **取值范围**：
    不涉及。
  tasks.[N].status
    string    **参数解释**：
    任务状态。
    **取值范围**：
    - CREATED：后台任务状态为创建成功。
    - SUCCESS：后台任务状态为成功。
    - FAILED：后台任务状态为失败。
    - DELETED：后台任务状态为已删除。
    - EXECUTING：后台任务状态为执行中。
    - CANCELLED：定时任务状态为取消。
  tasks.[N].created_at
    string    **参数解释**：
    启动时间。
    **取值范围**：
    不涉及。
  tasks.[N].updated_at
    string    **参数解释**：
    结束时间。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_count": "4",
  "tasks": [
    {
      "created_at": "2020-05-15T03:19:51.046Z",
      "id": "8abfa7b372160bfd0172165864064079",
      "name": "modifyAutoTopic",
      "params": "{\"old_auto_status\":true,\"new_auto_status\":false}",
      "status": "EXECUTING",
      "updated_at": "2020-05-15T03:19:51.065Z",
      "user_id": "3df5acbc24a54fadb62a043c9000a307",
      "user_name": "paas_dms"
    },
    {
      "created_at": "2020-05-15T03:17:17.176Z",
      "id": "8abfa7b372160bfd017216560af83e6e",
      "name": "changeRetentionPolicy",
      "params": "{\"new_retention_policy\":\"produce_reject\",\"origin_retention_policy\":\"time_base\"}",
      "status": "SUCCESS",
      "updated_at": "2020-05-15T03:17:22.162Z",
      "user_id": "3df5acbc24a54fadb62a043c9000a307",
      "user_name": "paas_dms"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
