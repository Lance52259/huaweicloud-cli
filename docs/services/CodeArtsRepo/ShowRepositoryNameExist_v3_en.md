# ShowRepositoryNameExist

Generally, this interface is called when a repository is created. The project UUID and repository name are transferred to determine whether the repository name is duplicate. The repository exists. result:false: The repository does not exist. result:true: The repository does not exist.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v1/projects/{{project_uuid}}/repositories/validation/{{repository_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_uuid
    required    string    path    Project UUID.
  --repository_name
    required    string    path    Repository name
```

## Examples

```bash
hcloud CodeArtsRepo ShowRepositoryNameExist/v3 --cli-profile=profileName --project_uuid=value --repository_name=value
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
    boolean    Result
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": true,
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
