# CountImageSubJobs

Queries the number of asynchronous subtasks. If **job_type** is not specified,
the total number of subtasks whose **JobType** is **CREATE_SERVER|CREATE_SERVER_IMAGE|DELETE_SERVER** is queried.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/image-server-sub-jobs/actions/count`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    optional    string    query    Task ID.
  --job_type
    optional    string    query    Task type. If there are multiple task types, separate them with commas (,).
  --status
    optional    string    query    Job status. Options:
    **WAITING**
    **RUNNING**
    **SUCCESS**
    **FAILED**
    **ABNORMAL**
    **ROLLBACK**
    **ABORTING**: cancel.
```

## Examples

```bash
hcloud WorkspaceApp CountImageSubJobs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
