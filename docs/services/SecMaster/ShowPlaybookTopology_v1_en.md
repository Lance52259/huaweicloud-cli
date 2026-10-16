# ShowPlaybookTopology

Querying the Playbook Topology

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/instances/{{instance_id}}/topology`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Playbook instance ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ShowPlaybookTopology/v1 --cli-profile=profileName --project_id=value --instance_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  action_instances.[N].action.id
    string    Playbook workflow ID.
  action_instances.[N].action.name
    string    Workflow name.
  action_instances.[N].action.description
    string    Description.
  action_instances.[N].action.action_type
    string    **Definition**
    Action type.
    - **AOP_WORKFLOW**: workflow.
    
    **Constraints**
    N/A
    **Range**
    - AOP_WORKFLOW
    
    **Default Value**
    AOP_WORKFLOW
  action_instances.[N].action.action_id
    string    Workflow ID.
  action_instances.[N].action.playbook_id
    string    Playbook ID.
  action_instances.[N].action.playbook_version_id
    string    Playbook version ID.
  action_instances.[N].action.project_id
    string    Project ID.
  action_instances.[N].instance_log.instance_type
    string    Instance type. **AOP_WORKFLOW** for workflows, **SCRIPT** for scripts, and **PLAYBOOK** for playbooks.
  action_instances.[N].instance_log.action_id
    string    Workflow ID.
  action_instances.[N].instance_log.action_name
    string    Workflow name.
  action_instances.[N].instance_log.instance_id
    string    Instance ID.
  action_instances.[N].instance_log.parent_instance_id
    string    Instance ID of the parent node.
  action_instances.[N].instance_log.log_level
    string    Log level.
  action_instances.[N].instance_log.input
    string    Input.
  action_instances.[N].instance_log.output
    string    Output.
  action_instances.[N].instance_log.error_msg
    string    Error message.
  action_instances.[N].instance_log.start_time
    string    Start time.
  action_instances.[N].instance_log.end_time
    string    End time.
  action_instances.[N].instance_log.status
    string    Status. (**RUNNING**: Running; **FINISHED**: Successful; **FAILED**: Failed; **RETRYING**: Retrying; **TERMINATING**: Terminating; **TERMINATED**: Terminated)
  action_instances.[N].instance_log.trigger_type
    string    Trigger type. **TIMER**: The playbook is triggered at a scheduled time; **EVENT**: The playbook is triggered by an event.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action_instances": [
    {
      "action": {
        "action_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "action_type": "Workflow",
        "description": "This is a description.",
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "name": "name",
        "playbook_id": "string",
        "playbook_version_id": "string",
        "project_id": "string"
      },
      "instance_log": {
        "action_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "action_name": "DisabledIp",
        "end_time": "2021-01-31T23:00:00Z",
        "error_msg": "error_msg",
        "input": "This is an input.",
        "instance_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "instance_type": "APP, AOP_WORKFLOW, SCRIPT, PLAYBOOK, TASK, DEBUG",
        "log_level": "DEBUG INFO WARN",
        "output": "This is an output.",
        "parent_instance_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "start_time": "2021-01-30T23:00:00Z",
        "status": "CREATED, RUNNING, FINISHED, RETRYING, TERMINATING, TERMINATED, FAILED",
        "trigger_type": "DEBUG, TIMER, EVENT, MANUAL"
      }
    }
  ],
  "count": 41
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
