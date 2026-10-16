# ShowProjectJobPermission

This API is used to obtain the roles and permissions matrix of a build task.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/job/permission`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --job_id
    required    string    query    Build task ID.
    It is a 32-character string that includes digits and letters. It can be found at the end of the browser URL when the build task is edited.
  --project_id
    required    string    query    CodeArts project ID, a combination of 32 digits and lowercase letters.
```

## Examples

```bash
hcloud CodeArtsBuild ShowProjectJobPermission --cli-profile=profileName --job_id=value --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.role_id
    integer    Role ID.
  result.job_id
    string    Task ID.
  result.is_modify
    boolean    Whether granted the permission for task modification.
  result.is_delete
    boolean    Whether granted the permission for task deletion.
  result.is_view
    boolean    Whether granted the permission for task viewing.
  result.is_execute
    boolean    Whether granted the permission for task running.
  result.is_copy
    boolean    Whether granted the permission for task cloning.
  result.is_forbidden
    boolean    Whether granted the permission for task disabling.
  result.is_manager
    boolean    Whether granted the permission for task management.
  result.create_time
    string    Task creation time.
  result.last_update_time
    string    Time of the last modification to the task.
  result.count
    integer    Times.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "count": 0,
    "create_time": "2024-09-20T06:38:49.000+00:00",
    "is_copy": true,
    "is_delete": true,
    "is_execute": true,
    "is_forbidden": true,
    "is_manager": true,
    "is_modify": true,
    "is_view": true,
    "job_id": "c798139500d2456d82d95d108f182b5a",
    "last_update_time": "2024-09-20T06:38:49.000+00:00",
    "role_id": -1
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
