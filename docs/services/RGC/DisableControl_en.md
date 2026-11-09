# DisableControl

This API is used to disable a governance policy from an OU in an organization.

- Service: RGC (RGC)
- API Version: v1
- Request: `POST /v1/governance/controls/disable`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --identifier
    required    string    body    Governance policy ID.
  --target_identifier
    required    string    body    ID of an OU.
```

## Examples

```bash
hcloud RGC DisableControl --cli-profile=profileName --identifier=value --target_identifier=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  control_operate_request_id
    string    Operation ID of a governance policy.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "control_operate_request_id": "string"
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
