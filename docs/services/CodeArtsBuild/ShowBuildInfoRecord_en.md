# ShowBuildInfoRecord

Obtaining Build Records of a Task

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/record/{{job_id}}/{{build_no}}/build-info-record`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --build_no
    required    integer    path    build task build ID, which starts from 1 and increases by 1 for each build.
  --job_id
    required    string    path    ID of the created task [Obtaining the build task list of the project] (https://support.huaweicloud.com/api-codeci/ShowJobListByProjectId.html);
    A 32-digit string of digits and letters at the end of the browser URL when you edit the build task.
```

## Examples

```bash
hcloud CodeArtsBuild ShowBuildInfoRecord --cli-profile=profileName --build_no=1 --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.number
    integer    Build Number
  result.build_time
    integer    Build Time
  result.start_time
        Start Time
  result.job_running_status
    string    Job Running Status
  result.state
    string    Job State
  result.user_id
    string    IAM User ID
  result.executor
    string    Trigger Build User
  result.nickname
    string    nickname
  result.daily_build_number
    string    Build number, starting daily from 1
  result.trigger_type
    string    Trigger Type
  result.cost_time
    integer    Cost time
  result.commit_id
    string    Commit Id
  result.commit_info.commit_id
    string    Commit Id
  result.commit_info.created_at
    string    Submission Time
  result.build_type
    string    Build Type
  result.code_branch
    string    Code Branch
  result.scm_type
    string    Scm Type
  result.scm_web_url
    string    Scm Web Url
  result.commit_detail_url
    string    Code submission record information address (Scm Type is Repo)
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
    "build_time": 0,
    "build_type": "string",
    "code_branch": "string",
    "commit_detail_url": "string",
    "commit_id": "string",
    "commit_info": {
      "commit_id": "string",
      "created_at": "string"
    },
    "cost_time": 0,
    "daily_build_number": "string",
    "executor": "string",
    "job_running_status": "string",
    "nickname": "string",
    "number": "string",
    "scm_type": "string",
    "scm_web_url": "string",
    "start_time": 0,
    "state": "string",
    "trigger_type": "string",
    "user_id": "string"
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
