# UnEnrollAccount

将组织里的某个账号从RGC服务里取消纳管。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`POST /v1/managed-organization/managed-accounts/{{managed_account_id}}/un-enroll`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --managed_account_id
    required    string    path    纳管账号ID。
```

## 请求示例

```bash
hcloud RGC UnEnrollAccount --cli-profile=profileName --managed_account_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  operation_id
    string    创建账号、纳管账号、注册OU的操作ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operation_id": "string"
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
