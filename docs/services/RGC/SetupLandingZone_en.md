# SetupLandingZone

This API is used to create or update a landing zone in the current region.

- Service: RGC (RGC)
- API Version: v1
- Request: `POST /v1/landing-zone/setup`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --home_region
    required    string    body    Home region.
  --organization_structure.[N].organizational_unit_type
    required    string    body    Type of the registered OU. It can be a foundational OU or a custom OU.
  --region_configuration_list.[N].region
    required    string    body    Region name.
  --region_configuration_list.[N].region_configuration_status
    required    string    body    Region status.
  --setup_landing_zone_action_type
    required    string    body    Type of a landing zone. It can be CREATE, REPAIR, or UPDATE.
  --baseline_version
    optional    string    body    Baseline version.
  --cloud_trail_type
    optional    boolean    body    Controls if organization aggregation is configured.
  --deny_ungoverned_regions
    optional    boolean    body    Whether the governance policy for region deny is allowed. The default value is false.
  --identity_center_status
    optional    string    body    Whether to set IAM Identity Center for the landing zone.
  --identity_store_email
    optional    string    body    Email address used by the administrator to create an Identity Center user for enrolling accounts.
  --kms_key_id
    optional    string    body    Encrypted field.
  --logging_configuration.access_logging_bucket.enable_multi_az
    optional    boolean    body    Whether multi-AZ storage is allowed.
  --logging_configuration.access_logging_bucket.retention_days
    optional    integer    body    Retention days of a bucket.
  --logging_configuration.logging_bucket.enable_multi_az
    optional    boolean    body    Whether multi-AZ storage is allowed.
  --logging_configuration.logging_bucket.retention_days
    optional    integer    body    Retention days of a bucket.
  --logging_configuration.logging_bucket_name
    optional    string    body    Name of a log aggregation bucket.
  --organization_structure.[N].accounts.[N].account_email
    optional    string    body    Email address of an enrolled account.
  --organization_structure.[N].accounts.[N].account_id
    optional    string    body    A unique identifier of an enrolled account.
  --organization_structure.[N].accounts.[N].account_name
    optional    string    body    Name of an enrolled account.
  --organization_structure.[N].accounts.[N].account_type
    optional    string    body    Type of an enrolled account. It can be LOGGING or SECURITY.
  --organization_structure.[N].accounts.[N].phone
    optional    string    body    Mobile number.
  --organization_structure.[N].organizational_unit_name
    optional    string    body    Name of a registered OU.
  --organization_structure_type
    optional    string    body    Organization type. It can be **STANDARD** or **NON_STANDARD**.
```

## Examples

1. Run `hcloud RGC SetupLandingZone --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RGC SetupLandingZone --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "baseline_version": "value",
    "cloud_trail_type": true,
    "deny_ungoverned_regions": true,
    "home_region": "value",
    "identity_center_status": "value",
    "identity_store_email": "value",
    "kms_key_id": "value",
    "logging_configuration": {
      "access_logging_bucket": {
        "enable_multi_az": true,
        "retention_days": 1
      },
      "logging_bucket": {
        "enable_multi_az": true,
        "retention_days": 1
      },
      "logging_bucket_name": "value"
    },
    "organization_structure": [
      {
        "accounts": [
          {
            "account_email": "value",
            "account_id": "value",
            "account_name": "value",
            "account_type": "value",
            "phone": "value"
          }
        ],
        "organizational_unit_name": "value",
        "organizational_unit_type": "value"
      }
    ],
    "organization_structure_type": "value",
    "region_configuration_list": [
      {
        "region": "value",
        "region_configuration_status": "value"
      }
    ],
    "setup_landing_zone_action_type": "value"
  }
}
```

```bash
hcloud RGC SetupLandingZone --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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
