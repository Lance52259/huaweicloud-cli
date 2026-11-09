# ShowLandingZoneConfiguration

This API is used to query all configurations of the current landing zone.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/landing-zone/configuration`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud RGC ShowLandingZoneConfiguration --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  common_configuration.home_region
    string    Name of the home region.
  common_configuration.cloud_trail_type
    boolean    CTS configuration status.
  common_configuration.identity_center_status
    string    Whether to set IAM Identity Center for the landing zone.
  common_configuration.organization_structure_type
    string    Organization type. It can be **STANDARD** or **NON_STANDARD**.
  logging_configuration.logging_bucket_name
    string    Name of a log aggregation bucket.
  logging_configuration.access_logging_bucket.retention_days
    integer    Retention days of a bucket.
  logging_configuration.access_logging_bucket.enable_multi_az
    boolean    Whether multi-AZ storage is allowed.
  logging_configuration.logging_bucket.retention_days
    integer    Retention days of a bucket.
  logging_configuration.logging_bucket.enable_multi_az
    boolean    Whether multi-AZ storage is allowed.
  organization_structure.[N].organizational_unit_name
    string    Name of a registered OU.
  organization_structure.[N].organizational_unit_type
    string    Type of the registered OU. It can be a foundational OU or a custom OU.
  organization_structure.[N].accounts.[N].account_name
    string    Name of an enrolled account.
  organization_structure.[N].accounts.[N].account_id
    string    A unique identifier of an enrolled account.
  organization_structure.[N].accounts.[N].account_type
    string    Type of an enrolled account. It can be LOGGING or SECURITY.
  regions.[N].region
    string    Region name.
  regions.[N].region_configuration_status
    string    Region status.
```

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
