# ListStructuredLogsWithTimeRange

该接口用于查询指定日志流下的结构化日志内容（新版）。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/streams/{{log_stream_id}}/struct-content/query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --log_stream_id
    required    string    path    日志流id，获取方式请参见：获取账号ID、项目ID、日志组ID、日志流ID（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --format
    required    string    body    查询结果格式。当前仅支持："k-v"。
  --query
    required    string    body    sql语句字符串。
  --time_range.end_time
    required    integer    body    搜索结束时间（UTC时间，毫秒级）。
  --time_range.start_time
    required    integer    body    搜索起始时间（UTC时间，毫秒级）
  --time_range.end_time_lt
    optional    boolean    body    搜索是否包含结束时间点，默认为false。
  --time_range.sql_time_zone
    optional    string    body    时区信息，默认为“UTC”。
  --time_range.start_time_gt
    optional    boolean    body    搜索是否包含起始时间点，默认为false。
  --whether_to_rows
    optional    boolean    body    返回数据格式，是否为行数据，默认为false。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LTS ListStructuredLogsWithTimeRange --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS ListStructuredLogsWithTimeRange --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "format": "value",
    "query": "value",
    "time_range": {
      "end_time": 1,
      "end_time_lt": true,
      "sql_time_zone": "value",
      "start_time": 1,
      "start_time_gt": true
    },
    "whether_to_rows": true
  },
  "path": {
    "log_stream_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS ListStructuredLogsWithTimeRange --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```
### 错误响应示例（HTTP 400）

```json
{
  "message": {
    "code": "LTS.0601",
    "details": "params validator error"
  }
}
```
### 错误响应示例（HTTP 401）

```json
{
  "message": {
    "code": "LTS.0001",
    "details": "project verify error"
  }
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
