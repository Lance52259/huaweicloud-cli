# ListApplicationInstances

列出应用程序实例。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/application-instances`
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
  --limit
    optional    integer    query    每个请求返回的最大结果数。
  --marker
    optional    string    query    分页标记
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenter ListApplicationInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter ListApplicationInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenter ListApplicationInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  application_instances.[N].active_certificate
    string    已激活的证书
  application_instances.[N].active_certificate.algorithm
    string    证书生成算法
  application_instances.[N].active_certificate.certificate
    string    应用程序证书
  application_instances.[N].active_certificate.certificate_id
    string    应用程序证书Id
  application_instances.[N].active_certificate.expiry_date
    integer    证书过期时间
  application_instances.[N].active_certificate.status
    string    证书状态
  application_instances.[N].active_certificate.key_size
    string    密钥大小
  application_instances.[N].active_certificate.issue_date
    integer    证书生成时间
  application_instances.[N].display
    string    应用程序显示信息
  application_instances.[N].display.description
    string    应用程序描述
  application_instances.[N].display.display_name
    string    应用程序显示名称
  application_instances.[N].display.icon
    string    应用程序图标
  application_instances.[N].identity_provider_config
    string    身份提供商配置信息
  application_instances.[N].identity_provider_config.issuer_url
    string    身份提供商issuer
  application_instances.[N].identity_provider_config.metadata_url
    string    身份提供商元数据
  application_instances.[N].identity_provider_config.remote_login_url
    string    身份提供商远程登录链接
  application_instances.[N].identity_provider_config.remote_logout_url
    string    身份提供商远程登出链接
  application_instances.[N].application_instance_id
    string    应用程序实例唯一标识ID
  application_instances.[N].name
    string    应用程序UUID
  application_instances.[N].visible
    boolean    应用程序在门户是否可见
  application_instances.[N].response_config
    string    应用程序属性配置信息
  application_instances.[N].response_config.properties.{*}.source.[N]
    array<string>    属性映射值
  application_instances.[N].response_config.subject
    string    Subject属性映射配置
  application_instances.[N].response_config.subject.source.[N]
    array<string>    属性映射值
  application_instances.[N].response_config.relay_state
    string    中继状态
  application_instances.[N].response_config.ttl
    string    会话过期时间
  application_instances.[N].response_schema_config
    string    应用程序Schema属性映射配置信息
  application_instances.[N].response_schema_config.properties.{*}.attr_name_format
    string    额外添加的属性的格式
  application_instances.[N].response_schema_config.properties.{*}.include
    string    是否包含额外属性
  application_instances.[N].response_schema_config.subject
    string    Subject属性映射Schema配置
  application_instances.[N].response_schema_config.subject.name_id_format
    string    NameID的格式
  application_instances.[N].response_schema_config.subject.include
    string    是否包含NameID
  application_instances.[N].response_schema_config.supported_name_id_formats.[N]
    array<string>    应用程序支持的Subject NameID格式
  application_instances.[N].security_config
    string    证书配置信息
  application_instances.[N].security_config.ttl
    string    证书过期时间
  application_instances.[N].status
    string    应用程序实例状态
  application_instances.[N].template
    string    应用程序所依赖模板信息
  application_instances.[N].template.application
    string    应用程序模板显示信息
  application_instances.[N].template.application.application_id
    string    应用程序Id,以app-为前缀
  application_instances.[N].template.application.display
    string    应用程序显示信息
  application_instances.[N].template.application.display.description
    string    应用程序描述
  application_instances.[N].template.application.display.display_name
    string    应用程序显示名称
  application_instances.[N].template.application.display.icon
    string    应用程序图标
  application_instances.[N].template.application.application_type
    string    应用程序类型
  application_instances.[N].template.response_config
    string    应用程序属性配置信息
  application_instances.[N].template.response_config.properties.{*}.source.[N]
    array<string>    属性映射值
  application_instances.[N].template.response_config.subject
    string    Subject属性映射配置
  application_instances.[N].template.response_config.subject.source.[N]
    array<string>    属性映射值
  application_instances.[N].template.response_config.relay_state
    string    中继状态
  application_instances.[N].template.response_config.ttl
    string    会话过期时间
  application_instances.[N].template.response_schema_config
    string    应用程序属性映射配置信息
  application_instances.[N].template.response_schema_config.properties.{*}.attr_name_format
    string    额外添加的属性的格式
  application_instances.[N].template.response_schema_config.properties.{*}.include
    string    是否包含额外属性
  application_instances.[N].template.response_schema_config.subject
    string    Subject属性映射Schema配置
  application_instances.[N].template.response_schema_config.subject.name_id_format
    string    NameID的格式
  application_instances.[N].template.response_schema_config.subject.include
    string    是否包含NameID
  application_instances.[N].template.response_schema_config.supported_name_id_formats.[N]
    array<string>    应用程序支持的Subject NameID格式
  application_instances.[N].template.sso_protocol
    string    支持的协议
  application_instances.[N].template.security_config
    string    证书配置信息
  application_instances.[N].template.security_config.ttl
    string    证书过期时间
  application_instances.[N].template.service_provider_config
    string    服务提供商配置信息
  application_instances.[N].template.service_provider_config.audience
    string    SAML受众
  application_instances.[N].template.service_provider_config.require_request_signature
    boolean    是否需要签名
  application_instances.[N].template.service_provider_config.consumers.[N].binding
    string    SAML传输协议
  application_instances.[N].template.service_provider_config.consumers.[N].default_value
    boolean    是否是默认接收方
  application_instances.[N].template.service_provider_config.consumers.[N].location
    string    SAML ACS Url
  application_instances.[N].template.service_provider_config.start_url
    string    应用程序启动Url
  application_instances.[N].template.template_id
    string    应用程序模板唯一标识ID
  application_instances.[N].template.template_version
    string    应用程序模板版本
  application_instances.[N].service_provider_config
    string    服务提供商配置信息
  application_instances.[N].service_provider_config.audience
    string    SAML受众
  application_instances.[N].service_provider_config.require_request_signature
    boolean    是否需要签名
  application_instances.[N].service_provider_config.consumers.[N].binding
    string    SAML传输协议
  application_instances.[N].service_provider_config.consumers.[N].default_value
    boolean    是否是默认接收方
  application_instances.[N].service_provider_config.consumers.[N].location
    string    SAML ACS Url
  application_instances.[N].service_provider_config.start_url
    string    应用程序启动Url
  application_instances.[N].client_id
    string    OIDC Client ID
  application_instances.[N].end_user_visible
    boolean    用户是否可见
  application_instances.[N].managed_account
    string    组员所属账号ID
  page_info
    string    分页信息
  page_info.next_marker
    string    如果存在，则表示可用的输出比当前响应中包含的输出多。在对操作的后续调用中，在标签请求参数中使用此值，以获取输出的下一部分。您应该重复此操作，直到next_marker响应元素返回为null
  page_info.current_count
    integer    本页返回条目数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_instances": [
    {
      "active_certificate": {
        "algorithm": "SHA256withRSA",
        "certificate": "-----BEGIN CERTIFICATE-----\r\nMIIEzDCC***********r7b7bwtA7lyC5wVnaI5uU=\r\n-----END CERTIFICATE-----",
        "certificate_id": "cer-94b6ee1***********0d5cc7f",
        "expiry_date": 1913587200000,
        "issue_date": 1755825219580,
        "key_size": "3072",
        "status": "ACTIVE"
      },
      "application_instance_id": "app-ins-1e2dd44230b3195b",
      "client_id": null,
      "display": {
        "description": "***********",
        "display_name": "HuaweiCloud IAM",
        "icon": ""
      },
      "end_user_visible": null,
      "identity_provider_config": {
        "issuer_url": "https://idcenter.huaweicloud.com/v1/saml/assertion/OWVjNmY0ZjVkZDI4NDg1***********WUyZGQ0NDIzMGIzMTk1Yg==",
        "metadata_url": "https://idcenter.huaweicloud.com/v1/saml/metadata/OWVjNmY0ZjVkZDI4ND***********ZGQ0NDIzMGIzMTk1Yg==",
        "remote_login_url": "https://idcenter.huaweicloud.com/v1/saml/assertion/OWVjNmY0Zj***********GQ0NDIzMGIzMTk1Yg==",
        "remote_logout_url": "https://idcenter.huaweicloud.com/v1/saml/logout/OWVjNmY0ZjVkZDI4N***********UyZGQ0NDIzMGIzMTk1Yg=="
      },
      "managed_account": "9ec6f4f5dd***********c5428331",
      "name": "439977c1-8b******dca7cfc668bc",
      "response_config": {
        "properties": {
          "IAM_SAML_Attributes_domain_id": {
            "source": [
              "9ec********8331"
            ]
          },
          "IAM_SAML_Attributes_idp_id": {
            "source": [
              "IdCCCE"
            ]
          },
          "IAM_SAML_Attributes_redirect_url": {
            "source": [
              "https://console.huaweicloud.com/iam/?agencyId=********region=cn-north-4\u0026locale=zh-cn#/iam/users"
            ]
          },
          "UserName": {
            "source": [
              "${user:name}"
            ]
          }
        },
        "relay_state": null,
        "subject": {
          "source": [
            "${user:name}"
          ]
        },
        "ttl": "PT1H"
      },
      "response_schema_config": {
        "properties": {
          "IAM_SAML_Attributes_domain_id": {
            "attr_name_format": "urn:oasis:names:tc:SAML:2.0:attrname-format:basic",
            "include": "YES"
          },
          "IAM_SAML_Attributes_idp_id": {
            "attr_name_format": "urn:oasis:names:tc:SAML:2.0:attrname-format:basic",
            "include": "YES"
          },
          "IAM_SAML_Attributes_redirect_url": {
            "attr_name_format": "urn:oasis:names:tc:SAML:2.0:attrname-format:basic",
            "include": "YES"
          },
          "UserName": {
            "attr_name_format": "urn:oasis:names:tc:SAML:2.0:attrname-format:basic",
            "include": "YES"
          }
        },
        "subject": {
          "include": "REQUIRED",
          "name_id_format": "urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress"
        },
        "supported_name_id_formats": []
      },
      "security_config": {
        "ttl": "P5Y"
      },
      "service_provider_config": {
        "audience": "https://auth.huaweicloud.com/",
        "consumers": [
          {
            "binding": "urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST",
            "default_value": true,
            "location": "https://auth.huaweicloud.com/authui/saml/SAMLAssertionConsumer"
          }
        ],
        "require_request_signature": true,
        "start_url": null
      },
      "status": "ENABLED",
      "template": {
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
      },
      "visible": true
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
