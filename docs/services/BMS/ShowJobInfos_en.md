# ShowJobInfos

This interface is used to query the execution status of a task, such as ECS creation, ECS deletion, ECS batch operation, and NIC operation.After a task, such as creating a BMS or attaching disks, is delivered, job_id is returned, based on which you can query the execution status of the task.

- Service: BMS (BMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Specifies the task ID.
```

## Examples

```bash
hcloud BMS ShowJobInfos --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Specifies the task status. SUCCESS: The task is successful. RUNNING: The task is running. FAIL: The task failed. INIT: The task is being initialized.
  entities.server_id
    string    If the task is a BMS-related operation, server_id is displayed.
  entities.nic_id
    string    If the task is a NIC-related operation, the value is nic_id.
  entities.sub_jobs_total
    integer    Specifies the number of subtasks. If the task has no subtasks, the value of this parameter is 0.
  entities.sub_jobs.[N].status
    string    Specifies the task status.SUCCESS: The task is successful. RUNNING: The task is running. FAIL: The task failed. INIT: The task is being initialized.
  entities.sub_jobs.[N].entities.server_id
    string    If the task is a BMS-related operation, server_id is displayed.
  entities.sub_jobs.[N].entities.nic_id
    string    If the task is a NIC-related operation, the value is nic_id.
  entities.sub_jobs.[N].entities.errorcode_message
    string    Specifies the cause of a sub-job execution failure.
  entities.sub_jobs.[N].job_id
    string    Specifies the task ID.
  entities.sub_jobs.[N].job_type
    string    Specifies the task type. The value can be: baremetalSingleCreate: creating a single BMS. baremetalSingleOperate: changing the power status of a single BMS.
  entities.sub_jobs.[N].begin_time
    string    Specifies the time when the job started. The timestamp format is ISO 8601, for example, 2019-04-25T20:04:47.591Z.
  entities.sub_jobs.[N].end_time
    string    Specifies the time when the job ended. The timestamp format is ISO 8601, for example, 2019-04-26T20:04:47.591Z.
  entities.sub_jobs.[N].error_code
    string    Specifies the error code returned upon a task execution failure.
  entities.sub_jobs.[N].fail_reason
    string    Specifies the cause of a task execution failure.
  entities.sub_jobs.[N].message
    string    Specifies the message returned when an error occurs.
  entities.sub_jobs.[N].code
    string    Specifies the error code returned when an error occurs.
  job_id
    string    Specifies the task ID.
  job_type
    string    Specifies the task type. The value can be:baremetalBatchCreate: creating BMSs in a batch. baremetalBatchOperate: changing the power status of BMSs in a batch. baremetalVolumeBootReinstallOs: reinstalling the OS of a BMS which is provisioned quickly. baremetalReinstallOs: reinstalling the OS of a BMS with local disks. baremetalAttachVolume: attaching a disk. baremetalDetachVolume: detaching a disk.
  begin_time
    string    Specifies the time when the job started. The timestamp format is ISO 8601, for example, 2019-04-25T20:04:47.591Z.
  end_time
    string    Specifies the time when the job ended. The timestamp format is ISO 8601, for example, 2019-04-26T20:04:47.591Z.
  error_code
    string    Specifies the error code returned upon a task execution failure.
  fail_reason
    string    Specifies the cause of a task execution failure.
  message
    string    Specifies the message returned when an error occurs.
  code
    string    Specifies the error code returned when an error occurs. For details about error codes, see section Status Codes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "begin_time": "2019-04-25T20:04:34.604Z",
  "end_time": "2019-04-25T20:08:41.593Z",
  "entities": {
    "sub_jobs": [
      {
        "begin_time": "2019-04-25T20:04:47.591Z",
        "end_time": "2019-04-25T20:08:21.328Z",
        "entities": {
          "server_id": "bae51750-0089-41a1-9b18-5c777978ff6d"
        },
        "error_code": null,
        "fail_reason": null,
        "job_id": "2c9eb2c5544cbf6101544f0635672b60",
        "job_type": "baremetalSingleCreate",
        "status": "SUCCESS"
      }
    ],
    "sub_jobs_total": 1
  },
  "error_code": null,
  "fail_reason": null,
  "job_id": "2c9eb2c5544cbf6101544f0602af2b4f",
  "job_type": "baremetalBatchCreate",
  "status": "SUCCESS"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
