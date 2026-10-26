# ListJob

Querying All Build Tasks

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/job/list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --build_status
    optional    string    query    BuildStatus
  --creator_id
    optional    string    query    CreatorNumber
  --page_index
    optional    integer    query    Pagination page number indicates that the query starts from this page, and the number of page_index is greater than or equal to 0.
  --page_size
    optional    integer    query    The number of entries displayed per page, page_size is less than or equal to 100.
  --search
    optional    string    query    QueryKeywords.
  --sort_field
    optional    string    query    SortingField
  --sort_order
    optional    string    query    SortingMethod(ASC|DESC)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsBuild ListJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild ListJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "build_status": "value",
    "creator_id": "value",
    "page_index": 1,
    "page_size": 1,
    "search": "value",
    "sort_field": "value",
    "sort_order": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsBuild ListJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.total
    integer    Total number of tasks.
  result.job_list.[N].id
    string    Task ID.
  result.job_list.[N].job_name
    string    Task name.
  result.job_list.[N].job_creator
    string    Task creator.
  result.job_list.[N].user_id
    string    User ID.
  result.job_list.[N].user_name
    string    Username.
  result.job_list.[N].nick_name
    string    Nickname of the user.
  result.job_list.[N].project_id
    string    ID of the project to which the build task belongs.
  result.job_list.[N].project_name
    string    Name of the project to which the build task belongs.
  result.job_list.[N].last_build_time
    number    Time of the last execution.
  result.job_list.[N].health_score
    integer    Health score.
  result.job_list.[N].source_code
    string    Code source.
  result.job_list.[N].last_build_status
    string    The latest build status.
  result.job_list.[N].last_job_running_status
    string    The latest running status.
  result.job_list.[N].last_build_user
    string    User who runs a build task.
  result.job_list.[N].last_build_user_id
    string    ID of the user who runs a build task.
  result.job_list.[N].is_finished
    boolean    Whether the task is complete.
  result.job_list.[N].disabled
    boolean    Whether the task is disabled.
  result.job_list.[N].favorite
    boolean    Whether the task is favorited.
  result.job_list.[N].is_modify
    boolean    Whether granted the permission for task modification.
  result.job_list.[N].is_delete
    boolean    Whether granted the permission for task deletion.
  result.job_list.[N].is_view
    boolean    Whether granted the permission for task viewing.
  result.job_list.[N].is_execute
    boolean    Whether granted the permission for task running.
  result.job_list.[N].is_copy
    boolean    Whether granted the permission for task cloning.
  result.job_list.[N].is_forbidden
    boolean    Whether granted the permission for task disabling.
  result.job_list.[N].task_id
    string    Task record ID.
  result.job_list.[N].code_branch
    string    Code branch.
  result.job_list.[N].commit_id
    string    Code commit ID.
  result.job_list.[N].trigger_type
    string    Trigger type.
  result.job_list.[N].build_time
    number    Execution time.
  result.job_list.[N].scm_web_url
    string    Code source address.
  result.job_list.[N].scm_type
    string    Repository type, such as Repo and GitHub.
  result.job_list.[N].repo_id
    string    Repo ID.
  result.job_list.[N].commit_detail_url
    string    Address of code commit record (Code source:Repo).
  result.job_list.[N].build_number
    string    Build ID.
  result.job_list.[N].forbidden_msg
    string    Disabling message.
  result.job_list.[N].build_project_id
    string    Build project ID, which uniquely corresponds to codeci_job_id.
  result.job_list.[N].build_type
    string    Build type.
  result.job_list.[N].tag
    string    Repository tag.
  result.job_list.[N].project_permission_switch
    boolean    Whether to use project permissions.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "job_list": [
      {
        "build_number": "1",
        "build_project_id": "8597a528-068e-4bfa-a812-3c625060c007",
        "build_time": 0,
        "commit_detail_url": "",
        "commit_id": "",
        "disabled": false,
        "favorite": false,
        "forbidden_msg": "",
        "health_score": 0,
        "id": "8f4fb54a55c744beb8967cf50d96d87b",
        "is_copy": true,
        "is_delete": true,
        "is_execute": true,
        "is_finished": true,
        "is_forbidden": true,
        "is_modify": true,
        "is_view": true,
        "job_creator": "ae22fd035f354cfa8d82a3f1c8940446",
        "job_name": "APITest-JobList-running-2kDRoU",
        "last_build_status": "aborted",
        "last_build_time": 1727041445000,
        "last_build_user": "testUser",
        "last_build_user_id": "ae22fd035f354cfa8d82a3f1c8940446",
        "last_job_running_status": "Finished",
        "project_id": "6823252f543d4915b49892a5fd9f0ec3",
        "project_name": "CodeCIServer—APITEST01",
        "project_permission_switch": false,
        "repo_id": "",
        "scm_type": "codehub",
        "source_code": "codeci",
        "task_id": "#20240923.1",
        "trigger_type": "Manual",
        "user_id": "ae22fd035f354cfa8d82a3f1c8940446",
        "user_name": "testUser"
      }
    ],
    "total": 20697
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
