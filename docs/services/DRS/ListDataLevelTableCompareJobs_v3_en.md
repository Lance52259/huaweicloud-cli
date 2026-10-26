# ListDataLevelTableCompareJobs

This API is used to query data-level table comparison tasks.

- Service: DRS (DRS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/jobs/{{job_id}}/table/compare`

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
    optional    integer    query    Number of records displayed on each page. The maximum value is **1000**.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be no less than 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ListDataLevelTableCompareJobs/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListDataLevelTableCompareJobs/v3 --skeleton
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
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ListDataLevelTableCompareJobs/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  compare_jobs.[N].id
    string    ID of a comparison task.
  compare_jobs.[N].type
    string    Comparison type.
    - lines: Row comparison.
    - contents: Value comparison.
    - random: Sampling comparison. Sampling comparison is supported only for tasks of data synchronization from GaussDB Distributed to GaussDB Distributed, GaussDB Distributed to PostgreSQL, GaussDB Primary/Standby to PostgreSQL.
  compare_jobs.[N].options.{*}
    string    Configuration item for a comparison task. The value is a key-value pair.
    Value comparison supports the following configuration items:
    -	 Comparison method. The key is **contentCompareType**. The value **dynamic** indicates a dynamic comparison, and the value **static** indicates a static comparison.
    -	 LOB comparison policy. The key is **lobCompare**. The value **ignore** indicates LOB data is ignored, and the value **length** indicates that LOB length is compared.
    
    Row comparison supports the following configuration items:
    -	 Comparison policy configuration, which is applicable to many-to-one synchronization. The key is **comparePolicy**. The value **normal** indicates a normal comparison, and the value **manyToOne** indicates a may-to-one comparison.
  compare_jobs.[N].start_time
    string    Start time (UTC), for example, 2020-09-01T18:50:20Z.
  compare_jobs.[N].end_time
    string    End time (UTC), for example, 2020-09-01T18:50:20Z.
  compare_jobs.[N].status
    string    Status of a comparison task.
    - **RUNNING**: The task is running.
    - **WAITING_FOR_RUNNING**: The task is waiting to be started.
    - **SUCCESSFUL**: The task is complete.
    - **FAILED**: The task fails.
    - **CANCELLED**: The task is canceled.
    - **TIMEOUT_INTERRUPT**: Timeout interruption occurs.
    - **FULL_DOING**: The full verification is in progress.
    - **INCRE_DOING**: The incremental verification in progress.
  compare_jobs.[N].export_status
    string    Comparison result export status.
    - INIT: indicates that the comparison result is in the initial status.
    - EXPORTING: indicates that the comparison result is being exported.
    - EXPORT_COMPLETE: indicates that the comparison result is exported.
    - EXPORT_COMMON_FAILED: indicates that the comparison result fails to be exported.
  compare_jobs.[N].report_remain_seconds
    integer    Remaining validity period of the exported comparison result.
  compare_jobs.[N].compare_job_tag.{*}
    string    Tag of a comparison task. This parameter is returned only when a comparison policy is configured.
  compare_jobs.[N].proportion_value
    string    Sampling ratio. Set this parameter when **Comparison Type** is set to **Sampling Comparison**.
  count
    integer    Number of tasks.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "compareJobs": [
    {
      "end_time": "2024-03-14T06:31:14Z",
      "export_status": "INIT",
      "id": "48c6acb4-1473-48fd-8676-df3705758c27",
      "options": {},
      "report_remain_seconds": -1,
      "start_time": "2024-03-14T06:30:14Z",
      "status": "SUCCESSFUL",
      "type": "lines"
    },
    {
      "end_time": "2024-03-14T06:31:14Z",
      "export_status": "INIT",
      "id": "9e01bd96-e627-4538-a545-5f31d1c88e94",
      "options": {},
      "proportion_value": "1",
      "report_remain_seconds": -1,
      "start_time": "2024-03-14T06:30:14Z",
      "status": "SUCCESSFUL",
      "type": "lines"
    }
  ],
  "count": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.M00202",
  "error_msg": "The value of jobId is invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
