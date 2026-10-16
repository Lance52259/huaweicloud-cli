# ListLoginState

Statistics on the login statuses of tenant desktops.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/statistics/login-state`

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
hcloud Workspace ListLoginState --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  in_use_num
    integer    Number of desktops in use.
  unregistered_num
    integer    Number of unregistered desktops.
  unable_to_connect_num
    integer    Number of unregistered desktops.
  ready_num
    integer    Number of idle desktops.
  disconnected_num
    integer    Number of disconnected desktops.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "disconnected_num": 0,
  "in_use_num": 0,
  "ready_num": 0,
  "unable_to_connect_num": 0,
  "unregistered_num": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
