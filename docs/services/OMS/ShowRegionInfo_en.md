# ShowRegionInfo

This API is used to query regions  supported for a cloud vendor.

- Service: OMS (OMS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/objectstorage/data-center`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud OMS ShowRegionInfo --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].service_name
    string    The cloud vendor name.
  [N].region_list.[N].cloud_type
    string    The cloud service name.
  [N].region_list.[N].value
    string    The region name.
  [N].region_list.[N].description
    string    The region description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "region_list": [
      {
        "cloud_type": "AWS",
        "description": "US Standard (N. Virginia)",
        "value": "us-east-1"
      },
      {
        "cloud_type": "AWS",
        "description": "US West (N. California)",
        "value": "us-west-1"
      },
      {
        "cloud_type": "AWS",
        "description": "US West (Oregon)",
        "value": "us-west-2"
      },
      {
        "cloud_type": "AWS",
        "description": "EU (Ireland)",
        "value": "eu-west-1"
      },
      {
        "cloud_type": "AWS",
        "description": "EU (Frankfurt)",
        "value": "eu-central-1"
      },
      {
        "cloud_type": "AWS",
        "description": "Asia Pacific (Tokyo)",
        "value": "ap-northeast-1"
      },
      {
        "cloud_type": "AWS",
        "description": "Asia Pacific (Seoul)",
        "value": "ap-northeast-2"
      },
      {
        "cloud_type": "AWS",
        "description": "Asia Pacific (Singapore)",
        "value": "ap-southeast-1"
      },
      {
        "cloud_type": "AWS",
        "description": "Asia Pacific (Sydney)",
        "value": "ap-southeast-2"
      },
      {
        "cloud_type": "AWS",
        "description": "Asia Pacific (Mumbai)",
        "value": "ap-south-1"
      },
      {
        "cloud_type": "AWS",
        "description": "South America (Sao Paulo)",
        "value": "sa-east-1"
      },
      {
        "cloud_type": "AWS",
        "description": "US East (Ohio)",
        "value": "us-east-2"
      },
      {
        "cloud_type": "AWS",
        "description": "EU (London)",
        "value": "eu-west-2"
      },
      {
        "cloud_type": "AWS",
        "description": "Canada (Central)",
        "value": "ca-central-1"
      },
      {
        "cloud_type": "AWS",
        "description": "Asia Pacific (Hong Kong)",
        "value": "ap-east-1"
      }
    ],
    "service_name": "AWS"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
