# ListTasksInWorkspace

对单个工作共享空间内的任务进行分页查询，支持过滤条件：
- 任务名称（task_name）：支持模糊查询。
- 任务类型（task_type）：支持REAL3D-UNCTRL和REAL3D-CTRL。
- 建模类型（modeling_type）：支持Mesh和Nerf。
- 任务ID（task_ids）：支持同时过滤多个任务ID。
- 任务状态（task_status）：支持同时过滤多个任务状态。
- 创建时间范围（create_time_from和create_time_to）：为UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
- 更新时间范围（update_time_from和update_time_to）：为UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
- 分页参数：偏移量offset（缺省值为0）、每页数量limit（缺省值为10）。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`GET /v1/real3d/{{workspace_id}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    工作共享空间ID。
  --create_time_from
    optional    string    query    创建时间起始。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  --create_time_to
    optional    string    query    创建时间终止。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  --limit
    optional    integer    query    分页大小。
  --modeling_type
    optional    string    query    建模类型。支持Mesh和Nerf。
  --offset
    optional    integer    query    偏移量。查询时忽略的记录数量。
  --task_ids
    optional    array<string>    query    根据任务ID查询。支持过滤多个任务ID。
  --task_name
    optional    string    query    任务名称。支持中文、英文、数字以及“_”字符，长度限制1~50个字符。支持模糊查询。
  --task_status
    optional    array<string>    query    根据任务状态查询。支持过滤多个任务状态。
  --task_type
    optional    array<string>    query    任务类型。支持过滤多种任务类型。
  --update_time_from
    optional    string    query    更新时间起始。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  --update_time_to
    optional    string    query    更新时间终止。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
```

## 请求示例

1. 执行 `hcloud KooMap ListTasksInWorkspace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap ListTasksInWorkspace --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "create_time_from": "value",
    "create_time_to": "value",
    "limit": 1,
    "modeling_type": "value",
    "offset": 1,
    "task_ids": [
      "value1"
    ],
    "task_name": "value",
    "task_status": [
      "value1"
    ],
    "task_type": [
      "value1"
    ],
    "update_time_from": "value",
    "update_time_to": "value"
  }
}
```

```bash
hcloud KooMap ListTasksInWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].task_id
    string    任务ID。
  tasks.[N].task_name
    string    任务名称。
  tasks.[N].task_type
    string    任务类型。
    - REAL3D-UNCTRL（无控建模）
    - REAL3D-CTRL（有控建模）
  tasks.[N].modeling_type
    string    建模类型。
    
    - Mesh：纹理模型实景三维建模。
    - Nerf：显式辐射场实景三维建模。
  tasks.[N].task_description
    string    任务描述。
  tasks.[N].workspace_id
    string    任务所属工作共享空间ID。
  tasks.[N].modeling_params.accuracy
    string    空三精度。取值包括：Highest、High、Medium、Low、Lowest。缺省值：High。
  tasks.[N].modeling_params.key_point_limit
    string    空三关键点数量。取值范围：1000~1000000。缺省值：40000。
  tasks.[N].modeling_params.tie_point_limit
    string    空三连接点数量。取值范围：100~100000。缺省值：4000。
  tasks.[N].modeling_params.mesh_accuracy
    string    Mesh重建质量。枚举值：
    
    - 0：高
    - 1：中
    - 2：低
  tasks.[N].coordinate_sys
    string    建模坐标系。
  tasks.[N].has_marker
    boolean    是否添加了刺点。
  tasks.[N].folder_code
    string    任务绑定的倾斜影像的影像code。
  tasks.[N].create_time
    string    任务创建时间。格式为UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  tasks.[N].update_time
    string    任务更新时间。格式为UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  tasks.[N].tenant_domain_id
    string    华为云IAM租户账号ID。
  tasks.[N].creator
    string    任务创建人。
  tasks.[N].latest_operator
    string    任务最近操作人。
  tasks.[N].task_status
    string    任务当前状态。
    - INIT（初始化）
    - PENDING（等待中）
    - STARTING（启动中）
    - START_FAILED（启动失败）
    - RUNNING（运行中）
    - SUCCESS（运行成功）
    - FAILED（运行失败）
    - STOPPING（停止中）
    - STOP_SUCCESS（已停止）
    - ARCHIVED（已归档）
    - BUNDLE_SUCCESS（空三建模成功）
  tasks.[N].complete_stage
    integer    建模已完成作业步骤数。
  tasks.[N].total_stage
    integer    建模总作业步骤数。
  tasks.[N].task_progress
    string    任务进度。该字段为字符串表示的保留两位小数的浮点型数值，取值范围：0.00~1.00。
  tasks.[N].exec_start_time
    string    任务执行开始时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  tasks.[N].exec_stop_time
    string    任务执行结束时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  tasks.[N].fail_message
    string    失败消息。当任务执行失败时，该字段显示任务的失败原因，用于辅助定位问题。
  tasks.[N].AT_progress
    string    空三建模进度，取值范围：0.00~1.00。展示有控建模任务空三建模阶段的执行进度。因为空三建模仅在有控建模任务中执行，无控建模任务中该字段取值始终为null。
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
  "tasks": [
    {
      "AT_progress": null,
      "complete_stage": 10,
      "coordinate_sys": "WGS84-UTM",
      "create_time": "2023-05-26T07:43:47Z",
      "creator": "xxxx",
      "exec_start_time": "2023-05-26T07:57:00Z",
      "exec_stop_time": "2023-05-26T08:00:00Z",
      "fail_message": null,
      "folder_code": "m73MeiI7ztsJpRTaYE3X-YqeZDWfgpxxx",
      "has_marker": false,
      "latest_operator": "xxxx",
      "modeling_params": {
        "accuracy": "High",
        "blend_intensity": 0,
        "center_x_offset": 0,
        "center_y_offset": 0,
        "center_z_offset": 0,
        "compress_accuracy": 0,
        "intp_accuracy": 0,
        "is_calibration": true,
        "key_point_limit": 40000,
        "mesh_accuracy": 0,
        "tie_point_limit": 4000
      },
      "modeling_type": "Nerf",
      "task_id": "914305233ef7428e8073a95d8042fxxx",
      "task_name": "测试任务1685087027834",
      "task_progress": "1.00",
      "task_status": "SUCCESS",
      "task_type": "REAL3D-UNCTRL",
      "tenant_domain_id": "xxxx",
      "total_stage": 10,
      "update_time": "2023-05-26T08:00:00Z",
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
