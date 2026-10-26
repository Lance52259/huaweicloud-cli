# ShowManagedAccountTemplate

This API is used to query the template information of an enrolled account in an organization.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/managed-organization/managed-accounts/{{managed_account_id}}/blueprint`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --managed_account_id
    required    string    path    ID of an enrolled account.
```

## Examples

```bash
hcloud RGC ShowManagedAccountTemplate --cli-profile=profileName --managed_account_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account_id": "string",
  "account_name": "string",
  "blueprint_product_id": "string",
  "blueprint_product_impl_detail": "jsonString",
  "blueprint_product_impl_type": "string",
  "blueprint_product_name": "string",
  "blueprint_product_version": "string",
  "blueprint_status": "string",
  "manage_account_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
