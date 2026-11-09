# DescribeApplicationProvider

查询应用程序提供者详情。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/application-providers/{{application_provider_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --application_provider_id
    required    string    path    应用程序提供方Id
```

## 请求示例

```bash
hcloud IdentityCenter DescribeApplicationProvider --cli-profile=profileName --application_provider_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  application_provider_urn
    string    应用程序提供者URN
  display_data
    string    应用程序提供者显示信息
  display_data.description
    string    应用程序提供商描述
  display_data.display_name
    string    应用程序提供商显示名
  display_data.icon_url
    string    应用程序提供商图标
  federation_protocol
    string    支持的协议
  application_provider_id
    string    应用程序提供者唯一标识符（ID）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_provider_id": "app-xxxxxxx",
  "application_provider_urn": "IdentityCenter::x-xxxxx",
  "display_data": {
    "description": "description",
    "display_name": "custom-saml"
  },
  "federation_protocol": "SAML"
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
