# UpdateScheduledTask

Update ScheduledTask

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/schedule/task/{{task_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --task_id
    required    string    path    ID of ScheduledTask
  --associated_task_id
    required    string    body    Associated task ID(Script /Job ID)
  --associated_task_name
    required    string    body    Associated task name(Script /Job name)
  --associated_task_type
    required    string    body    Type of the associated task.
  --enable_approve
    required    boolean    body    Enable manual review of writing to the DB
  --enable_message_notification
    required    boolean    body    Enable message notification or not
  --input_param.{*}
    required    string    body    Execution parameter. The value is a JSON string
  --name
    required    string    body    Task Name
  --risk_level
    required    string    body    Risk Level
  --target_instances.[N].order_no
    required    integer    body    Step No.
  --target_instances.[N].target_selection
    required    string    body    Target selection mode,Enum：ALL,MANUAL, NONE
  --task_type
    required    string    body    Task Type
  --trigger_time.policy
    required    string    body    Strategy
  --trigger_time.time_zone
    required    string    body    Time Zone
  --version_no
    required    string    body    Version
  --agency_name
    optional    string    body    Agency Name
  --associated_task_enterprise_project_id
    optional    string    body    Enterprise Project Id of the associated task
  --associated_task_name_en
    optional    string    body    Associated task name(Script/Job name)
  --enterprise_project_id
    optional    string    body    Enterprise Project Id
  --message_notification.notification_endpoint_type
    optional    string    body    Notification object type.
  --message_notification.policy
    optional    string    body    Notification Policy
  --message_notification.protocol
    optional    string    body    Notification Channel
  --message_notification.recipients
    optional    string    body    Message Recipient
  --message_notification.schedule_role_id
    optional    string    body    Typography role ID
  --message_notification.schedule_scene_id
    optional    string    body    Typography scenario ID
  --reviewer_notification.notification_endpoint_type
    optional    string    body    Notification object type.
  --reviewer_notification.policy
    optional    string    body    Notification Policy
  --reviewer_notification.protocol
    optional    string    body    Notification Channel
  --reviewer_notification.recipients
    optional    string    body    Message Recipient
  --reviewer_notification.schedule_role_id
    optional    string    body    Typography role ID
  --reviewer_notification.schedule_scene_id
    optional    string    body    Typography scenario ID
  --reviewer_user_name
    optional    string    body    Reviewer Name
  --runbook_instance_mode
    optional    string    body    Job Instance Mode
  --target_instances.[N].batch_strategy
    optional    string    body    Instance batching policy(AUTO_BATCH,MANUAL_BATCH,NONE)
  --target_instances.[N].target_instances
    optional    string    body    Instance information
  --target_instances.[N].target_resource.app_name
    optional    string    body    Application Name(Hierarchical relationships are separated by periods (.).)
  --target_instances.[N].target_resource.id
    optional    string    body    Resource ID
  --target_instances.[N].target_resource.params.[N].key
    optional    string    body    Parameter Name
  --target_instances.[N].target_resource.params.[N].value
    optional    string    body    Parameter Value
  --target_instances.[N].target_resource.region_id
    optional    string    body    region（Associate an application with a region.）
  --target_instances.[N].target_resource.type
    optional    string    body    Resource Type(REGION, APPLICATION)
  --ticket_infos.[N].scope_id
    optional    string    body    region id
  --ticket_infos.[N].target_id
    optional    string    body    Application ID associated with Order No.4
  --ticket_infos.[N].ticket_id
    optional    string    body    Order No.4 ID
  --ticket_infos.[N].ticket_type
    optional    string    body    Type of NO.4 Order,Optional,CHANGE/INCIDENT/ALARM/WARROOM
  --trigger_time.cron
    optional    string    body    Cron Expressions
  --trigger_time.period
    optional    string    body    List of specific weekdays for periodic execution. Separated by commas (,). For example, Sunday is 1 and Monday is 2
  --trigger_time.periodic_scheduled_time
    optional    string    body    Periodic execution time, 00:00:00 every day
  --trigger_time.scheduled_close_time
    optional    integer    body    Deadline timestamp of scheduled task rule
  --trigger_time.single_scheduled_time
    optional    integer    body    Execution timestamp for a single execution
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC UpdateScheduledTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateScheduledTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_name": "string",
    "associated_task_enterprise_project_id": "string",
    "associated_task_id": "Customization",
    "associated_task_name": "string",
    "associated_task_name_en": "string",
    "associated_task_type": "COMMUNAL",
    "enable_approve": true,
    "enable_message_notification": true,
    "enterprise_project_id": "string",
    "input_param": {
      "{*}": "value"
    },
    "message_notification": {
      "notification_endpoint_type": "USER",
      "policy": "START_EXECUTION",
      "protocol": "DEFAULT",
      "recipients": "string",
      "schedule_role_id": "string",
      "schedule_scene_id": "string"
    },
    "name": "patch_scan_job",
    "reviewer_notification": {
      "notification_endpoint_type": "USER",
      "policy": "START_EXECUTION",
      "protocol": "DEFAULT",
      "recipients": "string",
      "schedule_role_id": "string",
      "schedule_scene_id": "string"
    },
    "reviewer_user_name": "string",
    "risk_level": "HIGH",
    "runbook_instance_mode": "SAME",
    "target_instances": [
      {
        "batch_strategy": "AUTO_BATCH",
        "order_no": 0,
        "target_instances": "string",
        "target_resource": {
          "app_name": "COC-CDR.COC-CDR_component.Group 01",
          "id": "cn-north-7",
          "params": [
            {
              "key": "name",
              "value": "Lucy"
            }
          ],
          "region_id": "cn-north-7",
          "type": "region"
        },
        "target_selection": "ALL"
      }
    ],
    "task_type": "RUNBOOK",
    "ticket_infos": [
      {
        "scope_id": "cn-north-7",
        "target_id": "64db3cb747c26529355eb32f",
        "ticket_id": "CM202405221739540119523656",
        "ticket_type": "CHANGE"
      }
    ],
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
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC UpdateScheduledTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
