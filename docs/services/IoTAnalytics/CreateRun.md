# CreateRun

执行离线作业。

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/batch/jobs/{{job_id}}/runs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    作业ID。
  --computing_resource_id
    required    string    body    计算资源ID。
  --conf.[N]
    optional    array<string>    body    作业配置项。
```

## 请求示例

1. 执行 `hcloud IoTAnalytics CreateRun --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics CreateRun --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "computing_resource_id": "value",
    "conf": [
      {}
    ]
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTAnalytics CreateRun --cli-profile=profileName --cli-jsonInput=request.json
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
  created_time
    string    创建运行时间。
  sql_job.sql_type
    string    作业类型。DDL, DCL, IMPORT, EXPORT, QUERY, INSERT.
  sql_job.schema.[N]
    array<object>    当语句类型为DDL时，返回其结果的列名称及类型。
  sql_job.rows.[N]
    array<object>    当语句类型为DDL时，直接返回其执行结果。
  sql_job.job_mode
    string    作业执行模式：async: 异步; sync: 同步。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_time": "string",
  "job_id": "string",
  "job_type": "string",
  "run_id": "string",
  "sql_job": {
    "job_mode": "string",
    "rows": [
      {}
    ],
    "schema": [
      {}
    ],
    "sql_type": "string"
  }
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
