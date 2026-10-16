# ShowJobDetail

通过此API获取部署任务详细信息。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cas/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    部署任务ID。
  --desc
    optional    string    query    是否降序。true表示desc, false表示asc。
  --instance_id
    optional    string    query    应用组件实例ID。
  --limit
    optional    integer    query    指定查询的个数，可用于分页查询。
  --offset
    optional    integer    query    指定查询的偏移量，可用于分页查询。
```

## 请求示例

1. 执行 `hcloud ServiceStage ShowJobDetail/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ShowJobDetail/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "desc": "value",
    "instance_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud ServiceStage ShowJobDetail/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job
    string    -
  job.CREATED_BY
    string    创建者。
  job.EXECUTION_STATUS
    string    执行状态。
  job.JOB_DESC
    string    工作描述。
  job.JOB_ID
    string    工作ID。
  job.JOB_NAME
    string    工作名称。
  job.JOB_TYPE
    string    类别。
  job.ORDER_ID
    string    排序ID。
  job.PROJECT_ID
    string    创建租户的项目ID。
  job.SERVICE_INSTANCE_ID
    string    实例ID。
  task_count
    integer    部署任务数量。
  tasks
    array    部署任务列表。
  tasks.CREATED_AT
    string    创建时间。
  tasks.LAST_HEALTH_CHECK
    string    健康检查时间。
  tasks.MESSAGES
    string    消息。
  tasks.OWNER_ID
    string    创建用户ID。
  tasks.TASK_ID
    string    任务ID。
  tasks.TASK_INDEX
    integer    任务序号。
  tasks.TASK_NAME
    string    任务名称。
  tasks.TASK_STATUS
    string    任务状态。
  tasks.TASK_TYPE
    string    任务类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job": {
    "CREATED_BY": "string",
    "EXECUTION_STATUS": "RUNNING",
    "JOB_DESC": "string",
    "JOB_ID": "string",
    "JOB_NAME": "string",
    "JOB_TYPE": "string",
    "ORDER_ID": "string",
    "PROJECT_ID": "string",
    "SERVICE_INSTANCE_ID": "string"
  },
  "task_count": 0,
  "tasks": [
    {
      "CREATED_AT": "string",
      "LAST_HEALTH_CHECK": "string",
      "MESSAGES": "string",
      "OWNER_ID": "string",
      "TASK_ID": "string",
      "TASK_INDEX": 0,
      "TASK_NAME": "string",
      "TASK_STATUS": "RUNNING",
      "TASK_TYPE": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
