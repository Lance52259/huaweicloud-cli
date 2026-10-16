# ListQuota

This API is used to query resource sharing quotas in the current account.

- Service: RAM (RAM)
- API Version: v1
- Request: `GET /v1/resource-shares/quotas`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
```

## Examples

```bash
hcloud RAM ListQuota --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "max": 1,
        "min": 0,
        "quota": 0,
        "type": "string",
        "used": 0
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
