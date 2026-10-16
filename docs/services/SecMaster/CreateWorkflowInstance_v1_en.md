# CreateWorkflowInstance

This API is used to create a workflow instance.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/{{workflow_id}}/instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud SecMaster CreateWorkflowInstance/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateWorkflowInstance/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action_id": "value",
    "action_instance_id": "value",
    "action_type": "value",
    "command_type": "value",
    "playbook_context": {
      "data_object": {
        "content": {
          "{*}": "value"
        },
        "dataclass": {
          "id": "value",
          "name": "value"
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

```bash
hcloud SecMaster CreateWorkflowInstance/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
