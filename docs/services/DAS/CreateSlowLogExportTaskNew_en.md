# CreateSlowLogExportTaskNew

create slow log export task

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slow-log/create-slow-log-export-task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --bucket_name
    required    string    body    OBS bucket name
  --end_time
    required    integer    body    end time (Unix timestamp), unit: milliseconds
  --start_time
    required    integer    body    start time (Unix timestamp), unit: milliseconds
  --client
    optional    string    body    client
  --execute_time_max
    optional    integer    body    maximum execution time (Unix timestamp), unit: milliseconds
  --execute_time_min
    optional    integer    body    minimum execution time (Unix timestamp), unit: milliseconds
  --export_type
    optional    string    body    export type
  --file_path
    optional    string    body    file directory
  --fuzzy_sql
    optional    string    body    fuzzy SQL
  --killed
    optional    string    body    execution status
  --max_avg_execute_time
    optional    number    body    Maximum average execution time
  --min_avg_execute_time
    optional    number    body    minimum average execution time
  --operation
    optional    string    body    operation (can be combined, separated by commas)
  --rows_max_examined
    optional    integer    body    maximum scanned row count
  --rows_min_examined
    optional    integer    body    minimum scanned row count
  --sort_asc
    optional    boolean    body    sorting order (true: ascending, false: descending)
  --sort_field
    optional    string    body    Sort field
  --time_zone
    optional    string    body    timezone
  --user
    optional    string    body    user
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS CreateSlowLogExportTaskNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateSlowLogExportTaskNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bucket_name": "my-bucket",
    "client": "192.168.1.1",
    "end_time": 1641081599000,
    "execute_time_max": 5000,
    "execute_time_min": 1000,
    "export_type": "slowsqldetails",
    "file_path": "/slow-logs",
    "fuzzy_sql": "SELECT * FROM users WHERE",
    "killed": "completed",
    "max_avg_execute_time": 1000.5,
    "min_avg_execute_time": 100.5,
    "operation": "SELECT,UPDATE",
    "rows_max_examined": 10000,
    "rows_min_examined": 100,
    "sort_asc": false,
    "sort_field": "execute_time",
    "start_time": 1640995200000,
    "time_zone": "Asia/Shanghai",
    "user": "root"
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
hcloud DAS CreateSlowLogExportTaskNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    integer    Task ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": 3397
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
