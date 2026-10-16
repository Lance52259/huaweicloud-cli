# PreviewSqlJobResult

该API用于在执行SQL查询语句的作业完成后，查看该作业执行的结果。目前仅支持查看“QUERY”类型作业的执行结果。
该API只能查看前1000条的结果记录，若要查看全部的结果记录，需要先导出查询结果再进行查看。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/jobs/{{job_id}}/preview`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    作业ID。
  --queue-name
    optional    string    query    指定获取作业结果的执行队列名称。若不指定则使用默认的系统队列
```

## 请求示例

```bash
hcloud DLI PreviewSqlJobResult --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  input_size
    integer    作业执行过程中扫描的数据量。
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  job_id
    string    系统提示信息，执行成功时，信息可能为空。
  job_type
    string    作业类型，包含DDL、DCL、IMPORT、EXPORT、QUERY、INSERT。
    
    目前仅支持查看“QUERY”类型作业的执行结果。
  message
    string    系统提示信息，执行成功时，信息可能为空。
  row_count
    integer    作业结果总条数。
  rows
    array    作业结果集。
  schema
    array    作业结果列名称和类型。
  schema.{*}
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "input_size": 50,
  "is_success": true,
  "job_id": "string",
  "job_type": "IMPORT",
  "message": "string",
  "row_count": 5,
  "rows": [
    [
      {}
    ]
  ],
  "schema": [
    {
      "{*}": "string"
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
