# ShowServerGroupState

Queries the server status of a specified server group.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-server-groups/{{server_group_id}}/state`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_group_id
    required    string    path    Unique ID of a server group.
```

## Examples

```bash
hcloud WorkspaceApp ShowServerGroupState --cli-profile=profileName --project_id=value --server_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  aps_status.{*}
    integer    For details about the number of servers in the corresponding status, see **ServerStatus**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "aps_status": "{\"UNREGISTER\":1}"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
