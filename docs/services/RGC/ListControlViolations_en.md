# ListControlViolations

This API is used to list all non-compliant resources in an organization.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/governance/control-violations`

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
hcloud RGC ListControlViolations --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "control_violations": [
    {
      "account_id": "string",
      "account_name": "string",
      "control_id": "string",
      "display_name": "string",
      "name": "string",
      "parent_organizational_unit_id": "string",
      "parent_organizational_unit_name": "string",
      "region": "string",
      "resource": "string",
      "resource_name": "string",
      "resource_type": "string",
      "service": "string"
    }
  ]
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
