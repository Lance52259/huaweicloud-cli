# ShowJob

This API is used to query the execution status of an asynchronous request task.

After an asynchronous request task is issued, for example, creating or deleting an ECS, performing operations on ECSs in a batch, or performing operations on ECS NICs, a task ID will be returned, based on which you can query the execution status of the task.

- Service: ECS (ECS)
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
    required    string    path    Specifies the ID of an asynchronous request task.
```

## Examples

```bash
hcloud ECS ShowJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  begin_time
    string    Specifies the time when the task started.
  code
    string    Specifies the error code returned when an error occurs in the request to query a task.
  end_time
    string    Specifies the time when the task finished.
  entities.server_id
    string    The value of server_id is displayed for ECS-related operations.
  entities.nic_id
    string    NIC-related operations are displayed as nic_id.
  entities.sub_jobs.[N].status
    string    Specifies the task status.
    
    SUCCESS: indicates the task is successfully executed.
    RUNNING: indicates that the task is in progress.
    FAIL: indicates that the task failed.
    INIT: indicates that the task is being initialized.
  entities.sub_jobs.[N].entities.server_id
    string    If the task is an ECS-related operation, the value is server_id.
  entities.sub_jobs.[N].entities.nic_id
    string    If the task is a NIC-related operation, the value is nic_id.
  entities.sub_jobs.[N].entities.errorcode_message
    string    Indicates the cause of a subtask execution failure.
  entities.sub_jobs.[N].job_id
    string    Specifies the subtask ID.
  entities.sub_jobs.[N].job_type
    string    Specify the subtask type.
  entities.sub_jobs.[N].begin_time
    string    Specifies the time when the task started.
  entities.sub_jobs.[N].end_time
    string    Specifies the time when the task finished.
  entities.sub_jobs.[N].error_code
    string    Specifies the returned error code when the task execution fails.
    
    After the task is executed successfully, the value of this parameter is null.
  entities.sub_jobs.[N].fail_reason
    string    Specifies the cause of the task execution failure.
    
    After the task is executed successfully, the value of this parameter is null.
  entities.sub_jobs_total
    integer    Specifies the number of subtasks.
  error_code
    string    Specifies the returned error code when the task execution fails.
    
    After the task is executed successfully, the value of this parameter is null.
  fail_reason
    string    Specifies the cause of the task execution failure.
    
    After the task is executed successfully, the value of this parameter is null.
  job_id
    string    Specifies the ID of an asynchronous request task.
  job_type
    string    Specifies the type of an asynchronous request task.
  message
    string    Specifies the error message returned when an error occurs in the request to query a task.
  status
    string    Specifies the task status.
    
    SUCCESS: indicates the task is successfully executed.
    RUNNING: indicates that the task is in progress.
    FAIL: indicates that the task failed.
    INIT: indicates that the task is being initialized.
    PENDING_PAYMENT: indicates that a yearly/monthly order is to be paid.
    NOTE:
    The PENDING_PAYMENT status is displayed after the request for creating a yearly/monthly ECS or modifying the specifications of yearly/monthly ECS has been submitted and before the order is paid. If the order is canceled, the status will not be automatically updated. The task will be automatically deleted 14 days later.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "begin_time": "2016-04-25T20:04:34.604Z",
  "end_time": "2016-04-25T20:08:41.593Z",
  "entities": {
    "sub_jobs": [
      {
        "begin_time": "2016-04-25T20:04:47.591Z",
        "end_time": "2016-04-25T20:08:21.328Z",
        "entities": {
          "server_id": "bae51750-0089-41a1-9b18-5c777978ff6d"
        },
        "error_code": null,
        "fail_reason": null,
        "job_id": "2c9eb2c5544cbf6101544f0635672b60",
        "job_type": "createSingleServer",
        "status": "SUCCESS"
      }
    ],
    "sub_jobs_total": 1
  },
  "error_code": null,
  "fail_reason": null,
  "job_id": "2c9eb2c5544cbf6101544f0602af2b4f",
  "job_type": "createServer",
  "status": "SUCCESS"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
