# ListOperation

This API is used to query operations on registered OUs and enrolled accounts in RGC.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/managed-organization`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --account_id
    optional    string    query    ID of an enrolled account.
  --organizational_unit_id
    optional    string    query    ID of a registered OU.
```

## Examples

```bash
hcloud RGC ListOperation --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message": "string",
  "operation_id": "string",
  "percentage_complete": 0,
  "percentage_details": [
    {
      "percentage_name": "string",
      "percentage_status": "string"
    }
  ],
  "status": "string"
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
