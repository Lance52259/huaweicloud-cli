# ListOperation

查询在RGC服务里已注册OU和纳管账号操作的过程信息。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/managed-organization`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --account_id
    optional    string    query    纳管账号ID。
  --organizational_unit_id
    optional    string    query    注册OU ID。
```

## 请求示例

```bash
hcloud RGC ListOperation --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  operation_id
    string    操作ID。
  percentage_complete
    integer    完成进度百分比。
  status
    string    状态。
  percentage_details.[N].percentage_name
    string    进度名称。
  percentage_details.[N].percentage_status
    string    创建账号、注册OU、纳管账号的进度完成状态。
  message
    string    创建账号、注册OU、纳管账号的错误信息描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "string",
  "operation_id": "string",
  "percentage_complete": 0,
  "percentage_details": [
    {
      "percentage_name": "string",
      "percentage_status": "string"
    }
  ],
  "status": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
