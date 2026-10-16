# ShowJobInfo

get cas job infomation

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/cas/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    任务id，能通过组件操作获取
  --desc
    optional    string    query    排序，true是倒序，false是正序
  --instance_id
    optional    string    query    组件实例id
  --limit
    optional    string    query    限制数量
  --offset
    optional    string    query    偏移量
```

## 请求示例

1. 执行 `hcloud ServiceStage ShowJobInfo/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ShowJobInfo/v3 --skeleton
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
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud ServiceStage ShowJobInfo/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job
    string    -
  job.execution_status
    string    -
  job.job_id
    string    -
  job.job_type
    string    -
  job.rollback_enabled
    boolean    -
  task_count
    integer    -
  tasks
    array    -
  tasks.created_at
    string    -
  tasks.messages
    string    -
  tasks.task_id
    string    -
  tasks.task_name
    string    -
  tasks.task_status
    string    -
  tasks.task_type
    string    -
  tasks.update_at
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job": {
    "execution_status": "RUNNING",
    "job_id": "string",
    "job_type": "string",
    "rollback_enabled": true
  },
  "task_count": 0,
  "tasks": [
    {
      "created_at": "string",
      "messages": "string",
      "task_id": "string",
      "task_name": "string",
      "task_status": "RUNNING",
      "task_type": "string",
      "update_at": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
