# ListBatchJob

查询批量处理作业列表

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/productmgr/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --job_type
    optional    string    query    批量处理作业类型，支持以下选项：
    - node_upgrade： 节点升级
    - deployment_deploy：应用部署
    - deployment_upgrade：应用升级
  --limit
    optional    integer    query    查询返回记录的数量限制
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录
  --sort
    optional    string    query    查询结果排序，如按照创建时间降序排序为created_at:desc，升序排序为created_at:asc
```

## 请求示例

1. 执行 `hcloud IEF ListBatchJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListBatchJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "job_type": "value",
    "limit": 1,
    "offset": 1,
    "sort": "value"
  }
}
```

```bash
hcloud IEF ListBatchJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_count
    integer    数目
  jobs.[N].job_id
    string    批量处理作业ID
  jobs.[N].job_name
    string    批量处理作业名称
  jobs.[N].job_type
    string    批量处理作业类型，支持以下选项：
    - node_upgrade： 节点升级
    - deployment_deploy：应用部署
    - deployment_upgrade：应用升级
  jobs.[N].created_at
    integer    创建时间戳
  jobs.[N].status
    string    执行状态
  jobs.[N].task_total_count
    integer    任务总数
  jobs.[N].task_success_count
    integer    任务项执行成功数
  jobs.[N].task_failed_count
    integer    任务项执行失败数
  jobs.[N].status_last_updated_at
    integer    状态更新时间戳
  jobs.[N].description
    string    任务描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_count": 2,
  "jobs": [
    {
      "created_at": 1667218308,
      "description": "",
      "job_id": "66273c66-f72e-4607-8769-3663d255fb83",
      "job_name": "aaa",
      "job_type": "deployment_deploy",
      "status": "Successful",
      "status_last_updated_at": 1667218329,
      "task_failed_count": 0,
      "task_success_count": 2,
      "task_total_count": 2
    },
    {
      "created_at": 1664444410,
      "description": "",
      "job_id": "0a95c8df-eab5-4a8b-a63b-df9f208ad0ce",
      "job_name": "test0929-pm",
      "job_type": "deployment_deploy",
      "status": "Successful",
      "status_last_updated_at": 1664444411,
      "task_failed_count": 0,
      "task_success_count": 1,
      "task_total_count": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
