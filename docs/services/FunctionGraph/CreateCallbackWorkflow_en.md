# CreateCallbackWorkflow

This API is used to call back a flow.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/workflows/{{workflow_id}}/callback`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Workflow-Run-Id
    required    string    header    workflow run id
  --X-Workflow-State-Id
    required    string    header    workflow state id
  --workflow_id
    required    string    path    Flow ID.
  --output
    required    object    body    Flow execution result in JSON format. This parameter has a value only when the status is success.
  --result
    required    string    body    Execution result.
  --error
    optional    string    body    Error information.
```

## Examples

1. Run `hcloud FunctionGraph CreateCallbackWorkflow --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph CreateCallbackWorkflow --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "error": "value",
    "output": "value",
    "result": "value"
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  }
}
```

```bash
hcloud FunctionGraph CreateCallbackWorkflow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  execution_id
    string    Error code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "execution_id": "48aff955-ea10-4ffd-b426-190bc192dc13"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
