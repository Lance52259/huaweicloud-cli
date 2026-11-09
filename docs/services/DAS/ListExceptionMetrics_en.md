# ListExceptionMetrics

Exception Analyze Query Metrics New

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/metrics/{{instance_id}}/exception-analyze/query-metrics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListExceptionMetrics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListExceptionMetrics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "aggregation_mode": "AVG",
    "end_time": 1764125285765,
    "engine_type": "mysql",
    "interval": "TIME_1S",
    "metric_names": [
      {}
    ],
    "node_id": "cdcf7dc01d554062abaff5f735506b9dno07",
    "start_time": 1764121685765
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListExceptionMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
