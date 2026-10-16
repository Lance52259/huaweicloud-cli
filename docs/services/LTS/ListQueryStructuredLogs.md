# ListQueryStructuredLogs

该接口用于查询指定日志流下的结构化日志内容。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/groups/{{log_group_id}}/streams/{{log_stream_id}}/struct-content/query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --log_group_id
    required    string    path    日志组id。
  --log_stream_id
    required    string    path    日志流id。
  --end_time
    required    string    body    搜索结束时间（UTC时间，毫秒级）。
  --start_time
    required    string    body    搜索起始时间（UTC时间，毫秒级）。
  --original_content
    optional    boolean    body    返回内容中是否包含原始日志， 默认为false。
  --sql_expression
    optional    string    body    支持SQL语句搜索， 目前支持"GROUP BY", "LIKE"和"WHERE"。
```

## 请求示例

1. 执行 `hcloud LTS ListQueryStructuredLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS ListQueryStructuredLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": "value",
    "original_content": true,
    "sql_expression": "value",
    "start_time": "value"
  },
  "path": {
    "log_group_id": "value",
    "log_stream_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud LTS ListQueryStructuredLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  struct_logs
    array    日志信息。
  struct_logs.line_num
    string    日志单行序列号。
  struct_logs.log_content
    string    日志原数据。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "struct_logs": [
    {
      "line_num": "1590455999512234081",
      "log_content": "2020-05-26/09:19:59 this log is Error NO 83523\\n"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.0009",
  "error_msg": "Failed to validate the request body"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "LTS.0414",
  "error_msg": "Invalid token"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "LTS.0001",
  "error_msg": "Invalid projectId"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0202",
  "error_msg": "Failed to query lts struct log"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
