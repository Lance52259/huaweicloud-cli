# ShowRepositoryStatistics

This API is used to query the code submission record statistics of a repository based on the repository short ID.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `POST /v1/repositories/{{repository_id}}/statistics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_id
    required    integer    path    Primary key ID of a warehouse.
  --branch_name
    required    string    body    Repository Branch Name
```

## Examples

```bash
hcloud CodeArtsRepo ShowRepositoryStatistics/v3 --cli-profile=profileName --repository_id=1 --branch_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.can_statistics
    boolean    Indicates whether the warehouse can collect statistics.
  result.join_id
    string    Specifies the ID of the sidekiq task.
  result.message
    string    Information returned after warehouse statistics collection is started.
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "can_statistics": false,
    "join_id": "2a48a9fd140dd4efabcc6e07",
    "message": "operation success"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
