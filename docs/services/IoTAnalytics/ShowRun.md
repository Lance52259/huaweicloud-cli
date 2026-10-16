# ShowRun

查询离线作业运行详情。

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/batch/jobs/{{job_id}}/runs/{{run_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    作业ID。
  --run_id
    required    string    path    作业运行ID。
  --with_details
    optional    boolean    query    是否查询作业详情。true：查询；false：不查询。details属性为空。默认为false。
```

## 请求示例

```bash
hcloud IoTAnalytics ShowRun --cli-profile=profileName --project_id=value --job_id=value --run_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  run_id
    string    作业运行ID。
  job_id
    string    作业ID。
  job_type
    string    作业类型。
  status
    string    此作业的当前状态，包含提交（LAUNCHING）、运行中（RUNNING）、完成（FINISHED）、失败（FAILED）、取消（CANCELLED）。
  created_time
    string    创建运行时间。
  message
    string    系统提示信息。运行失败时，失败原因。
  details.[N].detail_id
    string    作业运行详情ID。
  details.[N].status
    string    此作业的当前状态，包含提交（LAUNCHING）、运行中（RUNNING）、完成（FINISHED）、失败（FAILED）、取消（CANCELLED）。
  details.[N].sql_job.sql_type
    string    作业类型。
  details.[N].sql_job.start_time
    string    作业开始的时间。时间格式为ISO日期时间格式yyyy-MM-dd'T'HH:mm:ss'Z'
  details.[N].sql_job.duration
    integer    作业运行时长，单位毫秒。
  details.[N].sql_job.input_row_count
    integer    Insert作业执行过程中扫描的记录条数。
  details.[N].sql_job.bad_row_count
    integer    Insert作业执行过程中扫描到的错误记录数。
  details.[N].sql_job.input_size
    integer    作业执行过程中扫描文件的大小。
  details.[N].sql_job.result_count
    integer    当前作业返回的结果总条数或insert作业插入的总条数。
  details.[N].sql_job.table_name
    string    记录其操作的表名称。类型为Import和Export作业才有“table_name”属性。
  details.[N].sql_job.with_column_header
    boolean    Import类型的作业，记录其导入的数据是否包括列名。
  details.[N].sql_job.detail
    string    SQL查询的相关列信息的Json字符串。
  details.[N].sql_job.statement
    string    作业执行的SQL语句。
  details.[N].sql_job.message
    string    系统提示信息。运行失败时，失败原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_time": "string",
  "details": [
    {
      "detail_id": "string",
      "sql_job": {
        "bad_row_count": 0,
        "detail": "string",
        "duration": 0,
        "input_row_count": 0,
        "input_size": 0,
        "message": "string",
        "result_count": 0,
        "sql_type": "string",
        "start_time": "string",
        "statement": "string",
        "table_name": "string",
        "with_column_header": true
      },
      "status": "string"
    }
  ],
  "job_id": "string",
  "job_type": "string",
  "message": "string",
  "run_id": "string",
  "status": "string"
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
### 错误响应示例（HTTP 404）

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
