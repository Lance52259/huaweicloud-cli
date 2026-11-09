# StartWorkflowExecution

This API is used to execute a function flow asynchronously.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/workflows/{{workflow_id}}/executions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Create-Time
    optional    string    header    workflowRun task create time
  --X-WorkflowRun-ID
    optional    string    header    workflowRun id
  --X-WorkflowRun-MergeFnParameters
    optional    string    header    Combines the output of the previous node with the input of the next node into an input.
  --workflow_id
    required    string    path    Flow ID.
  --input
    required    object    body    Input parameters for function execution. You can use JSONPath for parameter mapping and specify the default value.
  --headers
    optional    object    body    Headers for function execution.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph StartWorkflowExecution --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph StartWorkflowExecution --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "headers": {
      "tenantId": "user1"
    },
    "input": {
      "arg1": "argument_1",
      "arg2": "argument_2"
    }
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
hcloud FunctionGraph StartWorkflowExecution --cli-profile=profileName --cli-jsonInput=request.json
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
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
