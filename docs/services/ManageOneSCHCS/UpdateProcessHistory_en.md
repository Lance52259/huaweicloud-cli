# UpdateProcessHistory

Update the external approval process history and result.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/approval/v3.0/adapter/processhistory`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --audit_result
    required    string    body    Indicates the approval result, when is_add parameters is false, the value can be pass, reject and rejectedAndClosed.
  --history.[N].comments
    required    string    body    Indicates the approval comment, which can contain 1 to 1024 characters.
  --history.[N].handle_time
    required    integer    body    Indicates the time (UTC) when the approval task is last approved, in milliseconds.
  --history.[N].handler_id
    required    string    body    Indicates the ID of the user who performs the current approval step. The value can contain 1 to 36 characters.
  --history.[N].handler_name
    required    string    body    Indicates the name of the user who performs the current approval step. The value can contain 1 to 256 characters.
  --history.[N].result
    required    string    body    Indicates the approval result, the value can be pass, reject and rejectedAndClosed.
  --is_add
    required    boolean    body    Whether incremental update, true means incremental update, false means full update.
  --task_id
    required    string    body    Indicates the instance ID of the approval process. The value can contain 1 to 36 characters.
  --approval_histories.[N].arrive_time
    optional    string    body    Indicates the time (UTC) when the approval process is handled. The value format is YYYYMMDDHHMMSS.
  --approval_histories.[N].attachments.[N].attachment_id
    optional    string    body    Attachment id
  --approval_histories.[N].attachments.[N].attachment_name
    optional    string    body    Attachment Name
  --approval_histories.[N].attachments.[N].delete_flag
    optional    boolean    body    Indicates whether the attachment is deleted.
  --approval_histories.[N].comments
    optional    string    body    Indicates the approval comments, which can contain 1 to 1024 characters.
  --approval_histories.[N].handle_time
    optional    string    body    Indicates the time (UTC) when the approval process is handled. The value format is YYYYMMDDHHMMSS.
  --approval_histories.[N].handler_id
    optional    string    body    Indicates the ID of the current approver, which can contain 1 to 36 characters.
  --approval_histories.[N].handler_name
    optional    string    body    Indicates the name of the current approver, which can contain 1 to 256 characters.
  --approval_histories.[N].id
    optional    string    body    Indicates the ID of a historical approval data record. The value can contain 1 to 36 characters.
  --approval_histories.[N].process_id
    optional    string    body    Indicates the ID of the approval process. The value can contain 1 to 64 characters.
  --approval_histories.[N].process_result
    optional    string    body    Indicates the approval result, which can contain 1 to 36 characters.
  --approval_histories.[N].process_step_id
    optional    integer    body    Indicates the number of the current approval step.
  --approval_histories.[N].task_define_id
    optional    string    body    Task ID defined in the model.
  --approval_histories.[N].task_id
    optional    string    body    Indicates the ID of the approval task. The value can contain 1 to 36 characters.
  --approval_histories.[N].task_name
    optional    string    body    task name.
  --approval_task.applicant_id
    optional    string    body    Indicates the ID of an applicant, which can contain 1 to 36 characters.
  --approval_task.applicant_name
    optional    string    body    Indicates the name of an applicant, which can contain 1 to 128 characters.
  --approval_task.approval_parameter_mode
    optional    string    body    Indicates contains approval parameter.
  --approval_task.attachment_params
    optional    string    body    Indicates the additional parameter.
  --approval_task.create_time
    optional    integer    body    Indicates the time (UTC) when an approval task is created, in milliseconds.
  --approval_task.current_handler_id
    optional    string    body    Indicates the ID of the user who performs the current approval step. The value can contain 1 to 36 characters.
  --approval_task.current_handler_name
    optional    string    body    Indicates the name of the user who performs the current approval step. The value can contain 1 to 128 characters.
  --approval_task.current_step_id
    optional    integer    body    Indicates the number of the current approval step.
  --approval_task.current_task_ids
    optional    string    body    Indicates the ID of current task in process engine.
  --approval_task.id
    optional    string    body    Indicates the ID of the approval task. The value can contain 1 to 36 characters.
  --approval_task.last_approv_time
    optional    integer    body    Indicates the time (UTC) when the approval task is last approved, in milliseconds.
  --approval_task.object_id
    optional    string    body    Indicates the ID of the approval object. The value can contain 1 to 36 characters.
  --approval_task.object_type
    optional    string    body    Indicates the type of the approval object. The value can contain 1 to 64 characters.
  --approval_task.operate_type
    optional    string    body    Indicates the operation type.
  --approval_task.process_engine_task_id
    optional    string    body    Indicates the ID of the workorder in process engine.
  --approval_task.process_id
    optional    string    body    Indicates the ID of the approval process. The value can contain 1 to 36 characters.
  --approval_task.process_instance_id
    optional    string    body    Indicates the ID of the approval process instance, which can contain 1 to 64 characters.
  --approval_task.process_type
    optional    string    body    Indicates the process type.
  --approval_task.region_id
    optional    string    body    The ID of region.
  --approval_task.service_type
    optional    string    body    Indicates the service type.
  --approval_task.status
    optional    string    body    Indicates the status of the approval task, which can contain 1 to 32 characters.
  --approval_task.task_define_ids
    optional    string    body    Task ID defined in the model.
  --history.[N].level
    optional    integer    body    Indicates the number of levels in the approval process. The value can between 0 and 100.
  --process_step_users.[N].approval_process_id
    optional    string    body    Indicates the ID of the approval process. The value can contain 1 to 36 characters.
  --process_step_users.[N].approval_user_id
    optional    string    body    Indicates the ID of an approver on the approval node.The value can contain 1 to 36 characters.
  --process_step_users.[N].approval_user_name
    optional    string    body    Indicates the name of an approver on the approval node.The value can contain 1 to 36 characters.
  --process_step_users.[N].create_time
    optional    integer    body    Indicates the approval process creation time (UTC), in millisecond.
  --process_step_users.[N].id
    optional    string    body    Indicates the ID of an approval node. The value can contain 1 to 36 characters.
  --process_step_users.[N].step_id
    optional    integer    body    Indicates the number of levels in the approval process. A maximum of five levels are supported. The value is an integer ranging from 1 to 5.
  --process_step_users.[N].task_name
    optional    string    body    task name.
  --process_step_users.[N].vdc_id
    optional    string    body    Indicates the ID of the VDC to which a user on an approval node belongs.
  --process_step_users.[N].vdc_name
    optional    string    body    Indicates the name of the VDC to which a user on an approval node belongs.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateProcessHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateProcessHistory --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "approval_histories": [
      {
        "arrive_time": "value",
        "attachments": [
          {
            "attachment_id": "value",
            "attachment_name": "value",
            "delete_flag": true
          }
        ],
        "comments": "value",
        "handle_time": "value",
        "handler_id": "value",
        "handler_name": "value",
        "id": "value",
        "process_id": "value",
        "process_result": "value",
        "process_step_id": 1,
        "task_define_id": "value",
        "task_id": "value",
        "task_name": "value"
      }
    ],
    "approval_task": {
      "applicant_id": "value",
      "applicant_name": "value",
      "approval_parameter_mode": "value",
      "attachment_params": "value",
      "create_time": 1,
      "current_handler_id": "value",
      "current_handler_name": "value",
      "current_step_id": 1,
      "current_task_ids": "value",
      "id": "value",
      "last_approv_time": 1,
      "object_id": "value",
      "object_type": "value",
      "operate_type": "value",
      "process_engine_task_id": "value",
      "process_id": "value",
      "process_instance_id": "value",
      "process_type": "value",
      "region_id": "value",
      "service_type": "value",
      "status": "value",
      "task_define_ids": "value"
    },
    "audit_result": "value",
    "history": [
      {
        "comments": "value",
        "handle_time": 1,
        "handler_id": "value",
        "handler_name": "value",
        "level": 1,
        "result": "value"
      }
    ],
    "is_add": true,
    "process_step_users": [
      {
        "approval_process_id": "value",
        "approval_user_id": "value",
        "approval_user_name": "value",
        "create_time": 1,
        "id": "value",
        "step_id": 1,
        "task_name": "value",
        "vdc_id": "value",
        "vdc_name": "value"
      }
    ],
    "task_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateProcessHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
