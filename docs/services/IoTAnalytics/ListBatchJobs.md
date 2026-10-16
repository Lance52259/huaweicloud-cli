# ListBatchJobs

查询离线作业列表。

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/batch/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --has_schedule
    optional    boolean    query    是否定时作业。true：定时作业：false：不是定时作业。为空时：所有作业。
  --job_name
    optional    string    query    作业名称
  --limit
    optional    integer    query    每页显示的最大作业个数，范围: [1, 100]。默认值：10。
  --offset
    optional    integer    query    当前偏移量，默认为0。
  --order
    optional    string    query    指定作业排序的升降序，默认为desc（降序），支持asc（升序）、desc（降序）两种排序方式。
  --order_by
    optional    string    query    指定作业排序字段，默认为created_time（作业创建时间），支持created_time(作业创建时间)、modified_time（作业更新时间） 、job_name（作业名称）三种排序字段。
  --schedule_status
    optional    string    query    调度状态。1:NORMAL, 2:PAUSED, 3:COMPLETE, 4:ERROR, 5:BLOCKED
```

## 请求示例

1. 执行 `hcloud IoTAnalytics ListBatchJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics ListBatchJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "has_schedule": true,
    "job_name": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value",
    "schedule_status": "value"
  }
}
```

```bash
hcloud IoTAnalytics ListBatchJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    定时作业总个数。
  jobs.[N].job_id
    string    仅在响应返回。作业ID。
  jobs.[N].job_name
    string    作业名称。只能包含数字、英文字母、中文字母、下划线以及中划线。长度为1~128。
  jobs.[N].tags
    string    标签。只能包含数字、英文字母、中文字符、下划线、中划线、逗号以及斜杠。长度为0~128。
  jobs.[N].created_time
    string    仅在响应返回。创建时间。
  jobs.[N].modified_time
    string    仅在响应返回。更新时间。
  jobs.[N].job_type
    string    作业类型。目前仅支持SqlJob.
  jobs.[N].export_path
    string    作业查询结果导出到OBS的路径。覆写已存在文件。
  jobs.[N].merge_result_file
    boolean    导出文件时是否合并结果文件。true：合并成一个结果文件；false：不合并结果文件。
  jobs.[N].sql_job.sql
    string    作业的SQL。
  jobs.[N].schedule.start_time
    string    调度开始时间。时间格式为ISO时区日期时间。例如2021-03-03T10:15:30+08:00
  jobs.[N].schedule.end_time
    string    调度结束时间。时间格式为ISO时区日期时间。例如2021-03-03T10:15:30+08:00
  jobs.[N].schedule.cron_expression
    string    Cron表达式，格式为<秒> <分> <时> <天> <月> <星期>
  jobs.[N].schedule.computing_resource_id
    string    计算资源ID。
  jobs.[N].schedule.enable
    boolean    调度启用状态. true: 调度中；false：停止调度。
  jobs.[N].schedule.conf.[N]
    array<string>    作业运行配置信息。
  jobs.[N].schedule.schedule_status
    string    仅在查询作业和查询所有作业接口的响应返回。调度状态。1:NORMAL, 2:PAUSED, 3:COMPLETE, 4:ERROR, 5:BLOCKED
  jobs.[N].schedule.next_fire_time
    string    仅在查询作业和查询所有作业接口的响应返回。上一次调度开始时间。
  jobs.[N].schedule.prev_fire_time
    string    仅在查询作业和查询所有作业接口的响应返回。下一次调度开始时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "jobs": [
    {
      "created_time": "string",
      "export_path": "string",
      "job_id": "string",
      "job_name": "string",
      "job_type": "string",
      "merge_result_file": true,
      "modified_time": "string",
      "schedule": {
        "computing_resource_id": "string",
        "conf": [
          "string"
        ],
        "cron_expression": "string",
        "enable": true,
        "end_time": "string",
        "next_fire_time": "string",
        "prev_fire_time": "string",
        "schedule_status": "string",
        "start_time": "string"
      },
      "sql_job": {
        "sql": "string"
      },
      "tags": "string"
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
