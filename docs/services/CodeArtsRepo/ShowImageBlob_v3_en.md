# ShowImageBlob

Obtains image files of a specific branch in a repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v1/repositories/{{repository_uuid}}/branch/{{branch_name}}/image`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --branch_name
    required    string    path    Branch name.
  --repository_uuid
    required    string    path    Specifies the repository ID.
  --path
    required    string    query    Image Path
```

## Examples

```bash
hcloud CodeArtsRepo ShowImageBlob/v3 --cli-profile=profileName --branch_name=value --repository_uuid=value --path=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
