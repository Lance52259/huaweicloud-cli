# ShowComponentRecords

此API用来通过组件ID获取记录

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}/records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用id
  --component_id
    required    string    path    组件id
  --limit
    optional    integer    query    指定个数，明确指定的时候用于分页，取值[0, 100]。不指定的时候表示不分页，最多查询1000条记录。
  --offset
    optional    integer    query    指定查询偏移量，默认偏移量为0.
  --order
    optional    string    query    desc/asc，默认desc。
  --order_by
    optional    string    query    排序字段，默认按创建时间排序。
    
    排序字段支持枚举值：create_time、name、update_time。
```

## 请求示例

1. 执行 `hcloud ServiceStage ShowComponentRecords/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ShowComponentRecords/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value",
    "component_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

```bash
hcloud ServiceStage ShowComponentRecords/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    -
  records
    array    -
  records.begin_time
    string    -
  records.current_used
    boolean    -
  records.deploy_type
    string    -
  records.description
    object    -
  records.end_time
    string    -
  records.instance_id
    string    -
  records.jobs
    array    -
  records.jobs.deploy_type
    string    -
  records.jobs.job_id
    string    -
  records.jobs.job_info
    string    -
  records.jobs.job_info.deploy_type
    string    -
  records.jobs.job_info.first_batch_replica
    integer    -
  records.jobs.job_info.first_batch_weight
    integer    -
  records.jobs.job_info.remaining_batch
    integer    -
  records.jobs.job_info.replica
    integer    -
  records.jobs.job_info.source_url
    string    组件来源的url
  records.jobs.sequence
    integer    -
  records.status
    string    -
  records.version
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "records": [
    {
      "begin_time": "string",
      "current_used": true,
      "deploy_type": "string",
      "description": "string",
      "end_time": "string",
      "instance_id": "string",
      "jobs": [
        {
          "deploy_type": "string",
          "job_id": "string",
          "job_info": {
            "deploy_type": "string",
            "first_batch_replica": 0,
            "first_batch_weight": 0,
            "remaining_batch": 0,
            "replica": 0,
            "source_url": "string"
          },
          "sequence": 0
        }
      ],
      "status": "string",
      "version": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
