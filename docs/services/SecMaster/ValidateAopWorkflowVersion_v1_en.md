# ValidateAopWorkflowVersion

This API is used to verify a workflow version.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/validation`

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
  --aopworkflow_id
    required    string    body    **Definition**
    Workflow ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --mode
    required    string    body    **Definition**
    Workflow verification type.
    - **BASIC**: basic verification
    - **CIRCLE**: cycle verification
    - **APP_PARAMS**: parameter verification
    
    **Constraints**
    N/A
    **Range**
    - **BASIC**
    - **CIRCLE**
    - **APP_PARAMS**
    
    **Default Value**
    N/A
  --taskconfig
    required    string    body    **Definition**
    Parameters of the workflow topology.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --taskflow
    required    string    body    **Definition**
    Base64 code of the workflow topology.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ValidateAopWorkflowVersion/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ValidateAopWorkflowVersion/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "aopworkflow_id": "string",
    "mode": "BASIC",
    "taskconfig": "string",
    "taskflow": "string"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ValidateAopWorkflowVersion/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  data.mode
    string    **Definition**
    Workflow verification type.
    - **BASIC**: basic verification
    - **CIRCLE**: cycle verification
    - **APP_PARAMS**: parameter verification
    
    **Range**
    - BASIC
    - CIRCLE
    - APP_PARAMS
  data.result
    boolean    **Definition**
    Parameter verification result.
    - **true**: verification succeeded
    - **false**: verification failed
    
    **Range**
    - true
    - false
  data.detail
    string    **Definition**
    Parameter verification result description.
    **Range**
    N/A. If the verification fails, the failure cause will be provided.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "detail": "Pass",
    "mode": "CIRCLE",
    "result": true
  },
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
