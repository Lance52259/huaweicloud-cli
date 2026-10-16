# CopyApplication

This API is used to clone an application.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `POST /v1/applications/{{app_id}}/duplicate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --app_id
    required    string    path    Application ID
```

## Examples

```bash
hcloud CodeArtsDeploy CopyApplication --cli-profile=profileName --app_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.id
    string    Application ID
  result.name
    string    Application name
  result.region
    string    Region information
  result.is_disable
    boolean    Whether the application is disabled
  status
    string    Request success or failure status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "id": "a21d1951433c47a9b72cb72933d27df8",
    "is_disable": false,
    "name": "Test_Copy_92131",
    "region": "cn-north-7"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
