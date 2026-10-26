# ListBuildInfoRecord

Obtaining Build INFO Records

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v3/jobs/{{job_id}}/build-info-records`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --job_id
    required    string    path    ID of the created task [Obtaining the build task list of the project] (https://support.huaweicloud.com/api-codeci/ShowJobListByProjectId.html);
    A 32-digit string of digits and letters at the end of the browser URL when you edit the build task.
  --end_time
    required    string    query    End time of a range. The format is yyyy-MM-dd HH:mm:ss。
  --start_time
    required    string    query    Start time of a range. The format is yyyy-MM-dd HH:mm:ss。
  --page_index
    optional    integer    query    Page number, which indicates that the query starts from this page. The value of page_index is greater than or equal to 0.
  --page_size
    optional    integer    query    Number of items displayed on each page. The value of page_size is less than or equal to 100.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsBuild ListBuildInfoRecord --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild ListBuildInfoRecord --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "job_id": "value"
  },
  "query": {
    "end_time": "value",
    "page_index": 1,
    "page_size": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsBuild ListBuildInfoRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.health_score
    string    Health Ccore
  result.page_index
    string    Page Index
  result.total_page
    string    Total Page
  result.total_record
    string    Total Record
  result.job_build_states.[N].number
    integer    Build Number
  result.job_build_states.[N].build_time
    integer    Build Time
  result.job_build_states.[N].start_time
        Start Time
  result.job_build_states.[N].job_running_status
    string    Job Running Status
  result.job_build_states.[N].state
    string    Job State
  result.job_build_states.[N].user_id
    string    IAM User ID
  result.job_build_states.[N].executor
    string    Trigger Build User
  result.job_build_states.[N].nickname
    string    nickname
  result.job_build_states.[N].daily_build_number
    string    Build number, starting daily from 1
  result.job_build_states.[N].trigger_type
    string    Trigger Type
  result.job_build_states.[N].cost_time
    integer    Cost time
  result.job_build_states.[N].commit_id
    string    Commit Id
  result.job_build_states.[N].commit_info.commit_id
    string    Commit Id
  result.job_build_states.[N].commit_info.created_at
    string    Submission Time
  result.job_build_states.[N].build_type
    string    Build Type
  result.job_build_states.[N].code_branch
    string    Code Branch
  result.job_build_states.[N].scm_type
    string    Scm Type
  result.job_build_states.[N].scm_web_url
    string    Scm Web Url
  result.job_build_states.[N].commit_detail_url
    string    Code submission record information address (Scm Type is Repo)
  error
    string    error
  status
    string    status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "health_score": "0",
    "job_build_states": [
      {
        "build_time": 3525000,
        "build_type": "branch",
        "code_branch": "master",
        "commit_detail_url": "https://test.huawei.com/codehub/2111750206/ffe2ee8b44a0b2683df86b44f8ec27d71baeae86/commitdetail",
        "commit_id": "ffe2ee8b44a0b2683df86b44f8ec27d71baeae86",
        "commit_info": {
          "commit_id": "ffe2ee8b44a0b2683df86b44f8ec27d71baeae86",
          "created_at": "2023-11-21T01:48:21.000+00:00"
        },
        "cost_time": 3525000,
        "daily_build_number": "20231226.1",
        "executor": "test",
        "job_running_status": "Finished",
        "nickname": "021",
        "number": 44,
        "scm_type": "codehub",
        "scm_web_url": "https://test.huawei.com/codehub/2111750206/home",
        "start_time": 1703554641000,
        "state": "SUCCESS",
        "trigger_type": "",
        "user_id": "ae22fd035f354cfa8d82a3f1c8940446"
      }
    ],
    "page_index": "0",
    "total_page": "44",
    "total_record": "44"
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
