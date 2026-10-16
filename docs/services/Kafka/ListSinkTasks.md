# ListSinkTasks

查询转储任务列表。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/connectors/{{connector_id}}/sink-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connector_id
    required    string    path    实例转储ID。
    
    请参考[查询实例](ShowInstance.xml)返回的数据。
```

## 请求示例

```bash
hcloud Kafka ListSinkTasks --cli-profile=profileName --project_id=value --connector_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].task_id
    string    任务ID。
  tasks.[N].task_name
    string    转储任务名称。
  tasks.[N].destination_type
    string    转储任务类型。
  tasks.[N].create_time
    integer    转储任务创建时间戳。
  tasks.[N].status
    string    **参数解释**：
    转储任务状态。
    **取值范围**：
    - PAUSED：暂停。
    - RUNNING：运行中。
    - WAITING：等待中。
    - RESTARTING：重启中。
  tasks.[N].topics
    string    返回任务转存的Topics列表或者正则表达式。
  total_number
    integer    转储任务总数。
  max_tasks
    integer    总的支持任务个数。
  quota_tasks
    integer    任务总数的配额。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "max_tasks": 9,
  "quota_tasks": 10,
  "tasks": [
    {
      "create_time": 1592309487621,
      "destination_type": "OBS",
      "status": "RUNNING",
      "task_id": "2e148bed-3038-4617-8ade-b52e84a33eeb",
      "task_name": "obsTransfer-1122976956",
      "topics": "topic-test"
    }
  ],
  "total_number": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
