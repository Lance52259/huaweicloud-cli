# ShowAopWorkflowInstance

This API is used to query the details of a workflow instance.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/instances/{{instance_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Workflow instance ID.
    **Constraints**
    N/A
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --show_topology
    optional    boolean    query    **Definition**
    Whether to query the workflow topology information.
    - **true**: query.
    - **false**: not to query.
    
    **Constraints**
    N/A
    **Range**
    - **true**
    - **false**
    
    **Default Value**
    **false**
```

## Examples

```bash
hcloud SecMaster ShowAopWorkflowInstance/v1 --cli-profile=profileName --project_id=value --instance_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Workflow instance ID.
    **Constraints**
    N/A
  name
    string    **Definition**
    Workflow instance name.
    **Constraints**
    N/A
  workflow.id
    string    **Definition**
    Workflow ID.
    **Constraints**
    N/A
  workflow.name
    string    **Definition**
    Workflow name in Chinese.
    **Constraints**
    N/A
  workflow.name_en
    string    **Definition**
    Workflow name in English.
    **Constraints**
    N/A
  workflow.version
    string    **Definition**
    Workflow version.
    **Constraints**
    N/A
  workflow.version_id
    string    **Definition**
    Workflow version ID.
    **Constraints**
    N/A
  dataclass.en_name
    string    **Definition**
    Data class name in English.
    **Constraints**
    N/A
  dataclass.id
    string    **Definition**
    Data class ID.
    **Constraints**
    N/A
  dataclass.name
    string    **Definition**
    Data class name in Chinese.
    **Constraints**
    N/A
  playbook.en_name
    string    **Definition**
    Playbook name in English.
    **Constraints**
    N/A
  playbook.id
    string    **Definition**
    Playbook ID.
    **Constraints**
    N/A
  playbook.name
    string    **Definition**
    Playbook name.
    **Constraints**
    N/A
  trigger_type
    string    **Definition**
    Trigger method.
    **Range**
    - **DEBUG**: triggered by debugging
    - **TIMER**: triggered periodically
    - **EVENT**: triggered by an incident
    - **MANUAL**: manually triggered
  status
    string    **Definition**
    Workflow instance status.
    **Range**
    - **RUNNING**: being executed
    - **FAILED**: execution failed
    - **FINISHED**: execution finished
    - RETRYING: being retried
    - **TERMINATING**: being terminated
    - **TERMINATED**: terminated
  start_time
    string    **Definition**
    Start time.
    **Constraints**
    N/A
  end_time
    string    **Definition**
    End time.
    **Constraints**
    N/A
  retry_count
    integer    **Definition**
    Number of workflow instance retries.
    **Constraints**
    N/A
  defense_id
    string    **Definition**
    Defense layer ID.
    **Constraints**
    N/A
  dataobject_id
    string    **Definition**
    Data object ID.
    **Constraints**
    N/A
  topology.audit_logs.[N].instance_type
    string    **Definition**
    Node instance type of the workflow topology.
    **Range**
    - TASK
  topology.audit_logs.[N].action_id
    string    **Definition**
    Node ID of the workflow topology.
    **Range**
    N/A
  topology.audit_logs.[N].action_name
    string    **Definition**
    Node name of the workflow topology.
    **Range**
    N/A
  topology.audit_logs.[N].start_time
    string    **Definition**
    Node start time of the workflow topology.
    **Range**
    - N/A
  topology.audit_logs.[N].end_time
    string    **Definition**
    Node end time of the workflow topology.
    **Range**
    - N/A
  topology.audit_logs.[N].error_msg
    string    **Definition**
    Node error information of the workflow topology.
    **Range**
    - N/A
  topology.audit_logs.[N].input
    string    **Definition**
    Node input information of the workflow topology.
    **Range**
    - N/A
  topology.audit_logs.[N].output
    string    **Definition**
    Node output information of the workflow topology.
    **Range**
    - N/A
  topology.audit_logs.[N].parent_instance_id
    string    **Definition**
    Parent instance ID of the workflow topology.
    **Range**
    - N/A
  topology.audit_logs.[N].status
    string    **Definition**
    Node status of the workflow topology.
    **Range**
    - **RUNNING**: being executed
    - **FAILED**: execution failed
    - **FINISHED**: execution finished
  topology.audit_logs.[N].succeed
    boolean    **Definition**
    Whether the node in the workflow topology is successful.
    **Range**
    - **true**: successful.
    - **false**: failed
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dataclass": {
    "id": "e410ae50-43fa-343e-807a-a2a9edb8018e",
    "name": "Alert"
  },
  "dataobject_id": "2462e8c3-e393-4af9-93b6-fe424c0b4e39",
  "defense_id": "",
  "end_time": "2025-07-18T15:11:04.577Z+0800",
  "id": "8eed56de-7aaf-4732-baaf-46c1bb11dc8f",
  "name": "ZFGJZDGB-20250718151103",
  "playbook": {
    "id": "3e966553-f53d-3d87-835e-7697e353876a",
    "name": "Automatic closing of repeated alerts"
  },
  "retry_count": 0,
  "start_time": "2025-07-18T15:11:03.000Z+0800",
  "status": "FINISHED",
  "trigger_type": "EVENT",
  "workflow": {
    "id": "4a6fe02f-b4b4-3b5f-8a11-6f22229e18db",
    "name": "Automatic closing of repeated alerts",
    "version": "v1",
    "version_id": "9f436a38-5c82-312b-aaba-b91a48e99086"
  }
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
