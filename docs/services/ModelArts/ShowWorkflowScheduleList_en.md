# ShowWorkflowScheduleList

This API is used to obtain the scheduling information about all workflows in a specified project.
This API is used when you need to view the scheduling configuration of all workflows in a project for task management and scheduling optimization. Before using this API, ensure that you have logged in and have the permission to view the scheduling information about workflows. The response message body contains the scheduling information of each workflow, such as the scheduling ID, scheduling time, and status. If you do not have the required permission or no workflow scheduling exists in the project, the API will return an error message or an empty list.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/workflows/{{workflow_id}}/schedules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    Workflow ID.
```

## Examples

```bash
hcloud ModelArts ShowWorkflowScheduleList --cli-profile=profileName --project_id=value --workflow_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  schedules.[N].type
    string    **Definition**: Type. Only **time** is supported.
    **Range**: N/A
  schedules.[N].content.{*}
    string    **Definition**: Content.
  schedules.[N].action
    string    **Definition**: Action. Only **run** is supported.
    **Range**: N/A
  schedules.[N].workflow_id
    string    **Definition**: Workflow ID.
    **Range**: N/A
  schedules.[N].user_id
    string    **Definition**: User ID.
    **Range**: N/A
  schedules.[N].enable
    boolean    **Definition**: Timing scheduling information.
    **Range**
    - **true**: enabled
    - **false**: disabled
  schedules.[N].uuid
    string    **Definition**: ID tag.
    **Range**: N/A
  schedules.[N].policies.on_failure
    string    **Definition**: Tag in the scheduling policy, which is triggered upon failure.
    **Range**: N/A
  schedules.[N].policies.on_running
    string    **Definition**: Tag in the scheduling policy, which is triggered when the job is running.
    **Range**: N/A
  schedules.[N].created_at
    string    **Definition**: Creation time.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "schedules": [
    {
      "action": "run",
      "content": {
        "cron": "4 0 10 * * zhu",
        "method": "fixed"
      },
      "created_at": "2025-10-16T19:13:44+08:00",
      "enable": true,
      "policies": {
        "on_failure": "retry",
        "on_running": "cancel"
      },
      "type": "time",
      "user_id": "7f734f075b77497986fb4fc624bb06dd",
      "uuid": "3a1f03cd-912c-410c-a0cf-c6645c9b3f4f",
      "workflow_id": "903aaa74-69fa-4e06-94b3-3c534cf5dcc0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
