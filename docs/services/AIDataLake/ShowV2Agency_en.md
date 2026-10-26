# ShowV2Agency

Query authorization to AI DataLake service agency. Users call this API to query the agency authorized to AI DataLake, and the specific permission content in the agency. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/agencies/{{agency_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --agency_name
    required    string    path    **Parameter Description**: Agency name.
    **Constraints**: Fixed value ai_datalake_admin_trust。
    **Value Range**: N/A.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake ShowV2Agency --cli-profile=profileName --agency_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
