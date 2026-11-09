# ShowProgress

获取异步进度

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /GT3KServer/v4/progress/{{operation_uri}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --operation_uri
    required    string    path    异步操作uri
  --project_uuid
    optional    string    query    项目ID
```

## 请求示例

```bash
hcloud Cloudtest ShowProgress --cli-profile=profileName --operation_uri=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.uri
    string    进度uri
  result.value.name
    string    异步进度名称
  result.value.total
    integer    资源总数
  result.value.completed
    boolean    异步操作是否完成
  result.value.cancelled
    boolean    异步操作是否取消
  result.value.informations.[N]
    array<string>    提示信息列表
  result.value.code
    string    错误编码
  result.value.reason
    string    错误信息
  result.value.submitted_time
    string    提交时间
  result.value.begin_time
    string    开始时间
  result.value.end_time
    string    结束时间
  result.value.server_ip
    string    服务ip
  result.value.last_modified_time
    integer    最后修改时间
  result.value.finished_count
    integer    执行完成总数
  result.value.return_value
    object    异步操作返回值
  result.value.exception_message
    string    异常信息
  result.value.line_up_num
    integer    行编号
  result.value.asyn_operation_key
    string    异步操作的key
  result.value.is_ended
    boolean    是否结束
  result.value.finished_percent
    integer    异步操作完成进度
  result.reason
    string    业务失败的提示内容，对内接口才有此值
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
  error.code
    string    业务失败的错误码
  error.reason
    string    业务失败的提示内容
  request_id
    string    由接口调用方传入，建议使用UUID保证请求的唯一性。
  server_address
    string    对内接口才有此属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": {
      "asyn_operation_key": "efdb403066474ab08836b9eeaaa23bcanull",
      "begin_time": "2020-10-29 16:33:40",
      "cancelled": false,
      "code": "只有对外的接口才会返回此内容",
      "completed": false,
      "end_time": "2020-11-29 16:33:40",
      "exception_message": "import resource error",
      "finished_count": 100,
      "finished_percent": 90,
      "informations": "[\"import resource error\"]",
      "is_ended": true,
      "last_modified_time": 12345678911,
      "line_up_num": 5,
      "name": "引入用例",
      "reason": "业务失败的提示内容",
      "return_value": "{\"caseUris\":[\"004t0evbbmc1\",\"002svqnakhj\",\"002t7hmskb3\"],\"updateCount\":3,\"createCount\":0,\"ignoreCount\":0}",
      "server_ip": "XX.XX.XX.XX",
      "submitted_time": "2020-08-29 16:33:40",
      "total": 100,
      "uri": "fasd2fasew2"
    }
  },
  "server_address": "string",
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "reason": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
