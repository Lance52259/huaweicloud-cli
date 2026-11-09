# ExportAppUserAccessData

Creates a task of exporting access statistics of Application Streaming. Only data of the last 30 days can be exported. After the task is created, call the ListExportTasks API to query the task status by task ID and call the DownloadExportFile API to download the exported file.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/statistics/metrics/app-user-access/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    required    string    body    Query end time (UTC), for example, 2022-05-11T11:45:42Z.
  --start_time
    required    string    body    Query start time (UTC), for example, 2022-05-11T11:45:42Z.
  --sort_field
    optional    string    body    Sorting by metric.
    **access_failed_count**: by the number of access failures
    **last_access_failed_time**: by the latest access failure time
  --sort_type
    optional    string    body    Direction of sorting by metric. This parameter must be used together with **sort_field**.
    **DESC**: Returns data in descending order.
    **ASC**: Returns data in ascending order.
  --username
    optional    string    body    Username (fuzzy match).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ExportAppUserAccessData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportAppUserAccessData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "2022-05-11T11:45:42Z",
    "sort_field": "access_failed_count",
    "sort_type": "DESC",
    "start_time": "2022-05-11T11:45:42Z",
    "username": "xxx"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ExportAppUserAccessData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Export task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
