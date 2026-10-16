# ShowJob

This API is used to query the execution status of a job.
        It can be used to query the execution status of a task, such as disk creation, capacity expansion, and disk deletion.


- Service: EVS (EVS)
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
    required    string    path    Task ID.
```

## Examples

```bash
hcloud EVS ShowJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    The task status. **SUCCESS**: The task was successful. **RUNNING**: The task is in progress. **FAIL**: The task failed. **INIT**: The task is being initialized.
  entities.volume_type
    string    The disk type.
  entities.size
    integer    The disk size, in GiB.
  entities.volume_id
    string    The disk ID.
  entities.name
    string    The disk name.
  entities.sub_jobs.[N].status
    string    The subtask status. **SUCCESS**: The task was successful. **RUNNING**: The task is in progress. **FAIL**: The task failed. **INIT**: The task is being initialized.
  entities.sub_jobs.[N].entities.volume_type
    string    The disk type.
  entities.sub_jobs.[N].entities.size
    integer    The disk size, in GiB.
  entities.sub_jobs.[N].entities.volume_id
    string    The disk ID.
  entities.sub_jobs.[N].entities.name
    string    The disk name.
  entities.sub_jobs.[N].job_id
    string    The subtask ID.
  entities.sub_jobs.[N].job_type
    string    The subtask type.
    - **createVolume*: Create a disk.
    - **batchCreateVolume**: Batch create disks.
    - **deleteVolume**: Delete a disk.
    - **extendVolume**: Expand the capacity of a disk.
    - **bulkDeleteVolume**: Batch delete disks.
    - **deleteSingleVolume**: Delete disks one by one during a batch deletion.
    - **retypeVolume**: Change the type of a disk.
  entities.sub_jobs.[N].begin_time
    string    The start time.
  entities.sub_jobs.[N].end_time
    string    The end time.
  entities.sub_jobs.[N].error_code
    string    The error code returned if the subtask execution fails.
  entities.sub_jobs.[N].fail_reason
    string    The cause of the subtask execution failure.
  job_id
    string    The task ID.
  job_type
    string    The task type.
    - **createVolume*: Create a disk.
    - **batchCreateVolume**: Batch create disks.
    - **deleteVolume**: Delete a disk.
    - **extendVolume**: Expand the capacity of a disk.
    - **bulkDeleteVolume**: Batch delete disks.
    - **deleteSingleVolume**: Delete disks one by one during a batch deletion.
    - **retypeVolume**: Change the type of a disk.
  begin_time
    string    The start time.
  end_time
    string    The end time.
  error_code
    string    The error code returned if the task execution fails.
  fail_reason
    string    The cause of the task execution failure.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "begin_time": "2016-03-08T07:40:13.219Z",
  "end_time": "",
  "entities": {
    "volume_id": "bdf1bb37-f20f-4266-9a04-f43e0a127376"
  },
  "error_code": null,
  "fail_reason": null,
  "job_id": "4010a32d535527910153552b492c0002",
  "job_type": "createVolume",
  "status": "RUNNING"
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
