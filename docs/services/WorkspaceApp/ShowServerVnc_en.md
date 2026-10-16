# ShowServerVnc

Obtains a VNC remote login address.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-servers/{{server_id}}/actions/vnc`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Unique ID of a server.
```

## Examples

```bash
hcloud WorkspaceApp ShowServerVnc --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  type
    string    Login type:
    * **novnc**
    * **vnc**
  url
    string    Console address for remote login.
  protocol
    string    Login protocol.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "type": "novnc",
  "url": "https://cn-north-5-conso*******_auto.html?token=58843dfe-4e75-******dc2c42\u0026lang=EN"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
