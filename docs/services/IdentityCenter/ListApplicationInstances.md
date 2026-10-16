# ListApplicationInstances

列出应用程序实例。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/application-instances`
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
  --limit
    optional    integer    query    每个请求返回的最大结果数。
  --marker
    optional    string    query    分页标记
```

## 请求示例

1. 执行 `hcloud IdentityCenter ListApplicationInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter ListApplicationInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud IdentityCenter ListApplicationInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
