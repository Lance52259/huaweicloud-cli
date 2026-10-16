# AddOu

Creates an OU.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/ous`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain
    required    string    body    Domain name.
  --ou_name
    required    string    body    OU name.
  --description
    optional    string    body    Description.
```

## Examples

```bash
hcloud Workspace AddOu --cli-profile=profileName --project_id=value --domain=value --ou_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of the OU to be created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "2c90833f7f435594017f446a684b0017"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
