# CreateWorkflowInstance

This API is used to create a workflow instance.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/{{workflow_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    Workflow ID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --action_type
    required    string    body    **Definition**
    Action type.
    - **workflow**: workflow
    
    **Constraints**
    N/A
    **Range**
    - workflow
    
    **Default Value**
    N/A
  --command_type
    required    string    body    **Definition**
    Commands used to operate a workflow instance.
    - **ActionInstanceRunCommand**: runs a workflow instance.
    
    **Constraints**
    N/A
    **Range**
    - ActionInstanceRunCommand
    
    **Default Value**
    N/A
  --action_id
    optional    string    body    **Definition**
    Workflow ID.
    **Constraints**
    N/A
  --action_instance_id
    optional    string    body    **Definition**
    Workflow instance ID.
    **Constraints**
    N/A
  --playbook_context.data_object.content.{*}
    optional    object    body    Workflow instance context.
  --playbook_context.data_object.dataclass.id
    optional    string    body    **Definition**
    Data class ID.
    **Range**
    N/A
  --playbook_context.data_object.dataclass.name
    optional    string    body    **Definition**
    Data class name.
    **Range**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateWorkflowInstance/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateWorkflowInstance/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action_id": "string",
    "action_instance_id": "string",
    "action_type": "workflow",
    "command_type": "ActionInstanceRunCommand",
    "playbook_context": {
      "data_object": {
        "content": {
          "{*}": "value"
        },
        "dataclass": {
          "id": "ab814b2dfab9fe8c0676587301a636d3",
          "name": "Name."
        }
      }
    }
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateWorkflowInstance/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  command_type
    string    **Definition**
    Commands used to operate a workflow instance.
    - **ActionInstanceRunCommand**: runs a workflow instance.
    
    **Constraints**
    N/A
    **Range**
    - ActionInstanceRunCommand
    
    **Default Value**
    N/A
  action_type
    string    **Definition**
    Action type.
    - **workflow**: workflow
    
    **Constraints**
    N/A
    **Range**
    - workflow
    
    **Default Value**
    N/A
  action_id
    string    **Definition**
    Workflow ID.
    **Constraints**
    N/A
  action_instance_id
    string    **Definition**
    Workflow instance ID.
    **Constraints**
    N/A
  playbook_context.data_object.content.{*}
    object    Workflow instance context.
  playbook_context.data_object.dataclass.id
    string    **Definition**
    Data class ID.
    **Range**
    N/A
  playbook_context.data_object.dataclass.name
    string    **Definition**
    Data class name.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action_id": "446255ce-XXXXXXXXXX-0b4931",
  "action_instance_id": "1111xxxxxxxxxxxxxx111",
  "action_type": "workflow",
  "command_type": "ActionInstanceRunCommand",
  "playbook_context": {
    "data_object": {
      "content": {
        "key": {},
        "name": {}
      },
      "dataclass": {
        "name": "Alert"
      }
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
