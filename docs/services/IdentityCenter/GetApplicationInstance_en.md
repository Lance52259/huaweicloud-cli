# GetApplicationInstance

This API is used to query application instance details. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/instances/{{instance_id}}/application-instances/{{application_instance_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --application_instance_id
    required    string    path    Application instance ID. Its prefix is **app-ins-**.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
```

## Examples

```bash
hcloud IdentityCenter GetApplicationInstance --cli-profile=profileName --application_instance_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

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
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
