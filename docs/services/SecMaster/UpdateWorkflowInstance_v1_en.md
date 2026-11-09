# UpdateWorkflowInstance

This API is used to update a workflow instance.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/instances/{{instance_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --command_type
    required    string    body    **Definition**
    Commands used to update a workflow instance.
    - **ActionInstanceTerminateCommand**: terminates a workflow instance.
    - **ActionInstanceRetryCommand**: retries a workflow instance.
    - **ActionInstanceDebugCommand**: updates the debugging result of a workflow instance.
    
    **Constraints**
    If **command_type** is set to **ActionInstanceDebugCommand**, **task_id** and **inputdataobject** are mandatory.
    **Range**
    - ActionInstanceTerminateCommand
    - ActionInstanceRetryCommand
    - ActionInstanceDebugCommand
    
    **Default Value**
    N/A
  --input_dataobject
    optional    string    body    **Definition**
    Debugging node parameter of the workflow instance to be updated.
    **Constraints**
    If **command_type** is set to **ActionInstanceDebugCommand**, this parameter is mandatory.
    **Range**
    N/A
    **Default Value**
    N/A
  --task_id
    optional    string    body    **Definition**
    Debugging node ID of the workflow instance to be updated.
    **Constraints**
    If **command_type** is set to **ActionInstanceDebugCommand**, this parameter is mandatory.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateWorkflowInstance/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateWorkflowInstance/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "command_type": "ActionInstanceTerminateCommand",
    "input_dataobject": "string",
    "task_id": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateWorkflowInstance/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    **Definition**
    Error code.
    **Range**
    N/A
  message
    string    **Definition**
    Error description.
    **Range**
    N/A
  success
    boolean    **Definition**
    Whether the request is successful.
    **Range**
    - **true**: successful
    - **false**: failed
  request_id
    string    **Definition**
    Request ID.
    **Constraints**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "message": "",
  "request_id": "",
  "success": true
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
