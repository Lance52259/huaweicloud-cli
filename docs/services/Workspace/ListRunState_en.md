# ListRunState

Statistics on the running statuses of tenant desktops.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/statistics/run-state`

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
hcloud Workspace ListRunState --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  stop_num
    integer    Number of stopped desktops.
  active_num
    integer    Number of running desktops.
  error_num
    integer    Number of faulty desktops.
  hibernated_num
    integer    Number of hibernated desktops.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "active_num": 5,
  "error_num": 0,
  "hibernated_num": 0,
  "stop_num": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
