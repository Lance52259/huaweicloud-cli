# ListProjectJobs

Querying Tasks of a Project

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/job/{{project_id}}/list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --page_index
    required    integer    query    **Details:**: 
    Page number, indicating that the query starts from this page.
    **Constraints:**: 
    N/A
    **Value Range:**: 
    Only numbers that are 0 or greater can be used.
  --page_size
    required    integer    query    **Details:**: 
    Number of records displayed on each page.
    **Constraints:**: 
    N/A
    **Value Range:**: 
    Only numbers that are 100 or less can be used.
  --build_status
    optional    string    query    Build status as filter criterion.
  --by_group
    optional    boolean    query    Whether grouped or not.
  --creator_id
    optional    string    query    Creator ID.
  --group_path_id
    optional    string    query    Group ID.
  --search
    optional    string    query    Query condition.
  --sort_field
    optional    string    query    Sorting field.
  --sort_order
    optional    string    query    Sorting order.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsBuild ListProjectJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild ListProjectJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "build_status": "value",
    "by_group": true,
    "creator_id": "value",
    "group_path_id": "value",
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
hcloud CodeArtsBuild ListProjectJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
