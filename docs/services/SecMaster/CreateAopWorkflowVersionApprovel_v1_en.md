# CreateAopWorkflowVersionApprovel

This API is used to review a workflow version.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/versions/{{version_id}}/approval`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --version_id
    required    string    path    **Definition**
    Workflow version ID.
    **Range**
    N/A
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --content
    required    string    body    **Definition**
    Workflow review comments.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --result
    required    string    body    **Definition**
    Workflow review result.
    - **PASS**: passed
    - **UN_PASS** rejected
    
    **Constraints**
    N/A
    **Range**
    - PASS
    - UN_PASS
    
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud SecMaster CreateAopWorkflowVersionApprovel/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateAopWorkflowVersionApprovel/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "content": "value",
    "result": "value"
  },
  "path": {
    "project_id": "value",
    "version_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateAopWorkflowVersionApprovel/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Response message.
  data.result
    string    **Definition**
    Workflow review result.
    - **PASS**: passed
    - **UN_PASS** rejected
    
    **Constraints**
    N/A
    **Range**
    - PASS
    - UN_PASS
    
    **Default Value**
    N/A
  data.content
    string    **Definition**
    Workflow review comments.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "content": "reject reason",
    "result": "UN_PASS"
  },
  "message": ""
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
