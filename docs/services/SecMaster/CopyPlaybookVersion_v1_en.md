# CopyPlaybookVersion

Cloning a Playbook and Version (Offline Soon)

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/versions/{{version_id}}/clone`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --version_id
    required    string    path    Playbook version ID.
  --workspace_id
    required    string    path    Workspace ID.
  --name
    optional    string    body    Name.
```

## Examples

```bash
hcloud SecMaster CopyPlaybookVersion/v1 --cli-profile=profileName --project_id=value --version_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
