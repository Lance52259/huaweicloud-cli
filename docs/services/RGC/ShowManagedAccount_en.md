# ShowManagedAccount

This API is used to query an organization account that is enrolled by RGC.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/managed-organization/managed-accounts/{{managed_account_id}}`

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
hcloud RGC ShowManagedAccount --cli-profile=profileName --managed_account_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account_id": "string",
  "account_name": "string",
  "account_type": "string",
  "blueprint_product_id": "string",
  "blueprint_product_version": "string",
  "blueprint_status": "string",
  "created_at": "2023-11-15T07:32:12.283Z",
  "identity_store_user_name": "string",
  "is_blueprint_has_multi_account_resource": "boolean",
  "manage_account_id": "string",
  "message": "string",
  "owner": "string",
  "parent_organizational_unit_id": "string",
  "parent_organizational_unit_name": "string",
  "regions": [
    {
      "region": "string",
      "region_status": "string"
    }
  ],
  "state": "string",
  "updated_at": "2023-11-15T07:32:12.283Z"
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
