# ShowScheduledTask

Get ScheduledTask info by id

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/schedule/task/{{task_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    ID of ScheduledTask
```

## Examples

```bash
hcloud COC ShowScheduledTask --cli-profile=profileName --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Task ID
  enterprise_project_id
    string    Enterprise Task ID
  name
    string    Task Name
  agency_name
    string    Agency Name
  trigger_time.time_zone
    string    Time Zone
  trigger_time.policy
    string    Strategy
  trigger_time.single_scheduled_time
    integer    Execution timestamp for a single execution
  trigger_time.periodic_scheduled_time
    string    Periodic execution time, 00:00:00 every day
  trigger_time.period
    string    List of specific weekdays for periodic execution. Separated by commas (,). For example, Sunday is 1 and Monday is 2
  trigger_time.cron
    string    Cron Expressions
  trigger_time.scheduled_close_time
    integer    Deadline timestamp of scheduled task rule
  version_no
    string    Version No
  task_type
    object    Task Type
  associated_task_id
    string    Associated Task ID(Script/Job ID)
  associated_task_name
    string    Associated Task Name(Script/Job Name)
  associated_task_name_en
    string    Associated Task English Name(Script/Job English Name)
  associated_task_type
    string    Associated Task Type
  runbook_instance_mode
    string    Runbook Instance Mode
  risk_level
    string    Risk Level
  input_param
    string    Execute parameter with a value of JSON string
  enable_approve
    boolean    Enable manual review for writing DB or not
  reviewer_notification.policy
    string    Notification Policy
  reviewer_notification.notification_endpoint_type
    string    Notification object type.
  reviewer_notification.schedule_scene_id
    string    Typography scenario ID
  reviewer_notification.schedule_role_id
    string    Typography role ID
  reviewer_notification.recipients
    string    Message Recipient
  reviewer_notification.protocol
    string    Notification Channel
  created_user_name
    string    Creator Nickname
  reviewer_user_name
    string    Reviewer Nickname
  approve_status
    object    Approve Status
  approve_comments
    string    Approve Comments
  target_instances
    string    JSON string of the target instances
  enable_message_notification
    boolean    Enable message notification or not
  message_notification.policy
    string    Notification Policy
  message_notification.notification_endpoint_type
    string    Notification object type.
  message_notification.schedule_scene_id
    string    Typography scenario ID
  message_notification.schedule_role_id
    string    Typography role ID
  message_notification.recipients
    string    Message Recipient
  message_notification.protocol
    string    Notification Channel
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agency_name": "string",
  "approve_comments": "string",
  "approve_status": {},
  "associated_task_id": "string",
  "associated_task_name": "string",
  "associated_task_name_en": "string",
  "associated_task_type": null,
  "created_user_name": "string",
  "enable_approve": true,
  "enable_message_notification": true,
  "enterprise_project_id": "string",
  "id": "string",
  "input_param": "string",
  "message_notification": {
    "notification_endpoint_type": "USER",
    "policy": "START_EXECUTION",
    "protocol": "DEFAULT",
    "recipients": "string",
    "schedule_role_id": "string",
    "schedule_scene_id": "string"
  },
  "name": "string",
  "reviewer_notification": {
    "notification_endpoint_type": "USER",
    "policy": "START_EXECUTION",
    "protocol": "DEFAULT",
    "recipients": "string",
    "schedule_role_id": "string",
    "schedule_scene_id": "string"
  },
  "reviewer_user_name": "string",
  "risk_level": "string",
  "runbook_instance_mode": "string",
  "target_instances": "string",
  "task_type": {},
  "trigger_time": {
    "cron": "0 15 10 ? * *",
    "period": "1,2,3,5,6",
    "periodic_scheduled_time": "00:00:00",
    "policy": "PERIODIC",
    "scheduled_close_time": 1683772662000,
    "single_scheduled_time": 1683772662000,
    "time_zone": "string"
  },
  "version_no": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
