# ListTaskInfo

根据设置的过滤条件（任务状态）分页查询任务。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`GET /v1/kmp-control/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    分页大小。
  --offset
    required    integer    query    偏移量，从第几条记录开始查询。
  --workspace_id
    required    string    query    任务所属工作共享空间ID。
  --create_time_end
    optional    string    query    创建结束时间。格式为UTC标准时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  --create_time_start
    optional    string    query    创建开始时间。格式为UTC标准时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  --task_name
    optional    string    query    任务名称，支持模糊查询。
  --task_status
    optional    array<string>    query    任务状态。包括INIT（初始化）、RUNNING（运行中）、SUCCESS（执行成功）、ARCHIVED（已归档）、FAILED（执行失败）、STOPPING（停止中）、STOP_SUCCESS（已停止）、STOP_FAILD（停止失败）、START_RUNNING（等待中）。
```

## 请求示例

1. 执行 `hcloud KooMap ListTaskInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap ListTaskInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "create_time_end": "value",
    "create_time_start": "value",
    "limit": 1,
    "offset": 1,
    "task_name": "value",
    "task_status": [
      "value1"
    ],
    "workspace_id": "value"
  }
}
```

```bash
hcloud KooMap ListTaskInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page.offset
    integer    偏移量，表示从第几条数据开始查询。
  page.limit
    integer    每页包含的查询记录数量。
  page.total
    integer    符合查询条件的记录总数。
  data.[N].task_id
    string    任务唯一标识ID。
  data.[N].workspace_id
    string    工作共享空间ID。
  data.[N].data_id
    string    数据ID。
  data.[N].task_name
    string    任务名称。
  data.[N].creator
    string    创建者ID。
  data.[N].create_time
    string    创建时间。
  data.[N].task_status
    string    任务状态。包括INIT（初始化）、RUNNING（运行中）、SUCCESS（执行成功）、ARCHIVED（已归档）、FAILED（执行失败）、STOPPING（停止中）、STOP_SUCCESS（已停止）、STOP_FAILED（停止失败）、START_RUNNING（等待中）。
  data.[N].task_type
    string    任务类型。
    当前仅支持ORSIP（卫星影像生产）。
  data.[N].task_description
    string    任务描述。
  data.[N].exec_start_time
    string    开始操作时间。
    缺省值：null
  data.[N].exec_stop_time
    string    停止操作时间。
    缺省值：null
  data.[N].origin_data_alias
    string    原始数据别名。
  data.[N].production_level
    string    任务输出结果影像级别，当前支持以下级别： L2、L3、L4、L5。
  data.[N].task_progress
    string    任务执行进度。
  data.[N].shape_id
    string    矢量数据文件ID，“isClip”为“1”时必填。
  data.[N].is_deleted
    integer    是否删除。
    - 0：未删除
    - 1：已删除
  data.[N].image_url
    string    影像链接。
  data.[N].domain_id
    string    租户ID。
  data.[N].fail_message
    string    任务失败原因。
  data.[N].frozen_tag
    string    任务冻结状态。当前仅支持frozen（冻结中）。
  data.[N].isClip
    string    是否为矢量切割。
    - 0：否
    - 1：是
  data.[N].isTile
    string    是否为金字塔切割。
    - 0：否
    - 1：是
  taskNumVo.totalNum
    integer    任务总数量。
  taskNumVo.failedNum
    integer    失败任务数量。
  taskNumVo.archivedNum
    integer    存档任务数量。
  taskNumVo.successNum
    integer    成功任务数量。
  taskNumVo.runningNum
    integer    运行中任务数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "create_time": "2022-12-19T12:41:41Z",
      "creator": "创建人",
      "data_id": "[\"3f7eb40cf46d45fd96a927361c57787\"]",
      "domain_id": "c163c3c55c3c4526b2ed7a0213bxxxxx",
      "exec_start_time": null,
      "exec_stop_time": null,
      "frozen_tag": null,
      "image_url": "https://koomap-optical-image-data.obs.cn-north-5.myhuaweicloud.com:443/c163c3c55c3c4526b2ed7a0213bc9871/%E6%95%B0%E6%8D%AE%E5%8A%A0%E5%B7%A5/%E5%85%89%E5%AD%A6%E5%BD%B1%E5%83%8F/%E6%88%90%E6%9E%9C%E5%BD%B1%E5%83%8F/%E4%BB%BB45YU655675ds_L5_tile_1671453701674/%E4%BB%BB45YU655675ds_L5_tile_per.png?AccessKeyId=7REUSI4BCCNDICBJ9CZF\u0026Expires=1672217213\u0026Signature=yzB8ao4%2Bzo5BXen6HPXOJ6FOdyI%3D",
      "is_clip": "0",
      "is_deleted": 0,
      "is_tile": "0",
      "origin_data_alias": null,
      "production_level": "tile",
      "shape_id": "541f58792fb84cd0bc3d8d6d8cd93337",
      "task_description": "任务描述",
      "task_id": "4673779ec6d34a0cad106a2aaa5xxxxx",
      "task_name": "任45YU655675ds",
      "task_progress": "0.0",
      "task_status": "INIT",
      "task_type": "ORSIP",
      "workspace_id": "ce5694adfd4f4f11a13a67e2e7exxxxx"
    }
  ],
  "page": {
    "limit": 10,
    "offset": 0,
    "total": 1
  },
  "taskNumVo": [
    {
      "archivedNum": 1,
      "failedNum": 1,
      "runningNum": 1,
      "successNum": 1,
      "totalNum": 10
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
