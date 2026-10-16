# UpdateScheduledTask

This API is used to modify a specified scheduled task.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/scheduled-tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --task_id
    required    string    path    **Definition**
    Scheduled task ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --execute_at
    optional    string    query    **Definition**
    Modifies the execution time of a scheduled task.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --status
    optional    string    query    **Definition**
    Modifies the status of a scheduled task.
    **Constraints**
    N/A
    **Range**
    - **CANCELLED**: The scheduled task is canceled.
    - **null**: The scheduled task is to be executed.
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud Kafka UpdateScheduledTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka UpdateScheduledTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "execute_at": "value",
    "status": "value"
  }
}
```

```bash
hcloud Kafka UpdateScheduledTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
