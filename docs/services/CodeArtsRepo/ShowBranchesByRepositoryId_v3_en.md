# ShowBranchesByRepositoryId

This API is used to obtain the branch list of a specified repository based on the repository ID.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v1/repositories/{{repository_id}}/branches`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_id
    required    string    path    Primary key ID of a warehouse.
```

## Examples

```bash
hcloud CodeArtsRepo ShowBranchesByRepositoryId/v3 --cli-profile=profileName --repository_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.branches.[N].is_protected
    boolean    Whether to enable the branch protection function
  result.branches.[N].name
    string    Branch Name
  result.total
    integer    Total number of branches in a specified repository.
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "branches": [
      {
        "is_protected": false,
        "name": "master"
      }
    ],
    "total": 1
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
