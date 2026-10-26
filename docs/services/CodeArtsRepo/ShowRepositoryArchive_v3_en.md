# ShowRepositoryArchive

Download the repository in the specified format.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v2/repositories/{{repository_uuid}}/archive`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_uuid
    required    string    path    UUID of the repository.
  --format
    required    string    query    Format of the Downloaded Package
  --sha
    required    string    query    Branch Name
```

## Examples

```bash
hcloud CodeArtsRepo ShowRepositoryArchive/v3 --cli-profile=profileName --repository_uuid=value --format=value --sha=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
