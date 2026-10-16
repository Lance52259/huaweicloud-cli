# DeleteEnvironment

Deleting an Environment from an Application.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `DELETE /v1/applications/{{application_id}}/environments/{{environment_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --application_id
    required    string    path    Application ID
  --environment_id
    required    string    path    Environment ID
```

## Examples

```bash
hcloud CodeArtsDeploy DeleteEnvironment --cli-profile=profileName --application_id=value --environment_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  id
    string    Environment ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "140ca97e701d4c4c93c5932d5bdb32ec",
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
