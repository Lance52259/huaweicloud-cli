# ShowLandingZoneStatus

This API is used to query the status of landing zone setup.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/landing-zone/status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud RGC ShowLandingZoneStatus --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "deployed_version": "string",
  "landing_zone_action_type": "string",
  "landing_zone_status": "string",
  "message": [
    {
      "level": "string",
      "message": "string"
    }
  ],
  "percentage_complete": 100,
  "percentage_details": [
    {
      "percentage_name": "string",
      "percentage_status": "string"
    }
  ],
  "regions": [
    {
      "region": "string",
      "region_configuration_status": "ENABLED"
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
