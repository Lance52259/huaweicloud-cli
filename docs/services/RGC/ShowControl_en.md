# ShowControl

This API is used to query details about a preset governance policy.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/governance/controls/{{control_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --control_id
    required    string    path    Governance policy ID.
```

## Examples

```bash
hcloud RGC ShowControl --cli-profile=profileName --control_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "aliases": [
    "string"
  ],
  "artifacts": [
    {
      "content": {
        "ch": "string",
        "en": "string"
      },
      "type": "string"
    }
  ],
  "behavior": "string",
  "control_objective": "string",
  "framework": [
    "string"
  ],
  "guidance": "string",
  "identifier": "string",
  "implementation": "string",
  "owner": "string",
  "release_date": "2023-11-21T06:55:57.419Z",
  "resource": [
    "string"
  ],
  "service": "string",
  "severity": "string",
  "version": "string"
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
