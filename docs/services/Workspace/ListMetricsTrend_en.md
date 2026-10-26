# ListMetricsTrend

Queries metric trends.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/statistics/metrics/trend`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListMetricsTrend --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListMetricsTrend --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListMetricsTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
