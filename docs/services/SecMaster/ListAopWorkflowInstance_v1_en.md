# ListAopWorkflowInstance

This API is used to query workflow instance list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --dataclass_id
    optional    string    query    **Definition**
    Data class ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --dataobject_id
    optional    string    query    **Definition**
    ID of the object that triggers the workflow.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --defence_id
    optional    string    query    **Definition**
    Defense layer ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --from_date
    optional    string    query    **Definition**
    Start time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --id
    optional    string    query    **Definition**
    Instance ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Data volume.
    **Constraints**
    1 to 100
    **Range**
    N/A
    **Default Value**
    10
  --name
    optional    string    query    **Definition**
    Instance name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset.
    **Constraints**
    0 to 10,000
    **Range**
    N/A
    **Default Value**
    0
  --playbook_id
    optional    string    query    **Definition**
    Playbook ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --sort_dir
    optional    string    query    **Definition**
    Sorting order.
    - **ASC**: ascending order
    - **DESC**: descending order
    
    **Constraints**
    N/A
    **Range**
    - **ASC**: ascending order
    - **DESC**: descending order
    
    **Default Value**
    DESC
  --sort_key
    optional    string    query    **Definition**
    Sorting field.
    - **create_time**: creation time
    - **update_time**: update time.
    
    **Constraints**
    N/A
    **Range**
    - **create_time**
    - **update_time**
    
    **Default Value**
    - **create_time**
  --status
    optional    string    query    **Definition**
    Workflow instance status.
    - **RUNNING**: being executed
    - **FAILED**: execution failed
    - **FINISHED**: execution finished
    - RETRYING: being retried
    - **TERMINATING**: being terminated
    - **TERMINATED**: terminated
    
    **Constraints**
    N/A
    **Range**
    - **RUNNING**
    - **FAILED**
    - **FINISHED**
    - **RETRYING**
    - **TERMINATING**
    - **TERMINATED**
    
    **Default Value**
    N/A
  --to_date
    optional    string    query    **Definition**
    End time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --trigger_type
    optional    string    query    **Definition**
    Trigger method.
    - **DEBUG**: triggered by debugging
    - **TIMER**: triggered periodically
    - **EVENT**: triggered by an incident
    - **MANUAL**: manually triggered
    
    **Constraints**
    N/A
    **Range**
    - DEBUG
    - TIMER
    - EVENT
    - MANUAL
    
    **Default Value**
    N/A
  --workflow_id
    optional    string    query    **Definition**
    Workflow ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListAopWorkflowInstance/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListAopWorkflowInstance/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "dataclass_id": "value",
    "dataobject_id": "value",
    "defence_id": "value",
    "from_date": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "playbook_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "to_date": "value",
    "trigger_type": "value",
    "workflow_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListAopWorkflowInstance/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    **Definition**
    Number of workflow instances.
    **Constraints**
    N/A
  instances.[N].id
    string    **Definition**
    Workflow instance ID.
    **Constraints**
    N/A
  instances.[N].name
    string    **Definition**
    Workflow instance name.
    **Constraints**
    N/A
  instances.[N].workflow.id
    string    **Definition**
    Workflow ID.
    **Constraints**
    N/A
  instances.[N].workflow.name
    string    **Definition**
    Workflow name in Chinese.
    **Constraints**
    N/A
  instances.[N].workflow.name_en
    string    **Definition**
    Workflow name in English.
    **Constraints**
    N/A
  instances.[N].workflow.version
    string    **Definition**
    Workflow version.
    **Constraints**
    N/A
  instances.[N].workflow.version_id
    string    **Definition**
    Workflow version ID.
    **Constraints**
    N/A
  instances.[N].dataclass.en_name
    string    **Definition**
    Data class name in English.
    **Constraints**
    N/A
  instances.[N].dataclass.id
    string    **Definition**
    Data class ID.
    **Constraints**
    N/A
  instances.[N].dataclass.name
    string    **Definition**
    Data class name in Chinese.
    **Constraints**
    N/A
  instances.[N].playbook.en_name
    string    **Definition**
    Playbook name in English.
    **Constraints**
    N/A
  instances.[N].playbook.id
    string    **Definition**
    Playbook ID.
    **Constraints**
    N/A
  instances.[N].playbook.name
    string    **Definition**
    Playbook name.
    **Constraints**
    N/A
  instances.[N].trigger_type
    string    **Definition**
    Trigger method.
    **Range**
    - **DEBUG**: triggered by debugging
    - **TIMER**: triggered periodically
    - **EVENT**: triggered by an incident
    - **MANUAL**: manually triggered
  instances.[N].status
    string    **Definition**
    Workflow instance status.
    **Range**
    - **RUNNING**: being executed
    - **FAILED**: execution failed
    - **FINISHED**: execution finished
    - RETRYING: being retried
    - **TERMINATING**: being terminated
    - **TERMINATED**: terminated
  instances.[N].start_time
    string    **Definition**
    Start time.
    **Constraints**
    N/A
  instances.[N].end_time
    string    **Definition**
    End time.
    **Constraints**
    N/A
  instances.[N].retry_count
    integer    **Definition**
    Number of workflow instance retries.
    **Constraints**
    N/A
  instances.[N].defense_id
    string    **Definition**
    Defense layer ID.
    **Constraints**
    N/A
  instances.[N].dataobject_id
    string    **Definition**
    Data object ID.
    **Constraints**
    N/A
  instances.[N].topology.audit_logs.[N].instance_type
    string    **Definition**
    Node instance type of the workflow topology.
    **Range**
    - TASK
  instances.[N].topology.audit_logs.[N].action_id
    string    **Definition**
    Node ID of the workflow topology.
    **Range**
    N/A
  instances.[N].topology.audit_logs.[N].action_name
    string    **Definition**
    Node name of the workflow topology.
    **Range**
    N/A
  instances.[N].topology.audit_logs.[N].start_time
    string    **Definition**
    Node start time of the workflow topology.
    **Range**
    - N/A
  instances.[N].topology.audit_logs.[N].end_time
    string    **Definition**
    Node end time of the workflow topology.
    **Range**
    - N/A
  instances.[N].topology.audit_logs.[N].error_msg
    string    **Definition**
    Node error information of the workflow topology.
    **Range**
    - N/A
  instances.[N].topology.audit_logs.[N].input
    string    **Definition**
    Node input information of the workflow topology.
    **Range**
    - N/A
  instances.[N].topology.audit_logs.[N].output
    string    **Definition**
    Node output information of the workflow topology.
    **Range**
    - N/A
  instances.[N].topology.audit_logs.[N].parent_instance_id
    string    **Definition**
    Parent instance ID of the workflow topology.
    **Range**
    - N/A
  instances.[N].topology.audit_logs.[N].status
    string    **Definition**
    Node status of the workflow topology.
    **Range**
    - **RUNNING**: being executed
    - **FAILED**: execution failed
    - **FINISHED**: execution finished
  instances.[N].topology.audit_logs.[N].succeed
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
  "count": 1,
  "instances": [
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
  ]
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
