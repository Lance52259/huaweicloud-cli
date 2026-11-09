# ListPlaybookAuditLogs

Querying Review Logs of a Playbook Instance

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/instances/auditlogs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --limit
    required    integer    query    The maximum limit for a pagination query. The value starts from 1. The sum of limit and offset cannot exceed 10,000.
  --offset
    required    integer    query    Start position of a pagination query. The value starts from 0. The sum of limit and offset cannot exceed 10,000.
  --sort_dir
    optional    string    query    Sorting order.
  --sort_key
    optional    string    query    **Definition**
    Sorting field.
    - **start_time**: start time
    - **end_time**: end time
    
    **Constraints**
    N/A
    **Range**
    - start_time
    - end_time
    
    **Default Value**
    None.
  --action_id
    optional    string    body    Workflow ID.
  --action_name
    optional    string    body    Workflow name.
  --end_time
    optional    string    body    End time.
  --error_msg
    optional    string    body    Error message.
  --input
    optional    string    body    Input.
  --instance_id
    optional    string    body    Instance ID.
  --instance_type
    optional    string    body    Instance type. **AOP_WORKFLOW** for workflows, **SCRIPT** for scripts, and **PLAYBOOK** for playbooks.
  --log_level
    optional    string    body    Log level.
  --output
    optional    string    body    Output.
  --parent_instance_id
    optional    string    body    Instance ID of the parent node.
  --start_time
    optional    string    body    Start time.
  --status
    optional    string    body    Status. (**RUNNING**: Running; **FINISHED**: Successful; **FAILED**: Failed; **RETRYING**: Retrying; **TERMINATING**: Terminating; **TERMINATED**: Terminated)
  --trigger_type
    optional    string    body    Trigger type. **TIMER**: The playbook is triggered at a scheduled time; **EVENT**: The playbook is triggered by an event.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListPlaybookAuditLogs/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListPlaybookAuditLogs/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "action_name": "DisabledIp",
    "end_time": "2021-01-31T23:00:00Z",
    "error_msg": "error_msg",
    "input": "input",
    "instance_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "instance_type": "AOP_WORKFLOW, SCRIPT, PLAYBOOK, TASK, DEBUG",
    "log_level": "DEBUG INFO WARN",
    "output": "output",
    "parent_instance_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "start_time": "2021-01-30T23:00:00Z",
    "status": "CREATED, RUNNING, FINISHED, RETRYING, TERMINATING, TERMINATED, FAILED",
    "trigger_type": "DEBUG, TIMER, EVENT, MANUAL"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListPlaybookAuditLogs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total records.
  audit_logs.[N].instance_type
    string    Instance type. **AOP_WORKFLOW** for workflows, **SCRIPT** for scripts, and **PLAYBOOK** for playbooks.
  audit_logs.[N].action_id
    string    Workflow ID.
  audit_logs.[N].action_name
    string    Workflow name.
  audit_logs.[N].instance_id
    string    Instance ID.
  audit_logs.[N].parent_instance_id
    string    Instance ID of the parent node.
  audit_logs.[N].log_level
    string    Log level.
  audit_logs.[N].input
    string    Input.
  audit_logs.[N].output
    string    Output.
  audit_logs.[N].error_msg
    string    Error message.
  audit_logs.[N].start_time
    string    Start time.
  audit_logs.[N].end_time
    string    End time.
  audit_logs.[N].status
    string    Status. (**RUNNING**: Running; **FINISHED**: Successful; **FAILED**: Failed; **RETRYING**: Retrying; **TERMINATING**: Terminating; **TERMINATED**: Terminated)
  audit_logs.[N].trigger_type
    string    Trigger type. **TIMER**: The playbook is triggered at a scheduled time; **EVENT**: The playbook is triggered by an event.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "audit_logs": [
    {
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
