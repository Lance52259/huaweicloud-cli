# ShowRemoteConsoleAddress

Obtains the address for remotely logging in to the console.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/{{desktop_id}}/remote-consoles`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_id
    required    string    path    Desktop ID.
```

## Examples

```bash
hcloud Workspace ShowRemoteConsoleAddress --cli-profile=profileName --project_id=value --desktop_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  type
    string    Login type.
  url
    string    Obtains the URL for remote login to the console.
  protocol
    string    Login protocol.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "type": "novnc",
  "url": "https://console.xxx.huawei.com/vnc/xxx/vnc_auto.html?token=803xxxx-704b-4xxx-bbb8-82907cxxx77\u0026lang=EN"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
