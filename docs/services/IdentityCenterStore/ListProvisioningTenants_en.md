# ListProvisioningTenants

This API is used to check whether SCIM automatic provisioning is enabled. It returns detailed provisioning information if the function is enabled. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `GET /v1/identity-stores/{{identity_store_id}}/provision-tenant`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
```

## Examples

```bash
hcloud IdentityCenterStore ListProvisioningTenants --cli-profile=profileName --identity_store_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  provisioning_tenants.[N].creation_time
    number    Creation time.
  provisioning_tenants.[N].scim_endpoint
    string    SCIM endpoint.
  provisioning_tenants.[N].tenant_id
    string    Globally unique ID generated after auto-provisioning is enabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "provisioning_tenants": [
    {
      "creation_time": 1754277890722,
      "scim_endpoint": "https://scim.cn-north-4.myhuaweicloud.com/e0d69be4-ee68-4653-97xxxxxxx/scim/v2/",
      "tenant_id": "e0d69be4-ee68-4653-97e4-9exxxxxx"
    }
  ]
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
