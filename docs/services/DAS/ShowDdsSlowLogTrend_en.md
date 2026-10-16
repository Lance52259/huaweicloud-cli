# ShowDdsSlowLogTrend

get DDS slow log trend

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slow-log/get-slow-log-trend-dds`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DAS ShowDdsSlowLogTrend --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowDdsSlowLogTrend --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "end_time": 1,
    "node_ids": [
      {}
    ],
    "start_time": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ShowDdsSlowLogTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
