# ListMetricsTrend

Queries metric trends.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/statistics/metrics/trend`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    required    string    query    End time.
  --metric_names
    required    array<string>    query    Metric name list.
  --start_time
    required    string    query    Start time.
  --dim
    optional    string    query    Metric dimension. A maximum of three dimensions are supported, and the dimensions are numbered from 0 in dim.{i}=*key*,*value* format. *key* cannot exceed 32 characters and *value* cannot exceed 256 characters. Single-dimension: dim.0=instance_id,6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d. Multi-dimension: dim.0=key,value&dim.1=key,value.
  --period
    optional    string    query    Data period. The value can be **MIN** (per minute), **5MIN** (per 5 minutes), **DAY** (daily), or **HOUR** (hourly).
```

## Examples

1. Run `hcloud Workspace ListMetricsTrend --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListMetricsTrend --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dim": "value",
    "end_time": "value",
    "metric_names": [
      "value1"
    ],
    "period": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud Workspace ListMetricsTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].time
    string    Time.
  [N].metrics.[N].metric_name
    string    Metric name.
  [N].metrics.[N].metric_value
    number    Metric value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "metrics": [
      {
        "metric_name": "desktop_state",
        "metric_value": 10
      }
    ],
    "time": "string"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
