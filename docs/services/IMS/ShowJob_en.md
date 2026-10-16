# ShowJob

This is an extension API. It is used to query for the execution status of an asynchronous job, for example, querying for the execution status of an image exporting job.

- Service: IMS (IMS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Specifies the asynchronous job ID.
```

## Examples

```bash
hcloud IMS ShowJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Specifies the job status. The value can be:
    SUCCESS: The job is successfully executed.
    FAIL: The job failed to be executed.
    RUNNING: The job is in progress.
    INIT: The job is being initialized.
  job_id
    string    Specifies the job ID.
  job_type
    string    Specifies the job type.
  begin_time
    string    Specifies the start time of the job. The value is in UTC format.
  end_time
    string    Specifies the end time of the job. The value is in UTC format.
  error_code
    string    Specifies the error code.
  fail_reason
    string    Specifies the failure cause.
  entities.image_id
    string    Specifies the image ID.
  entities.current_task
    string    Specifies the job name.
  entities.image_name
    string    Specifies the image name.
  entities.addition_error_code
    string    Addition error code
  entities.addition_error_msg
    string    Addition error message.
  entities.error_code
    string    error code.
  entities.error
    string    error message.
  entities.alarm_code
    string    alarm code.
  entities.process_percent
    number    Specifies the job progress.
  entities.results.[N].image_id
    string    Specifies the image ID.
  entities.results.[N].project_id
    string    Specifies the project ID.
  entities.results.[N].status
    string    Specifies the job status.
  entities.sub_jobs_result.[N].status
    string    Specifies the job status. The value can be:
    SUCCESS: The job is successfully executed.
    FAIL: The job failed to be executed.
    RUNNING: The job is in progress.
    INIT: The job is being initialized.
  entities.sub_jobs_result.[N].job_id
    string    Specifies the sub-job ID.
  entities.sub_jobs_result.[N].job_type
    string    Specifies the sub-job type.
  entities.sub_jobs_result.[N].begin_time
    string    Specifies the start time of the sub-job. The value is in UTC format.
  entities.sub_jobs_result.[N].end_time
    string    Specifies the end time of the sub-job. The value is in UTC format.
  entities.sub_jobs_result.[N].error_code
    string    Specifies the error code.
  entities.sub_jobs_result.[N].fail_reason
    string    Specifies the failure cause.
  entities.sub_jobs_result.[N].entities.image_id
    string    Specifies the image ID.
  entities.sub_jobs_result.[N].entities.image_name
    string    Specifies the image name.
  entities.sub_jobs_list.[N]
    array<string>    Specifies the sub-job list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
