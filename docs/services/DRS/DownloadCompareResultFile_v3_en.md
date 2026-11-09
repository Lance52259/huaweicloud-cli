# DownloadCompareResultFile

This API is used to download the comparison result file.

- Service: DRS (DRS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/jobs/{{job_id}}/compare/result/file`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Region
    optional    string    header    Region ID, for example, cn-north-4.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --compare_job_id
    optional    string    query    ID of a comparison task. This parameter is mandatory in value comparison, sampling comparison, and row comparison scenarios.
  --compare_type
    optional    string    query    Type of a comparison task.
    - contents: Value comparison.
    - lines: Row comparison.
    - random: Sampling comparison.
    - objects_comparison: Object comparison.
    - repair_data: Data repair.
  --compare_type
    required    string    body    Type of a comparison task.
    - contents: Value comparison.
    - lines: Row comparison.
    - random: Sampling comparison.
    - objects_comparison: Object comparison.
    - repair_data: Data repair.
  --compare_job_id
    optional    string    body    ID of a comparison task. This parameter is mandatory in value comparison, sampling comparison, and row comparison scenarios.
  --time_zone
    optional    string    body    Time zone, for example, GMT+08:00. This parameter is used to generate the current time identifier and is added to a file name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS DownloadCompareResultFile/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS DownloadCompareResultFile/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "compare_job_id": "string",
    "compare_type": "string",
    "time_zone": "string"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "compare_job_id": "value",
    "compare_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS DownloadCompareResultFile/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
        -
```

## Output Examples

### Successful response example (HTTP 200)

```json
""
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Task not found. Check the task ID."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
