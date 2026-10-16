# ShowBuildRecord

Querying Details About a Specified Build Record

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/record/{{record_id}}/info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --record_id
    required    string    path    Record ID, consisting of 36 digits, lowercase letters, and a combination of '-' groups.
```

## Examples

```bash
hcloud CodeArtsBuild ShowBuildRecord --cli-profile=profileName --record_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.id
    string    Unique ID.
  result.status
    string    Status.
  result.status_code
    integer    Status code.
  result.create_time
    string    Creation time.
  result.schedule_time
    string    Wait time.
  result.queued_time
    string    Queuing time.
  result.start_time
    string    Start time.
  result.finish_time
    string    Completion time.
  result.duration
    integer    Duration.
  result.build_duration
    integer    Build time.
  result.pending_duration
    integer    Wait time.
  result.project_id
    string    Project ID.
  result.display_name
    string    Subtask name.
  result.trigger_name
    string    Name of the user who triggers the task.
  result.group_name
    string    Group name.
  result.execution_id
    string    CloudOctopus task ID.
  result.parameters.[N].name
    string    Parameter name.
  result.parameters.[N].secret
    boolean    Whether a parameter is private or not.
  result.parameters.[N].value
    string    Parameter value.
  result.parameters.[N].type
    string    Type.
  result.repository
    string    Repository address.
  result.branch
    string    Branch name.
  result.revision
    string    commitId
  result.build_yml_path
    string    YAML path.
  result.build_yml_url
    string    YAML address.
  result.daily_build_number
    string    Daily build ID.
  result.build_record_type.rerun
    boolean    Rerun or not.
  result.build_record_type.trigger_type
    string    Trigger type.
  result.build_record_type.record_type
    string    Record type.
  result.build_record_type.is_rerun
    boolean    Returned or not.
  result.trigger_type
    string    Trigger type.
  result.scm_type
    string    Code source type.
  result.scm_web_url
    string    Code source address.
  result.user_id
    string    User ID.
  result.build_no
    string    Build number.
  result.daily_build_no
    string    Daily build ID.
  result.dev_cloud_build_type
    string    Build type.
  error
    string    Error code.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "branch": "master",
    "build_duration": 23183,
    "build_no": "6463",
    "build_record_type": {
      "is_rerun": false,
      "record_type": "JOB",
      "rerun": false,
      "trigger_type": "MANUAL"
    },
    "build_yml_path": ".cloudbuild/build.yml",
    "build_yml_url": "https://codehub.devcloud.cn-north-7.ulanqab.huawei.com:CodeCIEdgejkcsxm00001/APITest-maven/blob/e980b883c1590363818225ec649d7cf161f0d49c/.cloudbuild/build.yml",
    "create_time": "2024-06-29T08:56:18.000+00:00",
    "daily_build_no": "20240629.8",
    "daily_build_number": "20240629.8",
    "display_name": "APITest-maven",
    "duration": 26183,
    "execution_id": "j_RY0zZT3L",
    "finish_time": "2024-06-29T08:56:46.000+00:00",
    "group_name": "",
    "id": "41f0e24d-d435-4f80-88cd-19dba310f845",
    "parameters": [
      {
        "name": "codeBranch",
        "secret": false,
        "type": "string",
        "value": "master"
      }
    ],
    "pending_duration": 3000,
    "project_id": "260380a1-5773-44e5-9122-8e4b3aa63fe8",
    "queued_time": "2024-06-29T08:56:20.000+00:00",
    "repository": "https://codehub.devcloud.cn-north-7.ulanqab.huawei.com:CodeCIEdgejkcsxm00001/APITest-maven.git",
    "revision": "e980b883c1590363818225ec649d7cf161f0d49c",
    "schedule_time": "2024-06-29T08:56:19.000+00:00",
    "scm_type": "codehub",
    "scm_web_url": "https://devcloud.cn-north-7.ulanqab.huawei.com/codehub/2111859403/home",
    "start_time": "2024-06-29T08:56:23.000+00:00",
    "status": "SUCCESS",
    "status_code": 5,
    "trigger_name": "testUser",
    "trigger_type": "MANUAL",
    "user_id": "ae22fd035f354cfa8d82a3f1c8940446"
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
