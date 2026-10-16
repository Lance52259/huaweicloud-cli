# GetApplicationInstance

查询应用程序实例详情。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/application-instances/{{application_instance_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
hcloud IdentityCenter GetApplicationInstance --cli-profile=profileName --application_instance_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_instance": {
    "active_certificate": {
      "algorithm": "SHA256withRSA",
      "certificate": "certificate text",
      "certificate_id": "cer-ea56cf20-4ec3-445a-883f-eb70f35fe7d1",
      "expiry_date": 1911427200000,
      "issue_date": 1753695145064,
      "key_size": "3072",
      "status": "ACTIVE"
    },
    "application_instance_id": "app-ins-a033c907016a59ae",
    "client_id": null,
    "display": {
      "description": "teststsfs",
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
      "audience": "https://console.ulanqab.huawei.com/identitycenter/?region=cn-north-7\u0026locale=zh-cn#/application/add/app-ins-a033c907016a59ae",
      "consumers": [
        {
          "binding": "urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST",
          "default_value": true,
          "location": "https://console.ulanqab.huawei.com/identitycenter/?region=cn-north-7\u0026locale=zh-cn#/application/add/app-ins-a033c907016a59ae"
        }
      ],
      "require_request_signature": false,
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
