# ListBatchTasks

获取批量配置任务列表

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/batch-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --is_paged
    optional    boolean    query    是否分页
  --manufacturer
    optional    string    query    根据厂商字段筛选，需要满足正则表达式 ^[a-zA-Z0-9\u4e00-\u9fa5\,-_]{2,64}$
  --name_like
    optional    string    query    模糊查询名称,需要与type_like搭配使用来实现是通过batch_task_name还是publish_service_name进行模糊查询
  --order_by
    optional    string    query    升序或降序，枚举值：asc|desc。
  --page_num
    optional    integer    query    页号
  --page_size
    optional    integer    query    每页显示的条目数量
  --sort_name
    optional    string    query    排序字段，枚举值：task_count|created_at。
  --task_state
    optional    string    query    任务状态，需要枚举值：pending|recovering|starting|upgrading|create_failed|start_failed|running|stopping|stopped|abnormal|succeeded|failed|deleting|freezing|frozen|stopped_no_service|scheduling|lack_of_resources
  --title
    optional    string    query    算法中文名，需要满足正则表达式 ^[a-zA-Z0-9\u4e00-\u9fa5\,-_]{2,64}$
  --type_like
    optional    string    query    模糊查询字段，枚举值： batch_task_name|publish_service_name
  --video_group
    optional    string    query    视频源分组列表，多个以逗号分隔，需要满足正则：^[a-zA-Z0-9\u4e00-\u9fa5\,-_]{1,1000}$
```

## 请求示例

1. 执行 `hcloud VIAS ListBatchTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIAS ListBatchTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "is_paged": true,
    "manufacturer": "value",
    "name_like": "value",
    "order_by": "value",
    "page_num": 1,
    "page_size": 1,
    "sort_name": "value",
    "task_state": "value",
    "title": "value",
    "type_like": "value",
    "video_group": "value"
  }
}
```

```bash
hcloud VIAS ListBatchTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    条目总数
  batch_task_list.[N].id
    string    批量作业ID
  batch_task_list.[N].batch_task_name
    string    批量作业名称
  batch_task_list.[N].video_source_name
    string    视频源名称
  batch_task_list.[N].video_group_name
    string    分组名称
  batch_task_list.[N].alg_name
    string    算法名称
  batch_task_list.[N].company
    string    厂商名
  batch_task_list.[N].type
    string    作业类型
  batch_task_list.[N].num_task
    integer    批量作业总数
  batch_task_list.[N].created_at
    integer    创建时间
  batch_task_list.[N].batch_task_status_info.pending
    integer    等待中作业数量
  batch_task_list.[N].batch_task_status_info.recovering
    integer    恢复中作业数量
  batch_task_list.[N].batch_task_status_info.starting
    integer    启动中作业数量
  batch_task_list.[N].batch_task_status_info.upgrading
    integer    升级中作业数量
  batch_task_list.[N].batch_task_status_info.create_failed
    integer    创建失败作业数量
  batch_task_list.[N].batch_task_status_info.start_failed
    integer    启动失败作业数量
  batch_task_list.[N].batch_task_status_info.running
    integer    运行中作业数量
  batch_task_list.[N].batch_task_status_info.stopping
    integer    停止中作业数量
  batch_task_list.[N].batch_task_status_info.stopped
    integer    已停止作业数量
  batch_task_list.[N].batch_task_status_info.abnormal
    integer    异常作业数量
  batch_task_list.[N].batch_task_status_info.succeeded
    integer    运行成功作业数量
  batch_task_list.[N].batch_task_status_info.failed
    integer    运行失败作业数量
  batch_task_list.[N].batch_task_status_info.deleting
    integer    删除中作业数量
  batch_task_list.[N].batch_task_status_info.freezing
    integer    冻结中作业数量
  batch_task_list.[N].batch_task_status_info.frozen
    integer    已冻结作业数量
  batch_task_list.[N].batch_task_status_info.stopped_no_service
    integer    无服务的任务数量
  batch_task_list.[N].batch_task_status_info.scheduling
    integer    调度中
  batch_task_list.[N].batch_task_status_info.lack_of_resources
    integer    资源不足，创建失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "batch_task_list": [
    {
      "alg_name": "testwjh",
      "batch_task_name": "qqqq",
      "batch_task_status_info": {
        "stopped": 3
      },
      "created_at": 1685667905165,
      "id": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
      "num_task": 3,
      "priority": "low",
      "type": "0",
      "video_group_name": "2312,1889,927,914"
    },
    {
      "alg_name": "testwjh",
      "batch_task_name": "qqq",
      "batch_task_status_info": {
        "running": 1
      },
      "created_at": 1685667856283,
      "id": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
      "num_task": 1,
      "priority": "low",
      "type": "0",
      "video_group_name": "2312"
    }
  ],
  "count": 2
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
