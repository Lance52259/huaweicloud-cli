# ShowV2ComputesMetrics

Show Storage Metrics CPU, MEM, NPU, GPU data. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/computes/metrics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --compute_ids
    required    string    query    **Parameter Description**: Resource pool IDs, multiple separated by commas.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: 1-1110 English characters.
  --end_time
    required    integer    query    **Parameter Description**: End time.
    **Constraints**: N/A.
    **Value Range**: Timestamp, in seconds.
    **Default Value**: N/A.
  --metric_name
    required    string    query    **Parameter Description**: Metric name.
    **Constraints**: N/A.
    **Value Range**: 
      - CPU: Resource pool CPU usage rate.
      - MEM: Resource pool memory usage rate.
      - NPU: Resource pool NPU usage rate.
      - GPU: Resource pool GPU usage rate.
    **Default Value**: N/A.
  --start_time
    required    integer    query    **Parameter Description**: Start time.
    **Constraints**: N/A.
    **Value Range**: Timestamp, in seconds.
    **Default Value**: N/A.
  --step
    required    integer    query    **Parameter Description**: Query time step.
    **Constraints**: N/A.
    **Value Range**: In seconds.
      - 60: One point per minute.
      - 3600: One point per hour.
      - 86400: One point per day.
    **Default Value**: 60。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ShowV2ComputesMetrics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ShowV2ComputesMetrics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "compute_ids": "value",
    "end_time": 1,
    "metric_name": "value",
    "start_time": 1,
    "step": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ShowV2ComputesMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
