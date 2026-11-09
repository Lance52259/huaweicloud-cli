# ShowManagedCoreAccount

This API is used to list all enrolled core accounts in an organization.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/managed-organization/managed-core-accounts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --account_type
    required    string    query    Type of an enrolled account. It can be LOGGING, SECURITY, or PRIMARY.
```

## Examples

```bash
hcloud RGC ShowManagedCoreAccount --cli-profile=profileName --account_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  account_id
    string    ID of an enrolled account.
  account_name
    string    Name of an enrolled account.
  core_resource_mappings.{*}
    string    Mappings of core resources to fields.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account_id": "string",
  "account_name": "string",
  "core_resource_mappings": {
    "cross_account_admin_agency": "string",
    "cross_account_read_only_agency": "string",
    "notify_email": "string",
    "stack_set_urn": "string"
  }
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
