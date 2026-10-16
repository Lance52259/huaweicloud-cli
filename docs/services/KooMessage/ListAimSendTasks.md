# ListAimSendTasks


根据用户提供的过滤条件查询智能信息发送任务列表，包括：发送任务名称、智能信息模板ID等。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/aim/send-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --begin_time
    optional    string    query    智能信息发送任务创建开始时间。样例：2019-10-12T07:20:50.522Z。
    
    > 需同时传入end_time才能生效，单独传begin_time不会作为过滤条件。缺省：查询最近7天（168小时）数据。
    >
    > 仅支持查询最近1年内创建的智能信息发送任务。
  --end_time
    optional    string    query    智能信息发送任务创建结束时间。样例：2019-10-12T07:20:50.522Z。
    
    > 需同时传入begin_time才能生效，单独传end_time不会作为过滤条件。缺省：查询最近7天（168小时）数据。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
    
    >为提高查询效率，offset+limit须小于等于10000，超出范围查询为空。
  --task_id
    optional    string    query    智能信息发送任务ID。
  --task_name
    optional    string    query    智能信息发送任务名称。
  --task_status
    optional    string    query    智能信息发送任务状态。 
    - Success：创建成功 
    - Fail：创建失败
  --tpl_id
    optional    string    query    智能信息模板ID。
  --tpl_name
    optional    string    query    智能信息模板名称。
```

## 请求示例

1. 执行 `hcloud KooMessage ListAimSendTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListAimSendTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "begin_time": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "task_id": "value",
    "task_name": "value",
    "task_status": "value",
    "tpl_id": "value",
    "tpl_name": "value"
  }
}
```

```bash
hcloud KooMessage ListAimSendTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  aim_send_tasks.[N]
    array<string>    智能信息发送任务。
  page_info.offset
    integer    偏移量，表示从此偏移量开始查询，offset大于等于0。
  page_info.limit
    integer    每页显示的条目数量。
  page_info.total
    integer    总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "aim_send_tasks": [
    {
      "creation_time": "2022-07-19T14:57:20.00Z",
      "failed_short_chains": null,
      "resolve_count": 1,
      "send_count": 2,
      "sms_channel": {
        "sms_sign": "华为云KooMessage"
      },
      "submission_count": 2,
      "success_number": 2,
      "support_resolve_count": -1,
      "task_id": "7cc198c3-91d3-425b-9226-54c27cd7cccc",
      "task_name": "智能信息发送-动态参数",
      "task_state": "Success"
    }
  ],
  "page_info": {
    "limit": 2,
    "offset": 0,
    "total": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
