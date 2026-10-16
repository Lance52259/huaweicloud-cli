# UpdateTerminalsBindingDesktopsConfig

Configures the switch for binding a terminal to a desktop.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/terminals/binding-desktops/config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --tc_bind_switch
    required    string    body    Binding switch. The value can only be **on** or **off**.
  --tc_auto_bind_max
    optional    integer    body    Maximum number of bindings. The default value is **1**.
  --tc_auto_bind_switch
    optional    string    body    Automatic binding switch. The value can only be **on** or **off**.
```

## Examples

```bash
hcloud Workspace UpdateTerminalsBindingDesktopsConfig --cli-profile=profileName --project_id=value --tc_bind_switch=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
