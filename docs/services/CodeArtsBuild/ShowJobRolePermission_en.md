# ShowJobRolePermission

Obtaining the Roles and Permissions Matrix of a Build Task

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/job/permission/role`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --job_id
    required    string    query    Build task ID.
    It is a 32-character string that includes digits and letters. It can be found at the end of the browser URL when the build task is edited.
```

## Examples

```bash
hcloud CodeArtsBuild ShowJobRolePermission --cli-profile=profileName --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].id
    integer    ID in the database.
  result.[N].role_id
    integer    Role ID.
  result.[N].role_name
    string    Role name.
  result.[N].job_id
    string    Task ID.
  result.[N].is_modify
    boolean    Whether granted the permission for task modification.
  result.[N].is_delete
    boolean    Whether granted the permission for task deletion.
  result.[N].is_view
    boolean    Whether granted the permission for task viewing.
  result.[N].is_execute
    boolean    Whether granted the permission for task running.
  result.[N].is_copy
    boolean    Whether granted the permission for task cloning.
  result.[N].is_forbidden
    boolean    Whether granted the permission for task disabling.
  result.[N].is_manager
    boolean    Whether granted the permission for task management.
  result.[N].create_time
    string    Task creation time.
  result.[N].last_update_time
    string    Time of the last modification to the task.
  result.[N].count
    integer    Times.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "count": 0,
      "create_time": "Jun 5, 2024 4:00:58 PM",
      "id": 542477536,
      "is_copy": true,
      "is_delete": true,
      "is_execute": true,
      "is_forbidden": true,
      "is_manager": true,
      "is_modify": true,
      "is_view": true,
      "job_id": "4bfc5e0fb6ac4bd5b603686c38c4e482",
      "last_update_time": "Jun 5, 2024 4:00:58 PM",
      "role_id": -1,
      "role_name": "project_admin"
    }
  ],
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
