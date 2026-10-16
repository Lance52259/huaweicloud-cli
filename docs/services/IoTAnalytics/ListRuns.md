# ListRuns

查询离线作业运行列表。

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/batch/jobs/runs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    optional    string    query    用于查询开始时间在该时间点之前的作业。时间格式为ISO日期时间格式yyyy-MM-dd'T'HH:mm:ss.SSS。
  --job_name
    optional    string    query    作业名称
  --job_type
    optional    string    query    作业类型。目前仅支持SqlJob
  --limit
    optional    integer    query    每页显示的最大作业个数，范围: [1, 100]。默认值：10。
  --offset
    optional    integer    query    当前偏移量，默认为0。
  --order
    optional    string    query    指定作业排序的升降序，默认为desc（降序），支持asc（升序）、desc（降序）两种排序方式。
  --order_by
    optional    string    query    指定作业排序字段，默认为从created_time（作业提交时间），支持duration（作业运行时长）、created_time（作业提交时间） 、job_name（作业名称）三种排序字段。
  --sql_pattern
    optional    string    query    仅当作业类型为SqlJob时可用。指定sql片段作为作业过滤条件，不区分大小写。
  --sql_type
    optional    string    query    仅当作业类型为SqlJob时可用。SQL作业类型。DDL, DCL, IMPORT, EXPORT, QUERY, INSERT, SELECT, DATA_MIGRATION, ANALYZE, OBS_SELECT, COMPLEX
  --start_time
    optional    string    query    用于查询开始时间在该时间点之后的作业。时间格式为ISO日期时间格式yyyy-MM-dd'T'HH:mm:ss.SSS。
  --status
    optional    string    query    此作业的当前状态，包含提交（LAUNCHING）、运行中（RUNNING）、完成（FINISHED）、失败（FAILED）、取消（CANCELLED）
```

## 请求示例

1. 执行 `hcloud IoTAnalytics ListRuns --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics ListRuns --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "job_name": "value",
    "job_type": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value",
    "sql_pattern": "value",
    "sql_type": "value",
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud IoTAnalytics ListRuns --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    作业总个数。
  runs.[N].run_id
    string    作业运行ID。
  runs.[N].job_id
    string    作业ID。
  runs.[N].job_name
    string    作业名称。
  runs.[N].job_type
    string    作业类型。
  runs.[N].start_time
    string    作业开始的时间。时间格式为ISO日期时间格式yyyy-MM-dd'T'HH:mm:ss'Z'
  runs.[N].duration
    integer    作业运行时长，单位毫秒。
  runs.[N].status
    string    此作业的当前状态，包含提交（LAUNCHING）、运行中（RUNNING）、完成（FINISHED）、失败（FAILED）、取消（CANCELLED）。
  runs.[N].is_schedule_job
    boolean    是否定时作业。
  runs.[N].computing_resource_name
    string    计算资源名称。
  runs.[N].sql_job.sql_type
    string    作业类型。DDL, DCL, IMPORT, EXPORT, QUERY, INSERT.
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "runs": [
    {
      "computing_resource_name": "string",
      "duration": 0,
      "is_schedule_job": true,
      "job_id": "string",
      "job_name": "string",
      "job_type": "SqlJob",
      "run_id": "string",
      "sql_job": {
        "sql_type": "string"
      },
      "start_time": "string",
      "status": "string"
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
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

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

该云服务完整的错误码表见 [errors.md](errors.md)。
