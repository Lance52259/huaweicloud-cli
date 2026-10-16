# DeleteSinkTask

This API is used to delete a dumping task.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/connectors/{{connector_id}}/sink-tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connector_id
    required    string    path    Instance dump ID.
    
    For details, see the data returned by the API for [querying an instance](ShowInstance.xml).
  --task_id
    required    string    path    Dumping task ID.
```

## Examples

```bash
hcloud Kafka DeleteSinkTask --cli-profile=profileName --project_id=value --connector_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
