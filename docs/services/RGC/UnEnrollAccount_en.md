# UnEnrollAccount

This API is used to cancel the RGC management of an organization account.

- Service: RGC (RGC)
- API Version: v1
- Request: `POST /v1/managed-organization/managed-accounts/{{managed_account_id}}/un-enroll`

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
hcloud RGC UnEnrollAccount --cli-profile=profileName --managed_account_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  operation_id
    string    Operation ID for creating an account, enrolling an account, or registering an OU.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operation_id": "string"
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
