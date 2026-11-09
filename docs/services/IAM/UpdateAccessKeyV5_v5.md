# UpdateAccessKeyV5

该接口可以用于修改IAM用户的指定永久访问密钥。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`PUT /v5/users/{{user_id}}/access-keys/{{access_key_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --access_key_id
    required    string    path    永久访问密钥ID，即AK。
  --user_id
    required    string    path    IAM用户ID。
  --status
    required    string    body    访问密钥状态，可以为“启用”（active）或“停用”（inactive）。
```

## 请求示例

```bash
hcloud IAM UpdateAccessKeyV5/v5 --cli-profile=profileName --access_key_id=value --user_id=value --status=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_key.user_id
    string    IAM用户ID。
  access_key.access_key_id
    string    永久访问密钥ID，即AK。
  access_key.created_at
    string    访问密钥创建时间。
  access_key.status
    string    访问密钥状态，可以为“启用”（active）或“停用”（inactive）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_key": {
    "access_key_id": "access",
    "created_at": "2023-09-13T06:51:20.55Z",
    "status": "active",
    "user_id": "user"
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
