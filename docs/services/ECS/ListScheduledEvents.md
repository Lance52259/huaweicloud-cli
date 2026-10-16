# ListScheduledEvents

查询计划事件列表
支持查看过去7天内计划事件

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/instance-scheduled-events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    string    query    事件ID
  --instance_id
    optional    array<string>    query    实例ID
  --limit
    optional    integer    query    每页显示的条目数量
  --marker
    optional    string    query    从marker指定的事件的下一条数据开始查询。
  --publish_since
    optional    string    query    事件发布开始时间
  --publish_until
    optional    string    query    事件发布截至时间
  --state
    optional    array<string>    query    事件状态
  --type
    optional    array<string>    query    事件类型
```

## 请求示例

1. 执行 `hcloud ECS ListScheduledEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS ListScheduledEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "instance_id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "publish_since": "value",
    "publish_until": "value",
    "state": [
      "value1"
    ],
    "type": [
      "value1"
    ]
  }
}
```

```bash
hcloud ECS ListScheduledEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  events.[N].id
    string    事件ID
  events.[N].type
    string    事件类型
  events.[N].state
    string    事件状态
  events.[N].publish_time
    string    事件发布时间
  events.[N].start_time
    string    事件开始时间
  events.[N].finish_time
    string    事件完成时间
  events.[N].not_before
    string    事件计划执行开始时间
  events.[N].not_after
    string    事件计划执行完成时间
  events.[N].not_before_deadline
    string    事件计划执行开始时间deadline
  events.[N].description
    string    事件描述
  events.[N].instance_id
    string    实例ID
  events.[N].execute_options.device
    string    本地盘设备名
  events.[N].execute_options.wwn
    string    本地盘挂载唯一标识
  events.[N].execute_options.serial_number
    string    本地盘序列号
  events.[N].execute_options.resize_target_flavor_id
    string    flavorID
  events.[N].execute_options.migrate_policy
    string    实例迁移策略
  events.[N].execute_options.executor
    string    执行器
  events.[N].source.type
    string    计划事件来源类型
  events.[N].source.host_scheduled_event_id
    string    主机计划事件ID
  page_info.next_marker
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "events": [
    {
      "description": "string",
      "execute_options": {
        "device": "string",
        "executor": "string",
        "migrate_policy": "string",
        "resize_target_flavor_id": "string",
        "serial_number": "string",
        "wwn": "string"
      },
      "finish_time": "string",
      "id": "string",
      "instance_id": "string",
      "not_after": "string",
      "not_before": "string",
      "not_before_deadline": "string",
      "publish_time": "string",
      "source": {
        "host_scheduled_event_id": "string",
        "type": "string"
      },
      "start_time": "string",
      "state": "string",
      "type": "string"
    }
  ],
  "page_info": {
    "next_marker": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
