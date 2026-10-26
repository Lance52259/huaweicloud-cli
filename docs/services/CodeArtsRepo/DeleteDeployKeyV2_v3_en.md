# DeleteDeployKeyV2

Deleting a Repository Deployment Key

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `DELETE /v2/repositories/{{repository_id}}/deploy-keys/{{key_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --key_id
    required    integer    path    Deployment Key ID
  --repository_id
    required    integer    path    Warehouse Primary Key ID
```

## Examples

```bash
hcloud CodeArtsRepo DeleteDeployKeyV2/v3 --cli-profile=profileName --key_id=1 --repository_id=1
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
