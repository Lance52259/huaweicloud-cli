# CreateTask

在工作共享空间内新建数据处理任务，新建任务的“成果影像名称”参数可从“校验原始影像文件”接口中获取。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`POST /v1/kmp-control/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --coordination
    required    string    body    成果影像坐标。
  --csv_ids.[N]
    required    array<string>    body    生产资料（csv文件）ID。
  --data_alias.{*}
    required    string    body    成果影像别名。
    key从“校验原始影像文件”接口获取。
    - key：成果影像名称
    - value：成果影像别名
  --data_description.{*}
    required    string    body    成果影像描述。
  --data_ids.[N]
    required    array<string>    body    待处理影像文件ID列表。
  --isClip
    required    string    body    是否为矢量切割。
    - 0：否
    - 1：是
  --isTile
    required    string    body    是否为金字塔切割。
    - 0：否
    - 1：是
  --production_level
    required    string    body    任务输出结果影像级别，当前支持以下级别： L2、L3、L4、L5。
  --task_name
    required    string    body    任务名称，支持中英文、数字和“_”，长度为[1,50]。
  --task_type
    required    string    body    任务类型，当前仅支持ORSIP（卫星影像生产）。
  --workspace_id
    required    string    body    任务所属工作共享空间ID。
  --shape_id
    optional    string    body    矢量数据文件ID，“isClip”为“1”时必填。
  --task_description
    optional    string    body    任务描述，支持中英文、数字和“_”，长度为[0,255]。
```

## 请求示例

1. 执行 `hcloud KooMap CreateTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap CreateTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "coordination": "value",
    "csv_ids": [
      {}
    ],
    "data_alias": {
      "{*}": "value"
    },
    "data_description": {
      "{*}": "value"
    },
    "data_ids": [
      {}
    ],
    "isClip": "value",
    "isTile": "value",
    "production_level": "value",
    "shape_id": "value",
    "task_description": "value",
    "task_name": "value",
    "task_type": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud KooMap CreateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务唯一标识ID。
  workspace_id
    string    工作共享空间ID。
  data_id
    string    数据ID。
  task_name
    string    任务名称。
  creator
    string    创建者ID。
  create_time
    string    创建时间。
  task_status
    string    任务状态。包括INIT（初始化）、RUNNING（运行中）、SUCCESS（执行成功）、ARCHIVED（已归档）、FAILED（执行失败）、STOPPING（停止中）、STOP_SUCCESS（已停止）、STOP_FAILED（停止失败）、START_RUNNING（等待中）。
  task_type
    string    任务类型。
    当前仅支持ORSIP（卫星影像生产）。
  task_description
    string    任务描述。
  exec_start_time
    string    开始操作时间。
    缺省值：null
  exec_stop_time
    string    停止操作时间。
    缺省值：null
  origin_data_alias
    string    原始数据别名。
  production_level
    string    任务输出结果影像级别，当前支持以下级别： L2、L3、L4、L5。
  task_progress
    string    任务执行进度。
  shape_id
    string    矢量数据文件ID，“isClip”为“1”时必填。
  is_deleted
    integer    是否删除。
    - 0：未删除
    - 1：已删除
  image_url
    string    影像链接。
  domain_id
    string    租户ID。
  fail_message
    string    任务失败原因。
  frozen_tag
    string    任务冻结状态。当前仅支持frozen（冻结中）。
  isClip
    string    是否为矢量切割。
    - 0：否
    - 1：是
  isTile
    string    是否为金字塔切割。
    - 0：否
    - 1：是
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2023-02-17T09:27:07Z",
  "creator": "xxxxx",
  "data_id": "[\"ed9313d537dd4cf7a6a7758f942xxxxx\",\"8dc0d6187b8e4f429c2d20d340xxxxxa\"]",
  "domain_id": "234602bf93714dcba145eaa45xxxxxxx",
  "exec_start_time": null,
  "exec_stop_time": null,
  "frozen_tag": null,
  "image_url": null,
  "is_clip": "0",
  "is_deleted": 0,
  "is_tile": "0",
  "origin_data_alias": null,
  "production_level": "L2",
  "shape_id": null,
  "task_description": "测试",
  "task_id": "4d40e927514a40898d23a20155xxxxxx",
  "task_name": "测试",
  "task_progress": "0.0",
  "task_status": "INIT",
  "task_type": "ORSIP",
  "workspace_id": "dfa3527b45a24de6a2d0ddbcb8xxxxxx"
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
