# StartSyncWorkflowExecution

This API is used to execute a function flow synchronously. It is supported only for express flows.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/workflows/{{workflow_id}}/sync-executions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    Flow ID.
  --input
    required    object    body    Input parameters for function execution. You can use JSONPath for parameter mapping and specify the default value.
  --headers
    optional    object    body    Headers for function execution.
```

## Examples

1. Run `hcloud FunctionGraph StartSyncWorkflowExecution --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph StartSyncWorkflowExecution --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "headers": "value",
    "input": "value"
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  }
}
```

```bash
hcloud FunctionGraph StartSyncWorkflowExecution --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  execution_id
    string    Flow instance ID.
  status
    string    Flow execution status.
  output
    object    Flow execution result, in JSON format. This parameter has a value only when status is success.
  errors.[N].node_id
    string    Flow node ID.
  errors.[N].error_message
    string    Error details.
  errors.[N].begin_time
    string    Flow instance creation time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  errors.[N].end_time
    string    Flow instance end time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  begin_time
    string    Flow instance creation time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  end_time
    string    Flow instance end time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
