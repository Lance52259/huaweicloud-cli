# ShowWorkspaceLock

Queries whether Huawei Cloud Workspace is locked.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/lock-status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud Workspace ShowWorkspaceLock --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_lock
    integer    Whether Huawei Cloud Workspace is locked. The value 0 indicates unlocked and the value 1 indicates locked.
  lock_time
    string    Time when Huawei Cloud Workspace is locked. The format is yyyy-MM-dd HH:mm:ss. The time zone is UTC.
  lock_reason
    string    Cause for locking Huawei Cloud Workspace.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_lock": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
