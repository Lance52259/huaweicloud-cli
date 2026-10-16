# UpdateSsoConfiguration

设置IAM身份中心服务实例配置信息，包括身份认证配置和会话管理配置信息。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`POST /v1/instances/{{instance_id}}/sso-configuration`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --instance_id
    required    string    path    IAM Identity Center实例的全局唯一标识符（ID）
  --configuration_type
    required    string    body    配置类型
  --sso_configuration.allowed_mfa_types.[N]
    optional    array<string>    body    允许的MFA类型
  --sso_configuration.mfa_mode
    optional    string    body    MFA生效模式
  --sso_configuration.no_mfa_signin_behavior
    optional    string    body    未注册MFA情况下，可选择的登录行为
  --sso_configuration.no_password_signin_behavior
    optional    string    body    没有密码情况下登录的行为
  --sso_configuration.session_configuration.max_authentication_age
    optional    string    body    会话生效时间
```

## 请求示例

1. 执行 `hcloud IdentityCenter UpdateSsoConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter UpdateSsoConfiguration --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "configuration_type": "value",
    "sso_configuration": {
      "allowed_mfa_types": [
        {}
      ],
      "mfa_mode": "value",
      "no_mfa_signin_behavior": "value",
      "no_password_signin_behavior": "value",
      "session_configuration": {
        "max_authentication_age": "value"
      }
    }
  },
  "path": {
    "instance_id": "value"
  }
}
```

```bash
hcloud IdentityCenter UpdateSsoConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
