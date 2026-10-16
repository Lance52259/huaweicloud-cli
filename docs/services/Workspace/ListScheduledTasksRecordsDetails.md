# ListScheduledTasksRecordsDetails

查询定时任务执行记录详情。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/scheduled-tasks/{{task_id}}/records/{{record_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --record_id
    required    string    path    任务执行记录ID。
  --task_id
    required    string    path    任务ID。
  --limit
    required    integer    query    用于分页查询，每页返回的个数，取值范围0~100。
  --offset
    required    integer    query    用于分页查询，查询的起始记录序号，从0开始。
```

## 请求示例

1. 执行 `hcloud Workspace ListScheduledTasksRecordsDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListScheduledTasksRecordsDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "record_id": "value",
    "task_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud Workspace ListScheduledTasksRecordsDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks_records_details.[N].id
    string    任务执行记录详情id。
  tasks_records_details.[N].record_id
    string    任务执行记录id。
  tasks_records_details.[N].desktop_id
    string    桌面id。
  tasks_records_details.[N].desktop_name
    string    桌面名称。
  tasks_records_details.[N].exec_status
    string    执行状态。
  tasks_records_details.[N].exec_script_id
    string    执行脚本id。
  tasks_records_details.[N].result_code
    string    失败或者跳过原因的错误码。
  tasks_records_details.[N].fail_reason
    string    失败或者跳过原因。
  tasks_records_details.[N].start_time
    string    执行开始时间，格式为yyyy-MM-dd HH:mm:ss。
  tasks_records_details.[N].end_time
    string    执行结束时间，格式为yyyy-MM-dd HH:mm:ss。
  tasks_records_details.[N].time_zone
    string    时区。
  total_count
    integer    总个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks_records_details": [
    {
      "desktop_id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
      "desktop_name": "desktop1",
      "end_time": "2022-12-31 09:00:00",
      "exec_script_id": "string",
      "exec_status": "SUCCESS",
      "fail_reason": "任务冲突",
      "id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
      "record_id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
      "result_code": "WKS.000x",
      "start_time": "2022-12-31 09:00:00",
      "time_zone": "Asia/Shanghai"
    }
  ],
  "total_count": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
