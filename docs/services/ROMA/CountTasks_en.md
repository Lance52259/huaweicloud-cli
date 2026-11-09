# CountTasks

This API is used to count the number of tasks of different types and states.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fdi/instances/{{instance_id}}/statistics/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud ROMA CountTasks --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  cdc_task_details.abnormal_tasks_count
    integer    Number of abnormal tasks.
  cdc_task_details.completed_tasks_count
    integer    Number of successful tasks.
  cdc_task_details.running_tasks_count
    integer    Number of running tasks
  cdc_task_details.terminated_tasks_count
    integer    Number of terminated tasks.
  common_task_details.abnormal_tasks_count
    integer    Number of abnormal tasks.
  common_task_details.completed_tasks_count
    integer    Number of successful tasks.
  common_task_details.running_tasks_count
    integer    Number of running tasks
  common_task_details.terminated_tasks_count
    integer    Number of terminated tasks.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
