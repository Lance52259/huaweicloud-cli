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

Successful response (HTTP 200) fields:

```text
  deployed_version
    string    Version of the deployed landing zone.
  landing_zone_status
    string    Setup status of the landing zone. It can be processing or completed.
  percentage_complete
    integer    Progress of setting up a landing zone.
  percentage_details.[N].percentage_name
    string    Progress name.
  percentage_details.[N].percentage_status
    string    Progress.
  landing_zone_action_type
    string    Actions to be performed on the landing zone.
  message.[N].level
    string    Severity of a landing zone error.
  message.[N].message
    string    Error details of the landing zone.
  regions.[N].region
    string    Region name.
  regions.[N].region_configuration_status
    string    Region status.
```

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
