# ShowHealthCompareJobList

This API is used to query the health comparison list.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/health-compare-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --limit
    optional    integer    query    Number of items displayed on each page. The default value is 10. The value ranges from 1 to 1000.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be no less than 0. Default value: **0**.
  --status
    optional    string    query    Status. If this parameter is not specified, all statuses are queried.
    - **WAITING_FOR_RUNNING**: The task is waiting to be started.
    - **RUNNING**: The task is being executed.
    - **SUCCESSFUL**: The task is complete.
    - **FAILED**: The task fails.
    - **CANCELLED**: The task is canceled.
    - **TIMEOUT_INTERRUPT**: The task timed out.
    - **FULL_DOING**: The full verification is in progress.
    - **INCRE_DOING**: The incremental verification in progress.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ShowHealthCompareJobList/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowHealthCompareJobList/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ShowHealthCompareJobList/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  compare_jobs.[N].id
    string    ID of a comparison task.
  compare_jobs.[N].type
    string    Comparison type.
    - object_comparison: Object comparison.
    - lines: Row comparison.
    - account: Account-level comparison.
  compare_jobs.[N].status
    string    Status.
    - **WAITING_FOR_RUNNING**: The task is waiting to be started.
    - **RUNNING**: The task is being executed.
    - **SUCCESSFUL**: The task is complete.
    - **FAILED**: The task fails.
    - **CANCELLED**: The task is canceled.
    - **TIMEOUT_INTERRUPT**: The task timed out.
    - **FULL_DOING**: The full verification is in progress.
    - **INCRE_DOING**: The incremental verification in progress.
  compare_jobs.[N].start_time
    string    Start time for a comparison task (UTC time).
  compare_jobs.[N].end_time
    string    End time for a comparison task (UTC time).
  compare_jobs.[N].compute_type
    string    Compute resources of a comparison task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "compare_jobs": [
    {
      "compute_type": "drs",
      "end_time": "2024-04-09T13:00:07Z",
      "id": "aac1024c-1b51-4fae-ae12-6ff69775d80b",
      "start_time": "2024-04-09T13:00:01Z",
      "status": "SUCCESSFUL",
      "type": "lines,account,object_comparison"
    }
  ],
  "count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
