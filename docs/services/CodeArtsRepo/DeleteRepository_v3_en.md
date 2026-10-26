# DeleteRepository

Deletes a specified repository based on the 32-bit UUID of the repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `DELETE /v1/repositories/{{repository_uuid}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_uuid
    required    string    path    Repository UUID (returned by the CreateRepository interface), which is used to specify the repository to be deleted.
```

## Examples

```bash
hcloud CodeArtsRepo DeleteRepository/v3 --cli-profile=profileName --repository_uuid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "result": "false",
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
