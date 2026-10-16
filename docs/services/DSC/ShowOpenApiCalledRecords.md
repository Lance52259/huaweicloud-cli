# ShowOpenApiCalledRecords

查询OpenApi调用记录

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/openapi/called-records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --called_url
    optional    string    query    需要查询调用记录的URL，例如：/v1/{project_id}/sdg/database/watermark/embed
  --end_time
    optional    integer    query    结束时间（Unix timestamp），单位：毫秒，例如：1638515803572
  --limit
    optional    integer    query    分页大小，默认1000，最大2000。
  --marker
    optional    string    query    指定一个标识符。获取第一页时不用赋值，获取下一页时取上页查询结果的返回值。
  --start_time
    optional    integer    query    开始时间（Unix timestamp），单位：毫秒，例如：0
```

## 请求示例

1. 执行 `hcloud DSC ShowOpenApiCalledRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC ShowOpenApiCalledRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "called_url": "value",
    "end_time": 1,
    "limit": 1,
    "marker": "value",
    "start_time": 1
  }
}
```

```bash
hcloud DSC ShowOpenApiCalledRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    调用API总次数
  succeed
    integer    调用API成功次数
  failed
    integer    调用API失败次数
  openapi_called_records.[N].user_name
    string    调用API的user_name
  openapi_called_records.[N].user_id
    string    调用API的user_id
  openapi_called_records.[N].domain_name
    string    调用API的domain_name
  openapi_called_records.[N].domain_id
    string    调用API的domain_id
  openapi_called_records.[N].request_url
    string    调用API的URL
  openapi_called_records.[N].request_method
    string    http请求方法
  openapi_called_records.[N].response_code
    string    http状态码
  openapi_called_records.[N].fail_reason
    string    调用API失败原因
  openapi_called_records.[N].timestamp
    integer    调用API的时间（Unix timestamp），单位：毫秒
  next_marker
    string    获取下一页所需的标识符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failed": 0,
  "next_marker": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "openapi_called_records": [
    {
      "domain_id": "xxxxxxxxxxxxxxxxxxx",
      "domain_name": "xxxxxxxxxxxxxxxxx",
      "fail_reason": "",
      "request_method": "POST",
      "request_url": "/v1/xxxxxxxxxxxxxxxxxxxxxxxxxxx/sdg/doc/watermark/embed",
      "response_code": "200",
      "timestamp": 1638427576524,
      "user_id": "xxxxxxxxxxxxxxxxx",
      "user_name": "xxxxxxxxxxxxx"
    }
  ],
  "succeed": 11,
  "total": 11
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
