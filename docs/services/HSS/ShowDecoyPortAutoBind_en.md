# ShowDecoyPortAutoBind

This API is used to check whether auto-protection is enabled for new servers by default.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/honeypot-port/default-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID. (This field has been deprecated.)
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

```bash
hcloud HSS ShowDecoyPortAutoBind --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  auto_bind
    boolean    Whether automatic binding is enabled.
  windows_policy
    string    Default policy ID
  linux_policy
    string    Default policy ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auto_bind": false,
  "linux_policy": "006ae332-2c4a-429a-b90c-f5f53ec10001",
  "windows_policy": "006ae332-2c4a-429a-b90c-f5f53ec10002"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
