# CreateCallbackWorkflow

This API is used to call back a flow.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/workflows/{{workflow_id}}/callback`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph CreateCallbackWorkflow --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph CreateCallbackWorkflow --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "error": "aaaa",
    "output": {
      "message": "success",
      "result": 200
    },
    "result": "success"
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph CreateCallbackWorkflow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
