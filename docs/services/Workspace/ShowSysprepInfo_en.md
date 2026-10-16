# ShowSysprepInfo

Queries the Sysprep version.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/{{desktop_id}}/sysprep`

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
hcloud Workspace ShowSysprepInfo --cli-profile=profileName --project_id=value --desktop_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  sysprep_version
    string    Sysprep version.
  support_create_image
    boolean    Whether images can be created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "support_create_image": true,
  "sysprep_version": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
