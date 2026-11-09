# ShowAvailableUpdates

This API is used to check whether the landing zone needs to be updated.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/landing-zone/available-updates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud RGC ShowAvailableUpdates --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  baseline_update_available
    boolean    Whether the current landing zone version is the latest.
  control_update_available
    boolean    Controls if a new governance policy is enabled for the current account.
  landing_zone_update_available
    boolean    Whether the landing zone can be updated.
  service_landing_zone_version
    string    Latest version of the landing zone.
  user_landing_zone_version
    string    Current version of the landing zone.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "baseline_update_available": true,
  "control_update_available": true,
  "landing_zone_update_available": true,
  "service_landing_zone_version": "string",
  "user_landing_zone_version": "string"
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
