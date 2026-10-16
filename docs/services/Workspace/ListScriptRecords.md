# ListScriptRecords

查询脚本执行记录列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/script-execution-records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --execute_time_end
    optional    string    query    按执行时间查询的终止时间。指定该参数后，返回的结果为此时间之前的所有执行记录。时间格式如：“2021-10-01T12:00:00Z”。
  --execute_time_start
    optional    string    query    按执行时间查询的起始时间。指定该参数后，返回的结果为此时间之后的所有执行记录。时间格式如：“2021-10-01T12:00:00Z”。
  --is_first_order
    optional    boolean    query    是否首批执行。
  --limit
    optional    integer    query    单次查询的大小[1-100]，默认值10。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --resource_group_id
    optional    array<string>    query    执行脚本的资源组ID。
  --resource_id
    optional    array<string>    query    执行脚本的资源ID列表。
  --script_id
    optional    array<string>    query    执行的脚本ID。
  --script_name
    optional    array<string>    query    执行的脚本名称。
  --script_task_id
    optional    string    query    执行脚本的任务ID。
  --show_history
    optional    boolean    query    是否查询历史记录，默认为false，为true时需要同时传入resource_id与script_id。
  --status
    optional    string    query    执行脚本的执行情况。
  --task_type
    optional    string    query    执行记录的任务类型(SCRIPT/COMMAND)。
```

## 请求示例

1. 执行 `hcloud Workspace ListScriptRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListScriptRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "execute_time_end": "value",
    "execute_time_start": "value",
    "is_first_order": true,
    "limit": 1,
    "offset": 1,
    "resource_group_id": [
      "value1"
    ],
    "resource_id": [
      "value1"
    ],
    "script_id": [
      "value1"
    ],
    "script_name": [
      "value1"
    ],
    "script_task_id": "value",
    "show_history": true,
    "status": "value",
    "task_type": "value"
  }
}
```

```bash
hcloud Workspace ListScriptRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  script_records.[N].id
    string    脚本执行记录ID。
  script_records.[N].script_id
    string    脚本ID。
  script_records.[N].script_name
    string    脚本名称。
  script_records.[N].script_task_id
    string    脚本执行的任务ID。
  script_records.[N].resource_id
    string    执行脚本的资源ID，如桌面ID。
  script_records.[N].resource_name
    string    执行脚本的资源名称，如桌面名称。
  script_records.[N].resource_type
    string    资源类型，如桌面(DESKTOP)。
  script_records.[N].start_time
    string    脚本执行开始时间。
  script_records.[N].end_time
    string    脚本执行结束时间。
  script_records.[N].status
    string    脚本执行状态。
  script_records.[N].execute_order
    integer    执行批次（默认：0，灰度：1，非灰度：2）。
  script_records.[N].result_code
    string    错误码。
  script_records.[N].reason
    string    原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "script_records": [
    {
      "end_time": "2024-12-25T07:10:49.357Z",
      "execute_order": 0,
      "id": "sawafaw12414214awfa",
      "reason": "string",
      "resource_id": "string",
      "resource_name": "string",
      "resource_type": "string",
      "result_code": "string",
      "script_id": "string",
      "script_name": "string",
      "script_task_id": "string",
      "start_time": "2024-12-25T07:10:49.357Z",
      "status": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
