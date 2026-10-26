# ShowOpenApiCalledRecords

查询OpenApi调用记录

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/openapi/called-records`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DSC ShowOpenApiCalledRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC ShowOpenApiCalledRecords --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DSC ShowOpenApiCalledRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
