# ShowGrowthRate

Queries period-on-period metrics.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/statistics/growth-rate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --metric_name
    required    string    query    Metric name.
  --dim
    optional    string    query    Metric dimension. A maximum of three dimensions are supported, and the dimensions are numbered from 0 in dim.{i}=*key*,*value* format. *key* cannot exceed 32 characters and *value* cannot exceed 256 characters. Single-dimension: dim.0=instance_id,6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d. Multi-dimension: dim.0=key,value&dim.1=key,value.
  --grow_period
    optional    string    query    Chain comparison period. The value can be **DAY** (daily) or **MONTH** (monthly).
```

## Examples

```bash
hcloud Workspace ShowGrowthRate --cli-profile=profileName --project_id=value --metric_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  growth_rate
    number    Period-on-period ratio.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "growth_rate": 0.1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
