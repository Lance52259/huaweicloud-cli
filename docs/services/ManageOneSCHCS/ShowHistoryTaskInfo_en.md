# ShowHistoryTaskInfo

This interface is used to query the implementation progress of an instance application task.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vapp/v3.0/history-tasks/{{history_task_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --history_task_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowHistoryTaskInfo --cli-profile=profileName --history_task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "entity_detail": {
    "id": "Stack Id",
    "name": "Stack Name",
    "outputs Template output information": {
      "output1": "XXX",
      "output2": "XXX"
    },
    "resources": [
      {
        "id": "UUID-001",
        "name": "ECS-001",
        "regionId": "cn-01",
        "type": "ECS"
      },
      {
        "id": "UUID-001",
        "name": "vapp-001",
        "regionId": "cn-01",
        "type": "dedicated_service //If the stack is reported, the data is available."
      }
    ]
  },
  "error_code": "XXXX",
  "fail_reason": {
    "en-us": "Description of the error cause in English.",
    "zh-cn": "Description of the error cause in Chinese."
  },
  "status": "failed",
  "sub_tasks": [
    {
      "begin_time": "2020-12-19T09:38:28.492Z",
      "end_time": "2020-12-19T09:38:50.042Z",
      "entity_detail": {
        "id": "Stack Id",
        "name": "Stack Name",
        "outputs Template output information": {
          "output1": "XXX",
          "output2": "XXX"
        },
        "resources": [
          {
            "id": "UUID-001",
            "name": "ECS-001",
            "regionId": "cn-01",
            "type": "ECS"
          }
        ]
      },
      "error_code": null,
      "fail_reason If the operation fails, the failure cause is returned.": {
        "en-us": "Description of the error cause in English.",
        "zh-cn": "Description of the error cause in Chinese."
      },
      "status": "SUCCESS|FAILED|partialSuccessed",
      "task_id": "uuid",
      "task_type": "CREATE_STACK"
    }
  ],
  "task_id": "8e543144-5545-4582-903f-197614278209",
  "task_type": "CREATE_STACK"
}
```

## Common Error Codes

No built-in error code data for this service.
