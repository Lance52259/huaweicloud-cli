# ShowDesktopPoolsScriptExecTasks

桌面池的脚本执行任务列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktop-pools/script-execution-tasks/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_pool_id
    optional    string    query    桌面池id。
  --execute_time_end
    optional    string    query    按执行时间查询的终止时间。指定该参数后，返回的结果为此时间之前的所有任务记录。时间格式如：“2021-10-01T12:00:00Z”。
  --execute_time_start
    optional    string    query    按执行时间查询的起始时间。指定该参数后，返回的结果为此时间之后的所有任务记录。时间格式如：“2021-10-01T12:00:00Z”。
  --limit
    optional    integer    query    用于分页查询，返回桌面数量限制。取值范围0-100，默认值是10。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --script_id
    optional    string    query    脚本id。
  --script_name
    optional    string    query    脚本名称。
  --status
    optional    string    query    执行情况。SUCCESS：成功，FAILED：失败，RUNNING：执行中，WAITING：等待。
  --task_id
    optional    array<string>    query    任务id。
  --task_type
    optional    string    query    查询的任务类型。支持SCRIPT、COMMAND。
```

## 请求示例

1. 执行 `hcloud Workspace ShowDesktopPoolsScriptExecTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ShowDesktopPoolsScriptExecTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desktop_pool_id": "value",
    "execute_time_end": "value",
    "execute_time_start": "value",
    "limit": 1,
    "offset": 1,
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
hcloud Workspace ShowDesktopPoolsScriptExecTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  script_execution_tasks.[N].id
    string    任务id。
  script_execution_tasks.[N].desktop_pool_id
    string    桌面池id。
  script_execution_tasks.[N].desktop_pool_name
    string    桌面池名称。
  script_execution_tasks.[N].scripts.[N].id
    string    脚本id。
  script_execution_tasks.[N].scripts.[N].name
    string    脚本名称。
  script_execution_tasks.[N].command_content
    string    执行的命令行。
  script_execution_tasks.[N].command_type
    string    命令行类型。
    - POWERSHELL：WINDOWS系统使用。
    - BAT：WINDOWS系统使用。
    - SHELL：LINUX系统使用。
  script_execution_tasks.[N].start_time
    string    任务开始时间，格式为：yyyy-MM-ddTHH:mm:ssZ。
  script_execution_tasks.[N].end_time
    string    任务结束时间，格式为：yyyy-MM-ddTHH:mm:ssZ。
  script_execution_tasks.[N].status
    string    任务状态，值含：
    - FINISH：已完成。
    - FAILED：失败。
    - RUNNING：运行中。
    - INIT： 初始化。
  script_execution_tasks.[N].success_num
    integer    成功数量。
  script_execution_tasks.[N].failed_num
    integer    失败数量。
  script_execution_tasks.[N].skip_num
    integer    跳过数量。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "script_execution_tasks": [
    {
      "command_content": "string",
      "command_type": "string",
      "desktop_pool_id": "string",
      "desktop_pool_name": "string",
      "end_time": "string",
      "failed_num": 0,
      "id": "string",
      "scripts": [
        {
          "id": "string",
          "name": "string"
        }
      ],
      "skip_num": 0,
      "start_time": "string",
      "status": "string",
      "success_num": 0
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
