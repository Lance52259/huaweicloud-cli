# AssociateRoleToUserOnEnterpriseProject



- Service: IAM (IAM)
- API Version: v3
- Request: `PUT /v3.0/OS-PERMISSION/enterprise-projects/{{enterprise_project_id}}/users/{{user_id}}/roles/{{role_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    required    string    path    Enterprise project ID.
  --role_id
    required    string    path    Permission ID.
  --user_id
    required    string    path    User ID.
```

## Examples

```bash
hcloud IAM AssociateRoleToUserOnEnterpriseProject/v3 --cli-profile=profileName --enterprise_project_id=value --role_id=value --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error": {
    "code": 400,
    "message": "Illegal request",
    "title": "Bad Request"
  }
}
```
### Error response example (HTTP 401)

```json
{
  "error": {
    "code": 401,
    "message": "Authentication failed",
    "title": "Unauthorized"
  }
}
```
### Error response example (HTTP 403)

```json
{
  "error": {
    "code": 403,
    "message": "Forbidden operation",
    "title": "Forbidden"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
