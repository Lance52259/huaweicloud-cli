# ShowProjectPermission

Obtaining User Permissions

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/domain/user-permission`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    query    CodeArts project ID, a combination of 32 digits and lowercase letters.
```

## Examples

```bash
hcloud CodeArtsBuild ShowProjectPermission --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.project_id
    string    Project ID.
  result.create_permission
    boolean    Whether the user has the creation permission.
  result.modify_permission
    boolean    Whether the user has the modification permission.
  result.group_permission
    boolean    Whether the user has the grouping permission.
  result.delete_permission
    boolean    Whether the user have the permission to delete.
  result.view_permission
    boolean    Whether the user have the viewing permission.
  result.execute_permission
    boolean    Whether the user has the execution permission.
  result.copy_permission
    boolean    Whether the user have cloning permission.
  result.forbidden_permission
    boolean    Whether the user have the permission to disable it.
  result.manager_permission
    boolean    Whether the user have management permissions.
  result.role_id
    string    Role ID.
  result.role_name
    string    Role name.
  result.role_ids.[N]
    array<string>    A collection of role codes.
  result.role_names.[N]
    array<string>    A collection of character names.
  error
    string    Returned error message.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "copy_permission": true,
    "create_permission": true,
    "delete_permission": true,
    "execute_permission": true,
    "forbidden_permission": true,
    "group_permission": true,
    "manager_permission": true,
    "modify_permission": true,
    "project_id": "6ecbc5bac7c8442fb3d2563d53c13582",
    "role_id": 4,
    "role_ids": [
      4
    ],
    "role_name": "te_admin",
    "role_names": [
      "te_admin"
    ],
    "view_permission": true
  },
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
