# ShowJobDetail

This API is used to query the execution status of an SFS Turbo asynchronous task. For example, you can query the task execution status using the **jobId** returned after you call the API for creating and binding the LDAP configuration.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sfs-turbo/jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    job ID
```

## Examples

```bash
hcloud SFSTurbo ShowJobDetail --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Task status, which can be **success**, **running**, **failed**, or **waiting**
  job_id
    string    Task ID
  job_type
    string    Task type
  begin_time
    string    Task start time in UTC format, for example, **'2016-01-02 15:04:05**
  end_time
    string    Task end time in UTC format, for example, **'2016-01-02 15:04:05**
  error_code
    string    Error code returned if the task execution fails
  fail_reason
    string    Cause of the task execution failure
  sub_jobs.[N].status
    string    Subtask status, which can be **success**, **running**, **failed**, or **waiting**
  sub_jobs.[N].job_id
    string    Task ID
  sub_jobs.[N].job_type
    string    Subtask type
  sub_jobs.[N].begin_time
    string    Task start time in UTC format, for example, **'2016-01-02 15:04:05**
  sub_jobs.[N].end_time
    string    Task end time in UTC format, for example, **'2016-01-02 15:04:05**
  sub_jobs.[N].error_code
    string    Error code returned if the task execution fails
  sub_jobs.[N].fail_reason
    string    Cause of the task execution failure
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "begin_time": "2023-07-26 09:33:58",
  "end_time": "2023-07-26 09:33:58",
  "job_id": "26f6b565-xxxx-XXXX-xxxx-03f0bd975433",
  "job_type": "bind_ldap",
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "parameter error"
}
```
### Error response example (HTTP 404)

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "parameter error"
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "Internal server error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
