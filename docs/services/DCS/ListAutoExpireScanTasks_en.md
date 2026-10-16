# ListAutoExpireScanTasks

This API is used to query the list of expired key scan tasks.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/scan-expire-keys-tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Number of records displayed per page.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --status
    optional    string    query    Status of the expired key scan task.
```

## Examples

1. Run `hcloud DCS ListAutoExpireScanTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS ListAutoExpireScanTasks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud DCS ListAutoExpireScanTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    Instance ID.
  count
    integer    Total number of records.
  records.[N].id
    string    Task execution record ID. (This ID corresponds to the task ID in the parameter for querying big key or hot key analysis details.)
  records.[N].status
    string    Analysis task status.
  records.[N].scan_type
    string    Analysis mode.
  records.[N].created_at
    string    Time when an analysis task is created. The format is "2020-06-15T02:21:18.669Z".
  records.[N].started_at
    string    Time when an analysis task started. The format is "2020-06-15T02:21:18.669Z".
  records.[N].finished_at
    string    Time when an analysis task ended. The format is "2020-06-15T02:21:18.669Z".
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "instance_id": "5f9057b5-c330-4ee2-8138-7e69896eeec3",
  "records": [
    {
      "created_at": "2020-06-15T02:21:18.669Z",
      "finished_at": "2020-06-15T02:21:25.588Z",
      "id": "858ee14c-2271-4489-8b82-7bda7459ae3e",
      "scan_type": "manual",
      "started_at": "2020-06-15T02:21:23.534Z",
      "status": "success"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DCS.4818",
  "error_msg": "Do not support auto expire scan."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
