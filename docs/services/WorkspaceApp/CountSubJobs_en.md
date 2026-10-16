# CountSubJobs

Queries the number of asynchronous subtasks.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-server-sub-jobs/actions/count`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    optional    string    query    Job ID.
  --job_type
    optional    string    query    Task type. If there are multiple task types, separate them with commas (,).
    - **CREATE_SERVER**: creating a server
    - **CREATE_SERVER_IMAGE**: creating an image
    - **DELETE_SERVER**: deleting a server
    - **UPGRADE_ACCESS_AGENT**: upgrading the access agent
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
hcloud WorkspaceApp CountSubJobs --cli-profile=profileName --project_id=value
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
