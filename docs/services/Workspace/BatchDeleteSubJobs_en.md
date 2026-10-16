# BatchDeleteSubJobs

Deletes a subtask. Any tasks of the **changeAccessVpc**, **cancelWorkspace**, or **applyWorkspace** type cannot be deleted.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspace-sub-jobs/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --delete_by_status
    optional    string    body    You can delete a task only when the task is in the **SUCCESS** or **FAILED** status. Either **job_ids** or **delete_by_status** must be specified.
  --job_ids.[N]
    optional    array<string>    body    Sub-task IDs (not task IDs). Only tasks in the **SUCCESS** or **FAILED** state can be deleted. Either **job_ids** or **delete_by_status** must be specified.
```

## Examples

1. Run `hcloud Workspace BatchDeleteSubJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchDeleteSubJobs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "delete_by_status": "value",
    "job_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchDeleteSubJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
