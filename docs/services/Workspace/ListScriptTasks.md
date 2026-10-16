# ListScriptTasks

查询脚本任务列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/script-execution-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --execute_time_end
    optional    string    query    按执行时间查询的终止时间。指定该参数后，返回的结果为此时间之前的所有任务记录。时间格式如：“2021-10-01T12:00:00Z”。
  --execute_time_start
    optional    string    query    按执行时间查询的起始时间。指定该参数后，返回的结果为此时间之后的所有任务记录。时间格式如：“2021-10-01T12:00:00Z”。
  --limit
    optional    integer    query    单次查询的大小[1-100]，默认值10。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --resource_group_id
    optional    array<string>    query    执行脚本的资源组ID。
  --resource_group_type
    optional    string    query    资源组类型。
  --script_id
    optional    string    query    脚本ID。
  --script_name
    optional    string    query    脚本名。
  --status
    optional    string    query    执行情况。
  --task_id
    optional    array<string>    query    执行脚本的任务ID。
  --task_type
    optional    string    query    任务类型(SCRIPT/COMMAND)。
```

## 请求示例

1. 执行 `hcloud Workspace ListScriptTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListScriptTasks --skeleton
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
    "limit": 1,
    "offset": 1,
    "resource_group_id": [
      "value1"
    ],
    "resource_group_type": "value",
    "script_id": "value",
    "script_name": "value",
    "status": "value",
    "task_id": [
      "value1"
    ],
    "task_type": "value"
  }
}
```

```bash
hcloud Workspace ListScriptTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  script_tasks.[N].id
    string    脚本任务ID。
  script_tasks.[N].task_scripts.[N].id
    string    脚本ID。
  script_tasks.[N].task_scripts.[N].name
    string    脚本名称。
  script_tasks.[N].resource_type
    string    资源类型，如DESKTOP。
  script_tasks.[N].resource_ids.[N]
    array<string>    资源ID。
  script_tasks.[N].gray_resource_ids.[N]
    array<string>    资源ID。
  script_tasks.[N].success_num
    integer    task中成功的执行记录数量。
  script_tasks.[N].failed_num
    integer    task中失败的执行记录数量。
  script_tasks.[N].skip_num
    integer    task中跳过的执行记录数量。
  script_tasks.[N].start_time
    string    脚本执行开始时间。
  script_tasks.[N].end_time
    string    脚本执行结束时间。
  script_tasks.[N].status
    string    任务结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "script_tasks": [
    {
      "end_time": "2024-12-25T07:11:02.540Z",
      "failed_num": 0,
      "gray_resource_ids": [
        "string"
      ],
      "id": "sawafaw12414214awfa",
      "resource_ids": [
        "string"
      ],
      "resource_type": "string",
      "skip_num": 0,
      "start_time": "2024-12-25T07:11:02.540Z",
      "status": "string",
      "success_num": 0,
      "task_scripts": [
        {
          "id": "string",
          "name": "string"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
