# CreatePlaybookAction

This API is used to create a playbook workflow.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/versions/{{version_id}}/actions`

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
  --[N].action_id
    optional    string    body    Playbook workflow ID.
  --[N].action_type
    optional    string    body    **Definition**
    Action type. The options are as follows:
    - **AOP_WORKFLOW**: workflow.
    
    **Constraints**
    N/A
    **Range**
    - AOP_WORKFLOW
    
    **Default Value**
    AOP_WORKFLOW
  --[N].description
    optional    string    body    Description.
  --[N].name
    optional    string    body    Name.
  --[N].sort_order
    optional    string    body    Sorting method.
```

## Examples

1. Run `hcloud SecMaster CreatePlaybookAction/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreatePlaybookAction/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action_id": "value",
    "action_type": "value",
    "description": "value",
    "name": "value",
    "sort_order": "value"
  },
  "path": {
    "project_id": "value",
    "version_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreatePlaybookAction/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].id
    string    Playbook workflow ID.
  data.[N].name
    string    Workflow name.
  data.[N].description
    string    Description.
  data.[N].action_type
    string    **Definition**
    Action type.
    - **AOP_WORKFLOW**: workflow.
    
    **Constraints**
    N/A
    **Range**
    - AOP_WORKFLOW
    
    **Default Value**
    AOP_WORKFLOW
  data.[N].action_id
    string    Workflow ID.
  data.[N].playbook_id
    string    Playbook ID.
  data.[N].playbook_version_id
    string    Playbook version ID.
  data.[N].project_id
    string    Project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": 0,
  "data": [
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
