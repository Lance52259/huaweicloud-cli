# ListApplicationTemplates

查询应用程序模板列表。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/application-templates`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --application_id
    required    string    query    应用程序ID，以app-为前缀
```

## 请求示例

```bash
hcloud IdentityCenter ListApplicationTemplates --cli-profile=profileName --application_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  application_templates.[N].application
    string    应用程序模板显示信息
  application_templates.[N].application.application_id
    string    应用程序Id,以app-为前缀
  application_templates.[N].application.display
    string    应用程序显示信息
  application_templates.[N].application.display.description
    string    应用程序描述
  application_templates.[N].application.display.display_name
    string    应用程序显示名称
  application_templates.[N].application.display.icon
    string    应用程序图标
  application_templates.[N].application.application_type
    string    应用程序类型
  application_templates.[N].response_config
    string    应用程序属性配置信息
  application_templates.[N].response_config.properties.{*}.source.[N]
    array<string>    属性映射值
  application_templates.[N].response_config.subject
    string    Subject属性映射配置
  application_templates.[N].response_config.subject.source.[N]
    array<string>    属性映射值
  application_templates.[N].response_config.relay_state
    string    中继状态
  application_templates.[N].response_config.ttl
    string    会话过期时间
  application_templates.[N].response_schema_config
    string    应用程序属性映射配置信息
  application_templates.[N].response_schema_config.properties.{*}.attr_name_format
    string    额外添加的属性的格式
  application_templates.[N].response_schema_config.properties.{*}.include
    string    是否包含额外属性
  application_templates.[N].response_schema_config.subject
    string    Subject属性映射Schema配置
  application_templates.[N].response_schema_config.subject.name_id_format
    string    NameID的格式
  application_templates.[N].response_schema_config.subject.include
    string    是否包含NameID
  application_templates.[N].response_schema_config.supported_name_id_formats.[N]
    array<string>    应用程序支持的Subject NameID格式
  application_templates.[N].sso_protocol
    string    支持的协议
  application_templates.[N].security_config
    string    证书配置信息
  application_templates.[N].security_config.ttl
    string    证书过期时间
  application_templates.[N].service_provider_config
    string    服务提供商配置信息
  application_templates.[N].service_provider_config.audience
    string    SAML受众
  application_templates.[N].service_provider_config.require_request_signature
    boolean    是否需要签名
  application_templates.[N].service_provider_config.consumers.[N].binding
    string    SAML传输协议
  application_templates.[N].service_provider_config.consumers.[N].default_value
    boolean    是否是默认接收方
  application_templates.[N].service_provider_config.consumers.[N].location
    string    SAML ACS Url
  application_templates.[N].service_provider_config.start_url
    string    应用程序启动Url
  application_templates.[N].template_id
    string    应用程序模板唯一标识ID
  application_templates.[N].template_version
    string    应用程序模板版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_templates": [
    {
      "application": {
        "application_id": "app-ff1258a63a4a263f",
        "application_type": "",
        "display": {
          "description": "Custom SAML 2.0 application",
          "display_name": "Custom SAML 2.0 application",
          "icon": ""
        }
      },
      "response_config": {
        "properties": {},
        "relay_state": null,
        "subject": null,
        "ttl": "PT1H"
      },
      "response_schema_config": {
        "properties": {},
        "subject": null,
        "supported_name_id_formats": null
      },
      "security_config": {
        "ttl": null
      },
      "service_provider_config": {
        "audience": null,
        "consumers": null,
        "require_request_signature": false,
        "start_url": null
      },
      "sso_protocol": "SAML",
      "template_id": "tpl-88f215b39bfc7575",
      "template_version": "1"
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
