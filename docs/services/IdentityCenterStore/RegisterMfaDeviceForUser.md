# RegisterMfaDeviceForUser

为用户发起注册MFA设备，返回一个MFA注册地址。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`POST /v1/identity-stores/{{identity_store_id}}/users/{{user_id}}/mfa-devices/register-mfa-device`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
  --user_id
    required    string    path    身份源中IdentityCenter用户的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenterStore RegisterMfaDeviceForUser --cli-profile=profileName --identity_store_id=value --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  identity_store_id
    string    身份源的全局唯一标识符（ID）
  user_id
    string    身份源中用户唯一标识符（ID）
  work_flow
    string    注册MFA需要的一次性随机字符
  redirect_url
    string    MFA注册重定向地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "identity_store_id": "your identity store id",
  "redirect_url": "redirect url",
  "user_id": "your user id",
  "work_flow": "random string"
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
