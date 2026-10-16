# ShowJobInfo

Viewing Build Information of a Build Task

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/job/{{job_id}}/info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --job_id
    required    string    path    ID of the created task [Obtaining the build task list of the project] (https://support.huaweicloud.com/api-codeci/ShowJobListByProjectId.html);
    A 32-digit string of digits and letters at the end of the browser URL when you edit the build task.
```

## Examples

```bash
hcloud CodeArtsBuild ShowJobInfo --cli-profile=profileName --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.id
    string    Build task ID.
  result.project_id
    string    Build project ID, which uniquely corresponds to codeci_job_id.
  result.project_permission_switch
    boolean    Whether to use project permissions.
  result.build_time
    string    Execution time.
  result.charge_time
    string    Charged time.
  result.create_time
        Task creation time.
  result.disabled
    boolean    Whether the task is disabled.
  result.favorite
    boolean    Whether the task is favorited.
  result.source_code
    string    Code source.
  result.running_status
    string    Running status.
  result.new_build
    boolean    Whether the task is run again.
  result.job_name
    string    Task name.
  result.is_copy
    boolean    Whether granted the permission for task cloning.
  result.is_delete
    boolean    Whether granted the permission for task deletion.
  result.is_execute
    boolean    Whether granted the permission for task running.
  result.is_forbidden
    boolean    Whether granted the permission for task disabling.
  result.is_manager
    boolean    Whether granted the permission for task management.
  result.is_modify
    boolean    Whether granted the permission for task modification.
  result.is_view
    boolean    Whether granted the permission for task viewing.
  result.last_build_status
    string    The latest build status.
  result.last_build_time
        The last build time.
  result.health_score
    integer    Health score.
  error
    string    Returned error message.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": "error_message",
  "result": {
    "build_time": 27.51,
    "charge_time": 15.17,
    "create_time": 1717574458000,
    "disabled": false,
    "favorite": false,
    "health_score": 74,
    "id": "f5af662119404ad187437cd272b5099b",
    "is_copy": true,
    "is_delete": true,
    "is_execute": true,
    "is_forbidden": true,
    "is_manager": true,
    "is_modify": false,
    "is_view": true,
    "job_name": "jobname",
    "last_build_status": "success",
    "last_build_time": 1721793407000,
    "new_build": false,
    "project_id": "85caf40575794f989920-5216d1148af6",
    "project_permission_switch": false,
    "running_status": "Finished",
    "source_code": "test"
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
