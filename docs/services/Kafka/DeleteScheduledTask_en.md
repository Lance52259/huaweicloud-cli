# DeleteScheduledTask

This API is used to delete a specified scheduled task. This operation can be performed only when the scheduled task is in the successful or canceled state.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/instances/{{instance_id}}/scheduled-tasks/{{task_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
```

## Examples

```bash
hcloud Kafka DeleteScheduledTask --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
