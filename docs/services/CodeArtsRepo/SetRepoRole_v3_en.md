# SetRepoRole

Set the warehouse operation permission for warehouse members,

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `PUT /v1/repositories/{{repository_uuid}}/members/{{member_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --member_id
    required    string    path    User ID.
  --repository_uuid
    required    string    path    Repository UUID, which is returned by the CreateRepository API.
  --role
    required    integer    body    Member permission of a warehouse. The options are as follows: 20 -> read-only member 30 -> common member, 40 -> administrator
```

## Examples

```bash
hcloud CodeArtsRepo SetRepoRole/v3 --cli-profile=profileName --member_id=value --repository_uuid=value --role=1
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
    object    -
  status
    string    Response Status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {},
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
