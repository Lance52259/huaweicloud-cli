# ShowImageJob

Queries the execution status of an asynchronous task, such as an image instance creation task.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/image-server-jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Job ID.
```

## Examples

```bash
hcloud WorkspaceApp ShowImageJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Job ID.
  job_type
    string    Task type.
    * **CREATE_SERVER**: creating an image instance
    * **CREATE_SERVER_IMAGE**: creating an image
    * **DELETE_SERVER**: deleting an image instance
  begin_time
    string    Task creation time.
  end_time
    string    Job end time.
  status
    string    Task status.
    **WAITING**: waiting for execution
    **RUNNING**: running
    **SUCCESS**: completed
    **FAILED**: failed
  sub_jobs_total
    integer    Total number of subtasks.
  sub_jobs.[N].id
    string    Subtask ID.
  sub_jobs.[N].job_type
    string    Task type.
    * **CREATE_SERVER**: creating an image instance
    * **CREATE_SERVER_IMAGE**: creating an image
    * **DELETE_SERVER**: deleting an image instance
  sub_jobs.[N].job_resource_info.resource_id
    string    Resource ID.
  sub_jobs.[N].job_resource_info.resource_name
    string    Product name or operated resource name.
  sub_jobs.[N].begin_time
    string    Task creation time.
  sub_jobs.[N].end_time
    string    Job end time.
  sub_jobs.[N].status
    string    Task status:
    **WAITING**: waiting for execution
    **RUNNING**: running
    **SUCCESS**: successful
    **FAILED**: failed
    **ABNORMAL**: abnormal
    **ROLLBACK**: rolling back
    **ABORTING**: being terminated
  sub_jobs.[N].job_execute_info.error_code
    string    Error code of a failed task.
  sub_jobs.[N].job_execute_info.error_message
    string    Task failure cause.
  sub_jobs.[N].project_id
    string    Project ID.
  sub_jobs.[N].job_id
    string    Job ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "begin_time": "2024-05-20T10:39:49.61Z",
  "end_time": "2024-05-20T11:03:24.206Z",
  "id": "702364883651395584",
  "job_type": "CREATE_SERVER_IMAGE",
  "status": "SUCCESS",
  "sub_jobs": [
    {
      "begin_time": "2024-05-20T10:39:50.723Z",
      "end_time": "2024-05-20T11:03:24.194Z",
      "id": "702364884037271552",
      "job_execute_info": {
        "error_code": "",
        "error_message": ""
      },
      "job_id": "702364883651395584",
      "job_resource_info": {
        "resource_id": "f5d443de-a623-4950-a74d-569fe63c1f7a",
        "resource_name": "123"
      },
      "job_type": "CREATE_SERVER_IMAGE",
      "project_id": "a4da8115c9d8464ead3a38309130523f",
      "status": "SUCCESS"
    }
  ],
  "sub_jobs_total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
