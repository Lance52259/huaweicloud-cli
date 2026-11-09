# CheckCanAuthUsersOfApp

This API is used to query candidate members of an application. Members in the abnormal state are filtered out.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/apps/{{app_id}}/candidates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    path    Application ID.
  --instance_id
    required    string    path    Instance ID.
  --filter
    optional    string    query    Filter criteria.
     - If this parameter is not specified, all candidate members including the existing application members are returned.
     - If this parameter is set to **members**, the existing application members are filtered out. This parameter is used when you want to add members in incremental mode.
```

## Examples

```bash
hcloud ROMA CheckCanAuthUsersOfApp --cli-profile=profileName --project_id=value --app_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  users.[N].id
    string    User ID.
  users.[N].name
    string    Username.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "076d742f028025191fe9c0109200f5c8",
  "name": "fdi-dm",
  "users": [
    {
      "id": "06d9106f3b000f241f83c010d6b78c81",
      "name": "chenjunjie 00296820"
    }
  ]
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
