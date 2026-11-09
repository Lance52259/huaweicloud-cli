# ShowDdsSlowLogTrend

get DDS slow log trend

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slow-log/get-slow-log-trend-dds`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --end_time
    required    integer    body    End time
  --start_time
    required    integer    body    Start time
  --node_ids.[N]
    optional    array<string>    body    node ID list
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowDdsSlowLogTrend --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowDdsSlowLogTrend --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": 1641081599000,
    "node_ids": [
      {}
    ],
    "start_time": 1640995200000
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
hcloud DAS ShowDdsSlowLogTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  points.[N].node_id
    string    node ID, unique identifier for instance node
  points.[N].node_name
    string    node name
  points.[N].trend_data.[N].timestamp
    integer    millisecond timestamp
  points.[N].trend_data.[N].slow_log_count
    integer    slow SQL count
  interval
    integer    time interval
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
