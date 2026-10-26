# ListExportTasks

Lists export tasks.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/export-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file_name
    optional    string    query    File name.
  --is_download
    optional    boolean    query    Whether the file has been downloaded. The value can be **true** or **false** (default).
  --limit
    optional    integer    query    Page size. The value ranges from 1 to 100. The default value is **20**.
  --offset
    optional    integer    query    Paging offset. The default value is **0**.
  --sort_field
    optional    string    query    Sorting field, which must be used together with **sort_type**.
    - **create_time**: creation time
  --sort_type
    optional    string    query    Sorting type. The default value is ascending. This parameter must be used together with sort_field.
    - ASC ascending order.
    - DESC: descending order.
  --status
    optional    string    query    Export task status. The value can be **CREATING**, **SUCCESS**, **FAIL**, or **EXPIRED**.
  --task_id
    optional    string    query    Task ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListExportTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListExportTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "file_name": "value",
    "is_download": true,
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value",
    "status": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListExportTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  export_tasks.[N].task_id
    string    ID of the export task.
  export_tasks.[N].file_name
    string    Name of the exported file.
  export_tasks.[N].status
    string    Export task status. The value can be **CREATING**, **SUCCESS**, **FAIL**, or **EXPIRED**.
  export_tasks.[N].fail_reason
    string    Task failure cause.
  export_tasks.[N].error_code
    string    Error code of a task failure.
  export_tasks.[N].create_time
    string    UTC time when the export task is started. The format is yyyy-MM-dd'T'HH:mm:ss.SSSZ.
  export_tasks.[N].end_time
    string    UTC time when the export task is ended. The format is yyyy-MM-dd'T'HH:mm:ss.SSSZ.
  export_tasks.[N].is_download
    boolean    Whether the file is downloaded.
  count
    integer    Total number of export tasks.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "export_tasks": [
    {
      "create_time": "2022-03-28'T'00:00:00.000Z",
      "end_time": "2022-03-28'T'00:00:00.000Z",
      "error_code": "string",
      "fail_reason": "string",
      "file_name": "string",
      "is_download": true,
      "status": "CREATING",
      "task_id": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
