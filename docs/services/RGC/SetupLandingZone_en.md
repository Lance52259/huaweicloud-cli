# SetupLandingZone

This API is used to create or update a landing zone in the current region.

- Service: RGC (RGC)
- API Version: v1
- Request: `POST /v1/landing-zone/setup`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RGC SetupLandingZone --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RGC SetupLandingZone --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "baseline_version": "string",
    "cloud_trail_type": true,
    "deny_ungoverned_regions": true,
    "home_region": "string",
    "identity_center_status": "ENABLE",
    "identity_store_email": "string",
    "kms_key_id": "string",
    "logging_configuration": {
      "access_logging_bucket": {
        "enable_multi_az": true,
        "retention_days": 0
      },
      "logging_bucket": {
        "enable_multi_az": true,
        "retention_days": 0
      },
      "logging_bucket_name": "string"
    },
    "organization_structure": [
      {
        "accounts": [
          {
            "account_email": "string",
            "account_id": "string",
            "account_name": "string",
            "account_type": "LOGGING",
            "phone": "string"
          }
        ],
        "organizational_unit_name": "string",
        "organizational_unit_type": "CORE"
      }
    ],
    "organization_structure_type": "STANDARD",
    "region_configuration_list": [
      {
        "region": "string",
        "region_configuration_status": "ENABLED"
      }
    ],
    "setup_landing_zone_action_type": "CREATE"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RGC SetupLandingZone --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
