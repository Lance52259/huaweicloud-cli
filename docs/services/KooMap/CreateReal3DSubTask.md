# CreateReal3DSubTask

每个精修后处理任务必须绑定一个已完成的建模类型为“显式辐射场”的任务，且单个任务允许创建的精修后处理任务上限为10个、名称不能重复（大小写不敏感）。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`POST /v1/real3d/{{workspace_id}}/tasks/{{task_id}}/subtasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    原始实景三维建模任务ID。
  --workspace_id
    required    string    path    工作共享空间ID。
  --subtask_name
    required    string    body    精修后处理任务名称。支持中文、英文、数字以及“_”字符，长度限制1~50个字符。
```

## 请求示例

```bash
hcloud KooMap CreateReal3DSubTask --cli-profile=profileName --task_id=value --workspace_id=value --subtask_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  subtask_id
    string    实景三维精修后处理任务ID。
  task_id
    string    原始实景三维建模任务ID。
  subtask_name
    string    精修后处理任务别名。
  task_name
    string    原始实景三维建模任务名称。
  workspace_id
    string    原始实景三维建模任务所属工作共享空间ID。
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
  subtask_status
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
  model_path
    string    模型数据上传路径。
  refine_product_id
    string    精修后处理任务成果数据ID。
  create_time
    string    精修后处理任务创建时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  update_time
    string    精修后处理任务更新时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  tenant_domain_id
    string    华为云IAM租户账号ID。
  creator
    string    精修后处理任务创建人。
  latest_operator
    string    精修后处理任务最近操作人。
  subtask_progress
    string    精修后处理任务进度。该字段为保留两位小数的浮点型数值字符串，数值表示范围为0.00~1.00。
  exec_start_time
    string    精修后处理任务执行开始时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  exec_stop_time
    string    精修后处理任务执行结束时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  fail_message
    string    失败消息。当精修后处理任务执行失败时，该字段显示任务的失败原因，用于辅助定位问题。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
