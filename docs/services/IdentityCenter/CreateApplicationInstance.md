# CreateApplicationInstance

创建应用程序实例。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`POST /v1/instances/{{instance_id}}/application-instances`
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
  --name
    required    string    body    应用程序实例UUID
  --template_id
    required    string    body    应用程序模板Id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenter CreateApplicationInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter CreateApplicationInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "name": "string",
    "template_id": "string"
  },
  "path": {
    "instance_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenter CreateApplicationInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  application_instance
    string    应用程序实例
  application_instance.active_certificate
    string    已激活的证书
  application_instance.active_certificate.algorithm
    string    证书生成算法
  application_instance.active_certificate.certificate
    string    应用程序证书
  application_instance.active_certificate.certificate_id
    string    应用程序证书Id
  application_instance.active_certificate.expiry_date
    integer    证书过期时间
  application_instance.active_certificate.status
    string    证书状态
  application_instance.active_certificate.key_size
    string    密钥大小
  application_instance.active_certificate.issue_date
    integer    证书生成时间
  application_instance.display
    string    应用程序显示信息
  application_instance.display.description
    string    应用程序描述
  application_instance.display.display_name
    string    应用程序显示名称
  application_instance.display.icon
    string    应用程序图标
  application_instance.identity_provider_config
    string    身份提供商配置信息
  application_instance.identity_provider_config.issuer_url
    string    身份提供商issuer
  application_instance.identity_provider_config.metadata_url
    string    身份提供商元数据
  application_instance.identity_provider_config.remote_login_url
    string    身份提供商远程登录链接
  application_instance.identity_provider_config.remote_logout_url
    string    身份提供商远程登出链接
  application_instance.application_instance_id
    string    应用程序实例唯一标识ID
  application_instance.name
    string    应用程序UUID
  application_instance.visible
    boolean    应用程序在门户是否可见
  application_instance.response_config
    string    应用程序属性配置信息
  application_instance.response_config.properties.{*}.source.[N]
    array<string>    属性映射值
  application_instance.response_config.subject
    string    Subject属性映射配置
  application_instance.response_config.subject.source.[N]
    array<string>    属性映射值
  application_instance.response_config.relay_state
    string    中继状态
  application_instance.response_config.ttl
    string    会话过期时间
  application_instance.response_schema_config
    string    应用程序Schema属性映射配置信息
  application_instance.response_schema_config.properties.{*}.attr_name_format
    string    额外添加的属性的格式
  application_instance.response_schema_config.properties.{*}.include
    string    是否包含额外属性
  application_instance.response_schema_config.subject
    string    Subject属性映射Schema配置
  application_instance.response_schema_config.subject.name_id_format
    string    NameID的格式
  application_instance.response_schema_config.subject.include
    string    是否包含NameID
  application_instance.response_schema_config.supported_name_id_formats.[N]
    array<string>    应用程序支持的Subject NameID格式
  application_instance.security_config
    string    证书配置信息
  application_instance.security_config.ttl
    string    证书过期时间
  application_instance.status
    string    应用程序实例状态
  application_instance.template
    string    应用程序所依赖模板信息
  application_instance.template.application
    string    应用程序模板显示信息
  application_instance.template.application.application_id
    string    应用程序Id,以app-为前缀
  application_instance.template.application.display
    string    应用程序显示信息
  application_instance.template.application.display.description
    string    应用程序描述
  application_instance.template.application.display.display_name
    string    应用程序显示名称
  application_instance.template.application.display.icon
    string    应用程序图标
  application_instance.template.application.application_type
    string    应用程序类型
  application_instance.template.response_config
    string    应用程序属性配置信息
  application_instance.template.response_config.properties.{*}.source.[N]
    array<string>    属性映射值
  application_instance.template.response_config.subject
    string    Subject属性映射配置
  application_instance.template.response_config.subject.source.[N]
    array<string>    属性映射值
  application_instance.template.response_config.relay_state
    string    中继状态
  application_instance.template.response_config.ttl
    string    会话过期时间
  application_instance.template.response_schema_config
    string    应用程序属性映射配置信息
  application_instance.template.response_schema_config.properties.{*}.attr_name_format
    string    额外添加的属性的格式
  application_instance.template.response_schema_config.properties.{*}.include
    string    是否包含额外属性
  application_instance.template.response_schema_config.subject
    string    Subject属性映射Schema配置
  application_instance.template.response_schema_config.subject.name_id_format
    string    NameID的格式
  application_instance.template.response_schema_config.subject.include
    string    是否包含NameID
  application_instance.template.response_schema_config.supported_name_id_formats.[N]
    array<string>    应用程序支持的Subject NameID格式
  application_instance.template.sso_protocol
    string    支持的协议
  application_instance.template.security_config
    string    证书配置信息
  application_instance.template.security_config.ttl
    string    证书过期时间
  application_instance.template.service_provider_config
    string    服务提供商配置信息
  application_instance.template.service_provider_config.audience
    string    SAML受众
  application_instance.template.service_provider_config.require_request_signature
    boolean    是否需要签名
  application_instance.template.service_provider_config.consumers.[N].binding
    string    SAML传输协议
  application_instance.template.service_provider_config.consumers.[N].default_value
    boolean    是否是默认接收方
  application_instance.template.service_provider_config.consumers.[N].location
    string    SAML ACS Url
  application_instance.template.service_provider_config.start_url
    string    应用程序启动Url
  application_instance.template.template_id
    string    应用程序模板唯一标识ID
  application_instance.template.template_version
    string    应用程序模板版本
  application_instance.service_provider_config
    string    服务提供商配置信息
  application_instance.service_provider_config.audience
    string    SAML受众
  application_instance.service_provider_config.require_request_signature
    boolean    是否需要签名
  application_instance.service_provider_config.consumers.[N].binding
    string    SAML传输协议
  application_instance.service_provider_config.consumers.[N].default_value
    boolean    是否是默认接收方
  application_instance.service_provider_config.consumers.[N].location
    string    SAML ACS Url
  application_instance.service_provider_config.start_url
    string    应用程序启动Url
  application_instance.client_id
    string    OIDC Client ID
  application_instance.end_user_visible
    boolean    用户是否可见
  application_instance.managed_account
    string    组员所属账号ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "application_instance": {
    "active_certificate": {
      "algorithm": "SHA256withRSA",
      "certificate": "certificate",
      "certificate_id": "cer-ea56cf20-4ec3-445a-883f-eb70f35fe7d1",
      "expiry_date": 1911427200000,
      "issue_date": 1753695145064,
      "key_size": "3072",
      "status": "ACTIVE"
    },
    "application_instance_id": "app-ins-a033c907016a59ae",
    "client_id": null,
    "display": {
      "description": "Custom SAML 2.0 application",
      "display_name": "Custom SAML 2.0 application",
      "icon": ""
    },
    "end_user_visible": null,
    "identity_provider_config": {
      "issuer_url": "https://idcenter.ulanqab.huawei.com/v1/saml/assertion/OGMxZWVmM2EyNDE5NDVmNjljM2QzYTZiMDI1MmU3ODNfZC05NDE0MDdiNGIzX2FwcC1pbnMtYTAzM2M5MDcwMTZhNTlhZQ==",
      "metadata_url": "https://idcenter.ulanqab.huawei.com/v1/saml/metadata/OGMxZWVmM2EyNDE5NDVmNjljM2QzYTZiMDI1MmU3ODNfZC05NDE0MDdiNGIzX2FwcC1pbnMtYTAzM2M5MDcwMTZhNTlhZQ==",
      "remote_login_url": "https://idcenter.ulanqab.huawei.com/v1/saml/assertion/OGMxZWVmM2EyNDE5NDVmNjljM2QzYTZiMDI1MmU3ODNfZC05NDE0MDdiNGIzX2FwcC1pbnMtYTAzM2M5MDcwMTZhNTlhZQ==",
      "remote_logout_url": "https://idcenter.ulanqab.huawei.com/v1/saml/logout/OGMxZWVmM2EyNDE5NDVmNjljM2QzYTZiMDI1MmU3ODNfZC05NDE0MDdiNGIzX2FwcC1pbnMtYTAzM2M5MDcwMTZhNTlhZQ=="
    },
    "managed_account": "8c1eef3a241945f69c3d3a6b0252e783",
    "name": "a689ebed-1b68-44b0-af97-0be880c30127",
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
      "ttl": "P5Y"
    },
    "service_provider_config": {
      "audience": null,
      "consumers": null,
      "require_request_signature": false,
      "start_url": null
    },
    "status": "CREATED",
    "template": {
      "application": {
        "application_id": "app-ff1258a63a4axxxx",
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
    },
    "visible": true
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
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
