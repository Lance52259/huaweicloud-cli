# ListTerminalsBindingDesktopsConfig

Queries the configuration of the switch for binding a terminal to a desktop.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/terminals/binding-desktops/config`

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
hcloud Workspace ListTerminalsBindingDesktopsConfig --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tc_bind_switch
    string    Binding switch. The value can only be **on** or **off**.
  tc_auto_bind_switch
    string    Automatic binding switch. The value can only be **on** or **off**.
  tc_auto_bind_max
    integer    Maximum number of bindings. The default value is **1**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tc_bind_switch": "ON"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
