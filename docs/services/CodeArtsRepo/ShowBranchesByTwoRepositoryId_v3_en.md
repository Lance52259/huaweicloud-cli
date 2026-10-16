# ShowBranchesByTwoRepositoryId

This API is used to query the branch corresponding to a specified repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v2/repositories/{{repository_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repository_id
    required    string    path    Primary key ID of a warehouse.
```

## Examples

```bash
hcloud CodeArtsRepo ShowBranchesByTwoRepositoryId/v3 --cli-profile=profileName --repository_id=value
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
  result.tags.[N].is_double_name
    boolean    Indicates whether the name is the same as that of a branch.
  result.tags.[N].name
    string    Label
  result.total
    integer    Total number of tags in a specified repository.
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "tags": [
      {
        "is_double_name": "false",
        "name": "abctest"
      }
    ],
    "total": 1
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
