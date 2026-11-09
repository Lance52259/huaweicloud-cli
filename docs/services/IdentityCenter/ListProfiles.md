# ListProfiles

列出应用程序实例与用户或用户组存在的关联关系。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/application-instances/{{application_instance_id}}/profiles`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --application_instance_id
    required    string    path    应用程序实例ID，以app-ins-为前缀
  --instance_id
    required    string    path    IAM Identity Center实例的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenter ListProfiles --cli-profile=profileName --application_instance_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  application_profiles.[N].name
    string    关联关系名称，默认为Default
  application_profiles.[N].status
    string    关联关系状态，默认为ENABLED
  application_profiles.[N].profile_id
    string    实体与应用程序关联ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_profiles": [
    {
      "name": "Default",
      "profile_id": "p-dc6434b56c4e5221",
      "status": "ENABLED"
    }
  ]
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
