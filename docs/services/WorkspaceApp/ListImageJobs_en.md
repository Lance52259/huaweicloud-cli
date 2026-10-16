# ListImageJobs

Queries the execution status of asynchronous tasks of a tenant.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/image-server-jobs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_type
    required    string    query    Task type.
    * **CREATE_SERVER**: creating an image instance
    * **CREATE_SERVER_IMAGE**: creating an image
    * **DELETE_SERVER**: deleting an image instance
  --limit
    optional    integer    query    Number of records to be queried. The value ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --status
    optional    string    query    Job status
    * `WAITING` - Waiting
    * `RUNNING` - Running
    * `SUCCESS` - completed
    * `FAILED`: failure.
```

## Examples

1. Run `hcloud WorkspaceApp ListImageJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListImageJobs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "job_type": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListImageJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].id
    string    Job ID.
  items.[N].job_type
    string    Task type.
    * **CREATE_SERVER**: creating an image instance
    * **CREATE_SERVER_IMAGE**: creating an image
    * **DELETE_SERVER**: deleting an image instance
  items.[N].begin_time
    string    Task creation time.
  items.[N].end_time
    string    Job end time.
  items.[N].status
    string    Task status.
    **WAITING**: waiting for execution
    **RUNNING**: running
    **SUCCESS**: completed
    **FAILED**: failed
  items.[N].sub_jobs_total
    integer    Total number of subtasks.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "begin_time": "2022-03-07T10:40:43.858Z",
      "end_time": "2022-03-07T10:40:43.858Z",
      "id": "1",
      "job_type": "createServer",
      "status": "WAITING",
      "sub_jobs_total": 10
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
