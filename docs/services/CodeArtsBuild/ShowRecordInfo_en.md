# ShowRecordInfo

Obtaining Build Records (To Be Offline)

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v3/jobs/{{job_id}}/{{build_no}}/record-info`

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
hcloud CodeArtsBuild ShowRecordInfo --cli-profile=profileName --build_no=1 --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    status
  message
    string    Message
  err_code
    string    Error Code
  result.id
    string    id
  result.build_project_id
    string    BuildProjectId,Corresponding CodeCIJobId
  result.build_record_id
    string    Build Record ID
  result.parent_record_id
    string    Parent Build Record ID
  result.devcloud_project_id
    string    Project ID
  result.codeci_job_id
    string    CodeCIJobId,Corresponding BuildProjectId
  result.user_id
    string    User ID
  result.build_no
    integer    Build No
  result.daily_build_num
    string    Daily Build Number，Starting From 1 Every Day
  result.execution_id
    string    Octopus Task ID
  result.repo_name
    string    Repo Name
  result.repo_id
    string    Repo ID
  result.branch
    string    Repo Branch
  result.tag
    string    Repo Tag
  result.commit
    string    Repo Commit ID
  result.commit_message
    string    Repo Commit Message
  result.commit_create_time
    string    Commit Create Time
  result.trigger_type
    string    Trigger Type
  result.build_type
    string    Build Type
  result.status
    string    Build Status
  result.domain_id
    string    Domain ID
  result.create_time
    string    Job Create Time
  result.schedule_time
    string    Build Task Distribution Time
  result.queued_time
    string    Build Task Queued Time
  result.start_time
    string    Start Build Time
  result.runnable_time
    string    Octopus Start Build Time
  result.finish_time
    string    Finish Build Time
  result.duration
        Build Duration
  result.record_status
    string    Record Status
  result.use_private_slave
    integer    Use Private Slave
  result.region
    string    Tenant's region
  result.err_msg
    string    Error Message
  result.build_config_type
    string    Build Configuration Type，YAML Or ACTION
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "err_code": "",
  "message": "",
  "result": {
    "branch": "buildflow_env",
    "build_config_type": "YAML",
    "build_no": 532,
    "build_project_id": "31581e9f-5772-4053-a50c-d5690578c8fd",
    "build_record_id": "9d6169b9-022d-458c-9dc8-48cc94cc4083",
    "build_type": "branch",
    "codeci_job_id": "68491d9bc97b4774adb93e29b46d2dc6",
    "commit": null,
    "commit_create_time": "2022-10-11T08:28:42.000+00:00",
    "commit_message": null,
    "create_time": "2022-10-11T08:28:42.000+00:00",
    "daily_build_num": "20221011.29",
    "devcloud_project_id": "b4d3971c3988463b865f6f920846149e",
    "domain_id": "60021bab32fd450aa2cb89226f425e06",
    "duration": 100068,
    "err_msg": null,
    "execution_id": "j_YE1bu9Z7",
    "finish_time": "2022-10-11T08:30:27.000+00:00",
    "id": "eb9d73c7-61b3-4823-b476-a7c00c493b8a",
    "parent_record_id": null,
    "queued_time": "2022-10-11T08:28:45.000+00:00",
    "record_status": null,
    "region": "cn-north-7",
    "repo_id": "2111616838",
    "repo_name": "maven",
    "runnable_time": "2022-10-11T08:16:04.000+00:00",
    "schedule_time": "2022-10-11T08:28:45.000+00:00",
    "start_time": "2022-10-11T08:28:47.000+00:00",
    "status": "SUCCESS",
    "tag": null,
    "trigger_type": "MANUAL",
    "use_private_slave": 0,
    "user_id": "ae22fd035f354cfa8d82a3f1c8940446"
  },
  "success": true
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
