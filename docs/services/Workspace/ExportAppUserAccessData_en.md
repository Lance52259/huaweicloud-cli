# ExportAppUserAccessData

Creates a task of exporting access statistics of Application Streaming. Only data of the last 30 days can be exported. After the task is created, call the ListExportTasks API to query the task status by task ID and call the DownloadExportFile API to download the exported file.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/statistics/metrics/app-user-access/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Workspace ExportAppUserAccessData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportAppUserAccessData --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "end_time": "value",
    "sort_field": "value",
    "sort_type": "value",
    "start_time": "value",
    "username": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ExportAppUserAccessData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
