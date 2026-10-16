# ShowTaskDetail

Obtaining Task Information

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/task-center-detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --workflow_id
    required    string    body    Workflow ID
  --workflow_name
    required    string    body    Workflow Name
```

## Examples

```bash
hcloud RDS ShowTaskDetail --cli-profile=profileName --project_id=value --instance_id=value --workflow_id=value --workflow_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  created_at
    string    Workflow Creation Time.
  instance_id
    string    Instance ID.
  instance_name
    string    Instance Name.
  job_id
    string    Workflow ID.
  job_name
    string    Workflow Name.
  process
    string    Workflow Progress.
  status
    string    Workflow Status.
  sub_task_list
    array    Subtask progress information
  sub_task_list.executed_time
    string    Subtask Execution Time
  sub_task_list.percent
    string    Subtask Progress
  sub_task_list.remaining_time
    string    Estimated Remaining Duration of Subtask
  sub_task_list.show_detail
    boolean    Display Restored Database Tables
  sub_task_list.status
    string    Subtask Status
  sub_task_list.sub_task_name
    string    Subtask Name
  update_at
    string    Workflow Update Time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "string",
  "instance_id": "string",
  "instance_name": "string",
  "job_id": "string",
  "job_name": "string",
  "process": "string",
  "status": "string",
  "sub_task_list": [
    {
      "executed_time": "string",
      "percent": "string",
      "remaining_time": "string",
      "show_detail": true,
      "status": "string",
      "sub_task_name": "string"
    }
  ],
  "update_at": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
