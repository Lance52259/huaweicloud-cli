# ShowServerRemoteConsole

This API is used to obtain the address for remotely logging in to a BMS.

- Service: BMS (BMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/baremetalservers/{{server_id}}/remote_console`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    -
  --remote_console.protocol
    required    string    body    Specifies the remote login protocol. Set it to serial.
  --remote_console.type
    required    string    body    Specifies the remote login mode. Set it to serial.
```

## Examples

```bash
hcloud BMS ShowServerRemoteConsole --cli-profile=profileName --project_id=value --server_id=value --remote_console.protocol=value --remote_console.type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  remote_console.protocol
    string    Specifies the remote login mode.
  remote_console.type
    string    Specifies the remote login protocol.
  remote_console.url
    string    Specifies the remote login URL.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
