# ShowV2StorageMetrics

Show Storage Metrics data. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/storages/metrics`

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
  --[N].end_time
    required    integer    body    **Parameter Description**: End time.
    **Constraints**: N/A.
    **Value Range**: Timestamp, in seconds.
    **Default Value**: N/A.
  --[N].filter
    required    string    body    **Parameter Description**: Data aggregation method. 
    **Constraints**: N/A.
    **Value Range**: 
      - average: Average.
      - variance: Variance.
      - min: Minimum.
      - max: Maximum.
      - sum: Sum.
    **Default Value**: average。
  --[N].metrics.[N]
    required    array<string>    body    **Parameter Description**: Metric data.
    **Constraints**: Contains 1-10 metric data objects.
  --[N].start_time
    required    integer    body    **Parameter Description**: Start time.
    **Constraints**: N/A.
    **Value Range**: Timestamp, in seconds.
    **Default Value**: N/A.
  --[N].step
    required    integer    body    **Parameter Description**: Query time step.
    **Constraints**: N/A.
    **Value Range**: In seconds.
      - 60: One point per minute.
      - 3600: One point per hour.
      - 86400: One point per day.
    **Default Value**: 60。
  --[N].storage_id
    required    string    body    **Parameter Description**: Storage resource ID.
    **Value Range**: Length is 1-64 characters, combination of English letters, numbers and hyphens.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ShowV2StorageMetrics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ShowV2StorageMetrics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": 1,
    "filter": "value",
    "metrics": [
      {}
    ],
    "start_time": 1,
    "step": 1,
    "storage_id": "value"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ShowV2StorageMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
