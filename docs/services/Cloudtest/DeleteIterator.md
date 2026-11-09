# DeleteIterator

删除迭代

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`DELETE /v4/iterators/{{iterator_uri}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --iterator_uri
    required    string    path    迭代URI
  --is_async
    optional    boolean    query    是否异步
  --project_uuid
    optional    string    query    项目id
```

## 请求示例

```bash
hcloud Cloudtest DeleteIterator --cli-profile=profileName --iterator_uri=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    success|error
  result.value
    string    -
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
    "value": "string"
  },
  "server_address": "string",
  "status": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
