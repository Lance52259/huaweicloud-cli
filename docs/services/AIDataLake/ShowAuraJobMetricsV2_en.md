# ShowAuraJobMetricsV2

Query AuraJob monitoring metrics.
Mainly used in querying all Aura Job monitoring metrics scenarios; enter workspace_ID and run_id,parameters include start_time (optional), end_time (optional), step; outputs monitoring data for the corresponding time range.
This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/jobs/runs/{{run_id}}/metrics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --run_id
    required    string    path    **Parameter Description**: Job running ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-64 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --step
    required    integer    query    **Parameter Description**: Query time step.
    **Constraints**: N/A.
    **Value Range**: Unit: seconds.
      - 60: One point per minute.
      - 3600: One point per hour.
      - 86400: One point per day.
    **Default Value**: 60。
  --end_time
    optional    integer    query    **Parameter Description**: Statement record list query end time, this time is statement creation time, timestamp, unit: seconds.
    **Constraints**: N/A.
    **Value Range**: 1~2147483647。
    **Default Value**: N/A.
  --start_time
    optional    integer    query    **Parameter Description**:  Statement record list query start time, this time is statement creation time, timestamp, unit: seconds.
    **Constraints**: N/A.
    **Value Range**: 1~2147483647。
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ShowAuraJobMetricsV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ShowAuraJobMetricsV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "run_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "end_time": 1,
    "start_time": 1,
    "step": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ShowAuraJobMetricsV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
