# ListReal3DSubTasks

对单个实景三维建模任务内的精修后处理任务进行分页查询，支持过滤条件：
- 实景三维精修后处理任务ID（subtask_id）：支持根据ID查询特定精修后处理任务。
- 实景三维精修后处理任务别名（subtask_name）：支持根据精修后处理任务别名进行模糊查询。
- 实景三维精修后处理任务状态（subtask_status）：支持同时查询多种状态的精修后处理任务。
- 实景三维精修后处理任务创建时间范围（create_time_from和create_time_to）：为UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
- 实景三维精修后处理任务更新时间范围（update_time_from和update_time_to）：为UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
- 分页参数：偏移量offset（缺省值为0）、每页数量limit（缺省值为10）。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`GET /v1/real3d/{{workspace_id}}/tasks/{{task_id}}/subtasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    原始实景三维建模任务ID。
  --workspace_id
    required    string    path    工作共享空间ID。
  --create_time_from
    optional    string    query    创建精修后处理任务的起始时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  --create_time_to
    optional    string    query    创建精修后处理任务的截止时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  --limit
    optional    integer    query    分页大小。
  --offset
    optional    integer    query    偏移量。
  --subtask_id
    optional    string    query    精修后处理任务ID。
  --subtask_name
    optional    string    query    精修后处理任务别名，支持模糊查询。
  --subtask_status
    optional    array<string>    query    根据精修后处理任务状态查询，支持输入多个状态。
  --update_time_from
    optional    string    query    更新精修后处理任务的起始时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  --update_time_to
    optional    string    query    更新精修后处理任务的截止时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
```

## 请求示例

1. 执行 `hcloud KooMap ListReal3DSubTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap ListReal3DSubTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "task_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "create_time_from": "value",
    "create_time_to": "value",
    "limit": 1,
    "offset": 1,
    "subtask_id": "value",
    "subtask_name": "value",
    "subtask_status": [
      "value1"
    ],
    "update_time_from": "value",
    "update_time_to": "value"
  }
}
```

```bash
hcloud KooMap ListReal3DSubTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  subtasks.[N].subtask_id
    string    实景三维精修后处理任务ID。
  subtasks.[N].task_id
    string    原始实景三维建模任务ID。
  subtasks.[N].subtask_name
    string    精修后处理任务别名。
  subtasks.[N].task_name
    string    原始实景三维建模任务名称。
  subtasks.[N].workspace_id
    string    原始实景三维建模任务所属工作共享空间ID。
  subtasks.[N].modeling_params.accuracy
    string    空三精度。取值包括：Highest、High、Medium、Low、Lowest。缺省值：High。
  subtasks.[N].modeling_params.key_point_limit
    string    空三关键点数量。取值范围：1000~1000000。缺省值：40000。
  subtasks.[N].modeling_params.tie_point_limit
    string    空三连接点数量。取值范围：100~100000。缺省值：4000。
  subtasks.[N].modeling_params.mesh_accuracy
    string    Mesh重建质量。枚举值：
    
    - 0：高
    - 1：中
    - 2：低
  subtasks.[N].subtask_status
    string    实景三维精修后处理任务当前状态。
    - INIT（初始化）
    - UPLOADING（上传中）
    - UPLOAD_SUCCESS（上传成功）
    - UPLOAD_FAILED（上传失败）
    - PENDING（等待中）
    - STARTING（启动中）
    - START_FAILED（启动失败）
    - RUNNING（运行中）
    - SUCCESS（运行成功）
    - FAILED（运行失败）
    - STOPPING（停止中）
    - STOP_SUCCESS（已停止）
  subtasks.[N].model_path
    string    模型数据上传路径。
  subtasks.[N].refine_product_id
    string    精修后处理任务成果数据ID。
  subtasks.[N].create_time
    string    精修后处理任务创建时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  subtasks.[N].update_time
    string    精修后处理任务更新时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  subtasks.[N].tenant_domain_id
    string    华为云IAM租户账号ID。
  subtasks.[N].creator
    string    精修后处理任务创建人。
  subtasks.[N].latest_operator
    string    精修后处理任务最近操作人。
  subtasks.[N].subtask_progress
    string    精修后处理任务进度。该字段为保留两位小数的浮点型数值字符串，数值表示范围为0.00~1.00。
  subtasks.[N].exec_start_time
    string    精修后处理任务执行开始时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  subtasks.[N].exec_stop_time
    string    精修后处理任务执行结束时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  subtasks.[N].fail_message
    string    失败消息。当精修后处理任务执行失败时，该字段显示任务的失败原因，用于辅助定位问题。
  page.offset
    integer    偏移量，表示从第几条数据开始查询。
  page.limit
    integer    每页包含的查询记录数量。
  page.total
    integer    符合查询条件的记录总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page": {
    "limit": 2,
    "offset": 0,
    "total": 1
  },
  "subtasks": [
    {
      "create_time": "2023-05-26T07:43:47Z",
      "creator": "xxxx",
      "exec_start_time": null,
      "exec_stop_time": null,
      "fail_message": null,
      "latest_operator": "xxxx",
      "model_path": "obs://real3d/real3d/xxx",
      "modeling_params": {
        "accuracy": "High",
        "key_point_limit": "40000",
        "mesh_accuracy": "0",
        "tie_point_limit": "4000"
      },
      "refine_product_id": "914305233ef7428e8073a95d8042fxxx",
      "subtask_id": "914305233ef7428e8073a95d8042fxxx",
      "subtask_name": "精修后处理任务别名",
      "subtask_progress": null,
      "subtask_status": "INIT",
      "task_id": "aaaaa30b6c5f42cfaf49e01eb690xyyy",
      "task_name": "测试任务1685087027834",
      "tenant_domain_id": "xxxx",
      "update_time": "2023-05-26T07:52:58Z",
      "workspace_id": "c734a30b6c5f42cfaf49e01eb6903xxx"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
