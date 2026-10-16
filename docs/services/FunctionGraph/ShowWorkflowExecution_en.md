# ShowWorkflowExecution

This API is used to query a specified instance of a function flow.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/workflows/{{workflow_id}}/executions/{{execution_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Get-Workflow-Full-History-Data
    optional    boolean    header    Whether to obtain the complete flow execution output.
  --execution_id
    required    string    path    Flow instance ID.
  --workflow_id
    required    string    path    Flow ID.
```

## Examples

```bash
hcloud FunctionGraph ShowWorkflowExecution --cli-profile=profileName --project_id=value --execution_id=value --workflow_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  workflow_id
    string    Flow ID.
  workflow_urn
    string    Flow URN. Format:urn:fss:<region_id>:<project_id>:workflow:\<package\>:<workflow_name>:\<version\>Currently, package and version can only be set to default and latest, respectively.
  execution_id
    string    Flow instance ID.
  status
    string    Flow instance execution status.
  headers
    object    Headers for function execution.
  input
    object    Input parameters for function execution.
  output
    object    Function execution result.
  begin_time
    string    Flow instance creation time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  end_time
    string    Flow instance end time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  last_update_time
    string    Flow instance last update time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  created_by
    string    Flow instance creator.
  node_execution_details.[N].node_id
    string    Flow node ID.
  node_execution_details.[N].node_name
    string    Flow node name.
  node_execution_details.[N].execution_id
    string    Flow node execution record ID.
  node_execution_details.[N].executions.[N].status
    string    Flow node execution status.
  node_execution_details.[N].executions.[N].input
    object    Input parameters for function execution.
  node_execution_details.[N].executions.[N].output
    object    Function execution result.
  node_execution_details.[N].executions.[N].begin_time
    integer    Node start time (UTC), precise to milliseconds.
  node_execution_details.[N].executions.[N].end_time
    integer    Node end time (UTC), precise to milliseconds.
  node_execution_details.[N].executions.[N].error_message
    object    Error message. This parameter has a value only when the node execution fails.
  node_execution_details.[N].executions.[N].request_id
    string    Flow node request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
