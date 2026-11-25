# CreateAccessKeyV5

该接口可以用于给IAM用户创建永久访问密钥。

访问密钥（Access Key ID/Secret Access Key，简称AK/SK），是您通过开发工具（API、CLI、SDK）访问的身份凭证，不用于登录控制台。系统通过AK识别访问用户的身份，通过SK进行签名验证，通过加密签名验证可以确保请求的机密性、完整性和请求者身份的正确性。


- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`POST /v5/users/{{user_id}}/access-keys`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --user_id
    required    string    path    IAM用户ID。
  --description
    optional    string    body    访问密钥描述信息。
```

## 请求示例

```bash
hcloud IAM CreateAccessKeyV5/v5 --cli-profile=profileName --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  access_key.user_id
    string    IAM用户ID。
  access_key.access_key_id
    string    创建的永久访问密钥ID，即AK。
  access_key.created_at
    string    访问密钥创建时间。
  access_key.secret_access_key
    string    创建的SK。
  access_key.status
    string    访问密钥状态，可以为“启用”（active）或“停用”（inactive）。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "access_key": {
    "access_key_id": "access",
    "created_at": "2023-09-13T06:51:20.55Z",
    "secret_access_key": "secret",
    "status": "active",
    "user_id": "user"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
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
