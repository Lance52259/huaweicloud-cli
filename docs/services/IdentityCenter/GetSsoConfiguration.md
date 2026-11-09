# GetSsoConfiguration

查询IAM身份中心实例配置信息，包括身份认证配置和会话管理配置信息。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/sso-configuration`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --instance_id
    required    string    path    IAM Identity Center实例的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenter GetSsoConfiguration --cli-profile=profileName --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sso_configuration
    string    IAM Identity Center 实例配置信息
  sso_configuration.mfa_mode
    string    MFA生效模式
  sso_configuration.no_mfa_signin_behavior
    string    未注册MFA情况下，可选择的登录行为
  sso_configuration.no_password_signin_behavior
    string    没有密码情况下登录的行为
  sso_configuration.allowed_mfa_types.[N]
    array<string>    允许的MFA类型
  sso_configuration.session_configuration
    string    会话生效配置
  sso_configuration.session_configuration.max_authentication_age
    string    会话生效时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sso_configuration": {
    "allowed_mfa_types": [
      "TOTP"
    ],
    "mfa_mode": "ALWAYS_ON",
    "no_mfa_signin_behavior": "ALLOWED",
    "no_password_signin_behavior": "BLOCKED",
    "session_configuration": {
      "max_authentication_age": "PT8H"
    }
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
