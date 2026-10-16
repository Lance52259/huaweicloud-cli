# UpdateReal3DTask

该接口用于更新任务信息，包括名称、类型、描述、建模影像ID、建模参数以及建模坐标系。任务更新成功后状态更新为初始化（INIT）。仅支持更新非运行状态且未完成的任务：

- 初始化（INIT）
- 启动失败（START_FAILED）
- 运行失败（FAILED）
- 已停止（STOP_SUCCESS）

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`PUT /v1/real3d/{{workspace_id}}/tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    实景三维任务ID。
  --workspace_id
    required    string    path    工作共享空间ID。
  --coordinate_sys
    optional    string    body    建模坐标系。缺省值：WGS84-UTM。
  --folder_code
    optional    string    body    需要进行三维重建的倾斜影像的影像code。
  --modeling_params.accuracy
    optional    string    body    空三精度。取值包括：Highest、High、Medium、Low、Lowest。缺省值：High。
  --modeling_params.key_point_limit
    optional    string    body    空三关键点数量。取值范围：1000~1000000。缺省值：40000。
  --modeling_params.mesh_accuracy
    optional    string    body    Mesh重建质量。枚举值：
    
    - 0：高
    - 1：中
    - 2：低
  --modeling_params.tie_point_limit
    optional    string    body    空三连接点数量。取值范围：100~100000。缺省值：4000。
  --modeling_type
    optional    string    body    建模类型。
    
    - Mesh：纹理模型实景三维建模。
    - Nerf：显式辐射场实景三维建模。
  --task_description
    optional    string    body    任务描述。支持中文、英文、数字以及“_”字符，长度限制255个字符以内。
  --task_name
    optional    string    body    任务名称。支持中文、英文、数字以及“_”字符，长度限制1~50个字符。
  --task_type
    optional    string    body    任务类型。
    
    - REAL3D-CTRL：实景三维有控建模
    - REAL3D-UNCTRL：实景三维无控建模
```

## 请求示例

1. 执行 `hcloud KooMap UpdateReal3DTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap UpdateReal3DTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "coordinate_sys": "value",
    "folder_code": "value",
    "modeling_params": {
      "accuracy": "value",
      "key_point_limit": "value",
      "mesh_accuracy": "value",
      "tie_point_limit": "value"
    },
    "modeling_type": "value",
    "task_description": "value",
    "task_name": "value",
    "task_type": "value"
  },
  "path": {
    "task_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud KooMap UpdateReal3DTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID。
  task_name
    string    任务名称。
  task_type
    string    任务类型。
    - REAL3D-UNCTRL（无控建模）
    - REAL3D-CTRL（有控建模）
  modeling_type
    string    建模类型。
    
    - Mesh：纹理模型实景三维建模。
    - Nerf：显式辐射场实景三维建模。
  task_description
    string    任务描述。
  workspace_id
    string    任务所属工作共享空间ID。
  modeling_params.accuracy
    string    空三精度。取值包括：Highest、High、Medium、Low、Lowest。缺省值：High。
  modeling_params.key_point_limit
    string    空三关键点数量。取值范围：1000~1000000。缺省值：40000。
  modeling_params.tie_point_limit
    string    空三连接点数量。取值范围：100~100000。缺省值：4000。
  modeling_params.mesh_accuracy
    string    Mesh重建质量。枚举值：
    
    - 0：高
    - 1：中
    - 2：低
  coordinate_sys
    string    建模坐标系。
  has_marker
    boolean    是否添加了刺点。
  folder_code
    string    任务绑定的倾斜影像的影像code。
  create_time
    string    任务创建时间。格式为UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  update_time
    string    任务更新时间。格式为UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  tenant_domain_id
    string    华为云IAM租户账号ID。
  creator
    string    任务创建人。
  latest_operator
    string    任务最近操作人。
  task_status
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
  complete_stage
    integer    建模已完成作业步骤数。
  total_stage
    integer    建模总作业步骤数。
  task_progress
    string    任务进度。该字段为字符串表示的保留两位小数的浮点型数值，取值范围：0.00~1.00。
  exec_start_time
    string    任务执行开始时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  exec_stop_time
    string    任务执行结束时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  fail_message
    string    失败消息。当任务执行失败时，该字段显示任务的失败原因，用于辅助定位问题。
  AT_progress
    string    空三建模进度，取值范围：0.00~1.00。展示有控建模任务空三建模阶段的执行进度。因为空三建模仅在有控建模任务中执行，无控建模任务中该字段取值始终为null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "AT_progress": null,
  "complete_stage": null,
  "coordinate_sys": "WGS84-UTM",
  "create_time": "2023-05-26T07:43:47Z",
  "creator": "xxxx",
  "exec_start_time": null,
  "exec_stop_time": null,
  "fail_message": null,
  "folder_code": "m73MeiI7ztsJpRTaYE3X-YqeZDWfgpxxx",
  "has_marker": false,
  "latest_operator": "xxxx",
  "modeling_params": {
    "accuracy": "High",
    "key_point_limit": "40000",
    "mesh_accuracy": "0",
    "tie_point_limit": "4000"
  },
  "modeling_type": "Nerf",
  "task_id": "914305233ef7428e8073a95d8042fxxx",
  "task_name": "测试任务1685087027834",
  "task_progress": null,
  "task_status": "INIT",
  "task_type": "REAL3D-CTRL",
  "tenant_domain_id": "xxxx",
  "total_stage": null,
  "update_time": "2023-05-26T07:52:58Z",
  "workspace_id": "c734a30b6c5f42cfaf49e01eb6903xxx"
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
