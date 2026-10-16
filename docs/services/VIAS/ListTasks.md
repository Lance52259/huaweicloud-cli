# ListTasks

获取任务列表

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alg_id
    optional    string    query    算法ID，需要满足正则表达式^[0-9a-f]{8}-[0-9a-f]{4}-[4][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  --batch_id
    optional    string    query    批量配置ID，需要满足正则表达式^[a-z0-9-_]{4,36}$
  --camera_name
    optional    string    query    摄像头名称
  --company
    optional    string    query    厂商（多选时逗号分隔拼接）
  --page
    optional    integer    query    偏移量
  --page_size
    optional    integer    query    每页显示的条目数量
  --sort_dir
    optional    string    query    展示服务任务时的排序规则
  --source_data_type
    optional    string    query    任务类型，用作查询过滤。仅支持async_task与sync_task两种类型。
  --task_name
    optional    string    query    任务名称
  --task_state
    optional    string    query    任务状态,状态可选PENDING|RECOVERING|STARTING|UPGRADING|CREATE_FAILED|START_FAILED|RUNNING|STOPPING|STOPPED|ABNORMAL|SUCCEEDED|FAILED|DELETING|FREEZING|FROZEN|SCHEDULING|LACK_OF_RESOURCES
  --title
    optional    string    query    算法中文名,需要满足正则表达式^[a-zA-Z0-9\u4e00-\u9fa5-_\,]{2,64}$
  --video_group_id
    optional    string    query    视频分组ID（多个ID英文逗号分隔拼接）,长度要求[4,2048]
```

## 请求示例

1. 执行 `hcloud VIAS ListTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIAS ListTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alg_id": "value",
    "batch_id": "value",
    "camera_name": "value",
    "company": "value",
    "page": 1,
    "page_size": 1,
    "sort_dir": "value",
    "source_data_type": "value",
    "task_name": "value",
    "task_state": "value",
    "title": "value",
    "video_group_id": "value"
  }
}
```

```bash
hcloud VIAS ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    当前页面的条目数
  tasks.[N].id
    string    任务ID
  tasks.[N].name
    string    任务的名称
  tasks.[N].service_id
    string    任务对应服务的ID
  tasks.[N].created_at
    string    任务创建的时间
  tasks.[N].state
    string    任务当前的状态，分别为PENDING（等待中），RECOVERING（恢复中），STARTING（启动中），UPGRADING（升级中），CREATE_FAILED（创建失败），START_FAILED（启动失败），RUNNING（运行中），STOPPING（停止中），STOPPED（已停止），ABNORMAL（异常），SUCCEEDED（运行成功），FAILED（运行失败），DELETING（删除中），FREEZING（冻结中），FROZEN（已冻结）
  tasks.[N].video_source_name
    string    视频源名称
  tasks.[N].title
    string    算法中文名称
  tasks.[N].type
    string    任务类型（0：云上任务 1：边缘任务）
  tasks.[N].algorithm_publish_id
    string    算法id
  page
    integer    当前页号
  page_size
    integer    分页尺寸
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "page": 1,
  "page_size": 10,
  "tasks": [
    {
      "algorithm_publish_id": "xxxxxxx-xxxxxxx-xxxxxxx-xxxxx-xxxxxx",
      "created_at": "1686034773024",
      "id": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
      "name": "qqqq_task",
      "service_id": "xxxxxxx-xxxxxxx-xxxxxxx-xxxxx-xxxxxx",
      "state": "PENDING",
      "title": "testwjh",
      "type": "0",
      "video_source_name": "url_test"
    },
    {
      "algorithm_publish_id": "xxxxxxx-xxxxxxx-xxxxxxx-xxxxx-xxxxxx",
      "created_at": "1686027880205",
      "id": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
      "name": "task_test1",
      "service_id": "xxxxxxx-xxxxxxx-xxxxxxx-xxxxx-xxxxxx",
      "state": "STOPPED",
      "title": "alg_test",
      "type": "0",
      "video_source_name": "test_g11"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "advice": "Ensure that the entered parameter is valid.",
  "detail": "string",
  "error_code": "VIAS.00010001",
  "error_msg": "Invalid parameter: user_id.",
  "params": [
    "string"
  ],
  "reason": "Invalid parameter."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "advice": "Ensure that the entered parameter is valid.",
  "detail": "string",
  "error_code": "VIAS.00010001",
  "error_msg": "Invalid parameter: user_id.",
  "params": [
    "string"
  ],
  "reason": "Invalid parameter."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
