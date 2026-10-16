# ListExceptionMetrics

Exception Analyze Query Metrics New

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/metrics/{{instance_id}}/exception-analyze/query-metrics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --aggregation_mode
    required    string    body    aggregation method
  --end_time
    required    integer    body    end time (Unix timestamp, milliseconds)
  --interval
    required    string    body    aggregation granularity
  --metric_names.[N]
    required    array<string>    body    CES metric name list
  --start_time
    required    integer    body    start time (Unix timestamp, milliseconds)
  --engine_type
    optional    string    body    database engine type
  --node_id
    optional    string    body    Node ID
```

## Examples

1. Run `hcloud DAS ListExceptionMetrics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListExceptionMetrics --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "aggregation_mode": "value",
    "end_time": 1,
    "engine_type": "value",
    "interval": "value",
    "metric_names": [
      {}
    ],
    "node_id": "value",
    "start_time": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ListExceptionMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  metrics.[N].instance_id
    string    Instance ID
  metrics.[N].name
    string    metric name
  metrics.[N].series.[N]
    array<number>    metric value list
  metrics.[N].timestamps.[N]
    array<integer>    timestamp list
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metrics": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
