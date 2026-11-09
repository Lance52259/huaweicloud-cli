# UpdatePlaybookVersion

This API is used to update a playbook version.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/versions/{{version_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --version_id
    required    string    path    Playbook version ID.
  --workspace_id
    required    string    path    Workspace ID.
  --action_strategy
    optional    string    body    Execution policy. Currently, only asynchronous concurrent execution is supported. The corresponding value is **ASYNC**.
  --actions.[N].action_id
    optional    string    body    Playbook workflow ID.
  --actions.[N].action_type
    optional    string    body    **Definition**
    Action type. The options are as follows:
    - **AOP_WORKFLOW**: workflow.
    
    **Constraints**
    N/A
    **Range**
    - AOP_WORKFLOW
    
    **Default Value**
    AOP_WORKFLOW
  --actions.[N].description
    optional    string    body    Description.
  --actions.[N].name
    optional    string    body    Name.
  --actions.[N].sort_order
    optional    string    body    Sorting method.
  --dataclass_id
    optional    string    body    Data class ID.
  --dataobject_create
    optional    boolean    body    Whether to trigger a playbook when a data object is created.
  --dataobject_delete
    optional    boolean    body    Whether to trigger a playbook when a data object is deleted.
  --dataobject_update
    optional    boolean    body    Whether to trigger a playbook when a data object is updated.
  --description
    optional    string    body    Description.
  --enabled
    optional    boolean    body    Whether to activate. (**false**: Not activated; **true**: Activated)
  --playbook_id
    optional    string    body    Playbook ID.
  --rule.rule.conditions.[N].data.[N]
    optional    array<string>    body    Condition expression data.
  --rule.rule.conditions.[N].detail
    optional    string    body    Condition details.
  --rule.rule.conditions.[N].name
    optional    string    body    Condition name.
  --rule.rule.cron
    optional    string    body    Cron expression (scheduled task). This parameter is mandatory for timer-triggered playbooks.
  --rule.rule.end_time
    optional    string    body    End time of a scheduled task. This parameter is mandatory for timer-triggered playbooks.
  --rule.rule.end_type
    optional    string    body    **Definition**
    Playbook execution end type.
    - **FOREVER**: executed forever.
    - **CUSTOM**: ended at a custom time.
    
    **Constraints**
    This parameter is mandatory for timer-triggered playbooks.
    **Range**
    - FOREVER
    - CUSTOM
    
    **Default Value**
    None.
  --rule.rule.execution_type
    optional    string    body    **Definition**
    Execution queue type.
    - **PARALLEL**: The new task is executed concurrently with the previous task.
    - **SERIAL_WAIT**: No new task is initiated.
    
    **Constraints**
    This parameter is mandatory for timer-triggered playbooks.
    **Range**
    - PARALLEL
    - SERIAL_WAIT
    
    **Default Value**
    None.
  --rule.rule.expression_type
    optional    string    body    **Definition**
    Expression type.
    - **common**: common expression
    
    **Constraints**
    This parameter is mandatory for event-triggered playbooks.
    **Range**
    - common
    
    **Default Value**
    common
  --rule.rule.logics.[N]
    optional    array<string>    body    Expression type. The default value is **common**. This parameter is mandatory for event-triggered playbooks.
  --rule.rule.only_once
    optional    boolean    body    Whether to execute it only once. This parameter is mandatory for timer-triggered playbooks.
  --rule.rule.repeat_range
    optional    string    body    Execution time: 2021-01-30T23:00:00Z+0800. This parameter is mandatory for timer-triggered playbooks.
  --rule.rule.schedule_type
    optional    string    body    **Definition**
    Scheduled repetition type (second; hour; day; week).
    - **second**
    - **hour**
    - **day**
    - **week**
    
    **Constraints**
    This parameter is mandatory for timer-triggered playbooks.
    **Range**
    - second
    - hour
    - day
    - week
    
    **Default Value**
    None.
  --rule.rule.start_time
    optional    string    body    Scheduled start time. This parameter is mandatory for timer-triggered playbooks.
  --rule.rule.start_type
    optional    string    body    **Definition**
    Playbook execution start type.
    - **IMMEDIATELY**: executed immediately after creation.
    - **CUSTOM**: executed at a custom time.
    
    **Constraints**
    This parameter is mandatory for timer-triggered playbooks.
    **Range**
    - IMMEDIATELY
    - CUSTOM
    
    **Default Value**
    None.
  --rule_enable
    optional    boolean    body    Whether to enable the trigger condition filter.
  --rule_id
    optional    string    body    Rule ID.
  --status
    optional    string    body    Status (**APPROVING**: Being reviewed; **EDITING**: Being edited; **UNPASSED**: Rejected; **Published**: Released)
  --trigger_type
    optional    string    body    Trigger method. **EVENT**: Triggered by incidents; **TIMER**: Triggered as scheduled.
  --workspace_id
    optional    string    body    Workspace ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdatePlaybookVersion/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdatePlaybookVersion/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action_strategy": "ASYNC",
    "actions": [
      {
        "action_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "action_type": "AOP_WORKFLOW",
        "description": "This is a description.",
        "name": "Name.",
        "sort_order": "string"
      }
    ],
    "dataclass_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "dataobject_create": true,
    "dataobject_delete": true,
    "dataobject_update": true,
    "description": "This is a description.",
    "enabled": true,
    "playbook_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "rule": {
      "rule": {
        "conditions": [
          {
            "data": [
              {}
            ],
            "detail": "Funcion : XXX",
            "name": "logic1"
          }
        ],
        "cron": "*/5 * * * * ?",
        "end_time": "2021-01-30T23:00:00Z+0800",
        "end_type": "FOREVER",
        "execution_type": "PARALLEL",
        "expression_type": "common",
        "logics": [
          {}
        ],
        "only_once": false,
        "repeat_range": "2021-01-30T23:00:00Z+0800~2021-01-30T23:00:00Z+0800",
        "schedule_type": "second",
        "start_time": "2021-01-30T23:00:00Z+0800",
        "start_type": "IMMEDIATELY"
      }
    },
    "rule_enable": true,
    "rule_id": "4185bbd2-9d18-4362-92cb-46df0b24fe4e",
    "status": "UNPASSED",
    "trigger_type": "event",
    "workspace_id": "string"
  },
  "path": {
    "project_id": "value",
    "version_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdatePlaybookVersion/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  data.id
    string    Playbook version ID.
  data.description
    string    Description.
  data.create_time
    string    Creation time.
  data.update_time
    string    Update time.
  data.project_id
    string    Project ID.
  data.creator_id
    string    Creator ID.
  data.modifier_id
    string    ID of the editor.
  data.playbook_id
    string    Playbook ID.
  data.version
    string    Version No.
  data.enabled
    boolean    Enable or not.
    **true**: Enabled
    **false**: Disabled
  data.status
    string    Playbook version status. Options: **Editing**, **APPROVING**, **UNPASSED**, and **PUBLISHED**
  data.action_strategy
    string    Execution policy. Currently, only asynchronous concurrent execution is supported. The corresponding value is **ASYNC**.
  data.actions.[N].id
    string    Playbook workflow ID.
  data.actions.[N].name
    string    Workflow name.
  data.actions.[N].description
    string    Description.
  data.actions.[N].action_type
    string    **Definition**
    Action type.
    - **AOP_WORKFLOW**: workflow.
    
    **Constraints**
    N/A
    **Range**
    - AOP_WORKFLOW
    
    **Default Value**
    AOP_WORKFLOW
  data.actions.[N].action_id
    string    Workflow ID.
  data.actions.[N].playbook_id
    string    Playbook ID.
  data.actions.[N].playbook_version_id
    string    Playbook version ID.
  data.actions.[N].project_id
    string    Project ID.
  data.rule_enable
    boolean    Whether to enable the trigger condition filter.
  data.rules.id
    string    Rule ID.
  data.rules.project_id
    string    Project ID.
  data.rules.rule
    string    Trigger rules.
  data.dataclass_id
    string    Data class ID.
  data.trigger_type
    string    How the playbook is triggered. Options: **EVENT** and **TIMER**
  data.dataobject_create
    boolean    Whether to trigger a playbook when a data object is created.
  data.dataobject_update
    boolean    Whether to trigger a playbook when a data object is updated.
  data.dataobject_delete
    boolean    Whether to trigger a playbook when a data object is deleted.
  data.version_type
    integer    Version type (**0**: draft; **1**: released).
  data.rule_id
    string    Filter rule ID.
  data.dataclass_name
    string    Data class name.
  data.approve_name
    string    Reviewer.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": 0,
  "data": {
    "action_strategy": "sync",
    "actions": [
      {
        "action_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "action_type": "Workflow",
        "description": "This is a description.",
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "name": "name",
        "playbook_id": "string",
        "playbook_version_id": "string",
        "project_id": "string"
      }
    ],
    "approve_name": "string",
    "create_time": "2021-01-30T23:00:00Z+0800",
    "creator_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "dataclass_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "dataclass_name": "string",
    "dataobject_create": true,
    "dataobject_delete": true,
    "dataobject_update": true,
    "description": "This is a description.",
    "enabled": true,
    "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "modifier_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "playbook_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "rule_enable": true,
    "rule_id": "string",
    "rules": {
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "rule": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
    },
    "status": "editing",
    "trigger_type": "event",
    "update_time": "2021-01-30T23:00:00Z+0800",
    "version": "v1.1.1",
    "version_type": 1
  },
  "message": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
