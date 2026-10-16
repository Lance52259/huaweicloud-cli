# ShowDefaultProjectPermission

Obtaining the Default Roles and Permissions Matrix of the Current Project

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/job/project/default-permission`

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
hcloud CodeArtsBuild ShowDefaultProjectPermission --cli-profile=profileName --job_id=value --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].role_id
    integer    Role ID.
  result.[N].role_name
    string    Role name.
  result.[N].is_copy
    boolean    Whether granted the permission for task cloning.
  result.[N].is_delete
    boolean    Whether granted the permission for task deletion.
  result.[N].is_execute
    boolean    Whether granted the permission for task running.Whether granted the permission for task running.
  result.[N].is_forbidden
    boolean    Whether granted the permission for task disabling.
  result.[N].is_manager
    boolean    Whether granted the permission for task management.
  result.[N].is_modify
    boolean    Whether granted the permission for task modification.
  result.[N].is_view
    boolean    Whether granted the permission for task viewing.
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
  "result": [
    {
      "is_copy": true,
      "is_delete": true,
      "is_execute": true,
      "is_forbidden": true,
      "is_manager": true,
      "is_modify": false,
      "is_view": true,
      "role_id": -1,
      "role_name": "project_admin"
    }
  ],
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
