# ShowOrganizationShare

This API is used to check whether sharing with Organizations is enabled.

- Service: RAM (RAM)
- API Version: v1
- Request: `GET /v1/organization-share`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
```

## Examples

```bash
hcloud RAM ShowOrganizationShare --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  enabled
    boolean    Whether sharing with Organizations is enabled. If the value is true, sharing with Organizations is enabled. The default value is false.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enabled": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
