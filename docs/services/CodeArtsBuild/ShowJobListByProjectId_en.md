# ShowJobListByProjectId

View the build task list of users under a project.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v3/{{project_id}}/jobs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --page_index
    required    integer    query    Page number, which indicates that the query starts from this page. The value of page_index is greater than or equal to 0.
  --page_size
    required    integer    query    Number of items displayed on each page. The value of page_size is less than or equal to 100.
```

## Examples

```bash
hcloud CodeArtsBuild ShowJobListByProjectId --cli-profile=profileName --project_id=value --page_index=1 --page_size=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  jobs.[N].id
    string    Task ID
  jobs.[N].job_name
    string    Task Name
  jobs.[N].job_creator
    string    Task Creator
  jobs.[N].user_name
    string    Username
  jobs.[N].last_build_time
    number    Latest Execution Time
  jobs.[N].health_score
    integer    Health Score
  jobs.[N].source_code
    string    Code Source
  jobs.[N].last_build_status
    string    Latest Build Status
  jobs.[N].is_finished
    boolean    Indicates whether the task is finished or not
  jobs.[N].disabled
    boolean    Indicates whether the task is disabled or not
  jobs.[N].favorite
    boolean    Indicates whether the content has been added to favorites.
  jobs.[N].is_modify
    boolean    Indicates whether the user has the permission to modify tasks.
  jobs.[N].is_delete
    boolean    Indicates whether the user has the permission to delete tasks.
  jobs.[N].is_execute
    boolean    Indicates whether the user has the permission to execute the task.
  jobs.[N].is_copy
    boolean    Indicates whether the user has the permission to copy tasks.
  jobs.[N].is_forbidden
    boolean    Indicates whether the user has the permission to disable tasks.
  jobs.[N].is_view
    boolean    Indicates whether the user has the permission to view tasks.
  jobs.[N].last_build_user
    string    Build the user for the last time
  jobs.[N].trigger_type
    string    Trigger type
  jobs.[N].build_time
    integer    Build time
  jobs.[N].scm_web_url
    string    Code repository web address
  jobs.[N].scm_type
    string    Code repository type
  jobs.[N].repo_id
    string    Code repository ID
  jobs.[N].build_project_id
    string    Build the project ID
  jobs.[N].last_job_running_status
    string    The last build time
  jobs.[N].last_build_user_id
    string    -
  total
    integer    Total Tasks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "disabled": true,
      "favorite": true,
      "health_score": 75,
      "id": "2a86c3c1ed18416399279fe6........",
      "is_copy": true,
      "is_delete": true,
      "is_execute": true,
      "is_finished": true,
      "is_forbidden": true,
      "is_modify": true,
      "is_view": true,
      "job_creator": "ae22fd035f354cfa8d82a3f1........",
      "job_name": "demo",
      "last_build_status": "blue",
      "last_build_time": 1608004535000,
      "source_code": "test",
      "user_name": "test"
    }
  ],
  "total": 1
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
