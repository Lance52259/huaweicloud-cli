# ListExecutionLabels

The List Workflow Execution Labels API is used to query all labels associated with the execution records of a specified workflow.
This API is applicable when users need to view the label information of workflow execution records for classification, filtering, or statistical analysis. Before calling this API, users must be logged in and have permission to view workflow execution records. The response body contains all labels of the specified workflow execution records. If the user does not have the required permission or the specified workflow does not exist, the API returns the corresponding error information.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/workflows/{{workflow_id}}/executions/labels`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    Workflow ID.
```

## Examples

```bash
hcloud ModelArts ListExecutionLabels --cli-profile=profileName --project_id=value --workflow_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N]
    array<string>    **Description**: Array of labels.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  "label",
  "label2"
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
