# ListAssetEditTask

This API is used to query an editing task.

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1/{{project_id}}/asset/editing/tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --limit
    optional    integer    query    The number of records on one page. The default value is **10** and the maximum value is **100**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --task_id
    optional    string    query    Editing task ID.
```

## Examples

1. Run `hcloud VOD ListAssetEditTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ListAssetEditTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "task_id": "value"
  }
}
```

```bash
hcloud VOD ListAssetEditTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of tasks.
  tasks.[N].task_id
    string    Editing task ID.
  tasks.[N].asset_id
    string    Output media asset ID.
  tasks.[N].status
    string    Task status.
    - **WAITING**
    - **PROCESSING**
    - **SUCCEED**
    - **FAILED**
    - **CANCEL**
  tasks.[N].progress
    integer    Progress. The value ranges from 0 to 100.
  tasks.[N].create_time
    string    Task creation time. The value is a UTC time in RFC3339 format, for example, 2020-09-01T18:50:20Z.
  tasks.[N].end_time
    string    Task end time. The value is a UTC time in RFC3339 format, for example, 2020-09-01T18:50:20Z. This parameter is available only when the task ends.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "asset_id": "string",
      "create_time": "string",
      "end_time": "string",
      "progress": 0,
      "status": "string",
      "task_id": "string"
    }
  ],
  "total": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
