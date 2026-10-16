# ShowRepoId

This interface is used to obtain the short ID of a repository, which is used to obtain the URL of the repository details page.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v1/repositories/repoid`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_name
    required    string    query    Repository group name (Example: git@codehub.alpha.devcloud.inhuawei.com:Demo00228/testword.git Group name: Demo00228)
  --repository_name
    required    string    query    Repository name
```

## Examples

```bash
hcloud CodeArtsRepo ShowRepoId/v3 --cli-profile=profileName --group_name=value --repository_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result
    integer    Result
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": 468485,
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
