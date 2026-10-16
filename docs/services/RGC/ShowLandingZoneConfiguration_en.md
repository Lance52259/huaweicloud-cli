# ShowLandingZoneConfiguration

This API is used to query all configurations of the current landing zone.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/landing-zone/configuration`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud RGC ShowLandingZoneConfiguration --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "common_configuration": {
    "cloud_trail_type": true,
    "home_region": "string"
  },
  "logging_configuration": {
    "access_logging_bucket": {
      "retention_days": 5475
    },
    "logging_bucket": {
      "retention_days": 5475
    }
  },
  "organization_structure": [
    {
      "accounts": [
        {
          "account_name": "string",
          "account_type": "LOGGING"
        }
      ],
      "organizational_unit_name": "string",
      "organizational_unit_type": "CORE"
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
