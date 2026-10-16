# UpdateSinkTaskQuota

This API is used to modify dumping task quotas.

You can call this API to increase the dumping task quota for instances created before September 2022. For instances created in September 2022 or later, the dumping task quota is already the maximum by default. An error is reported when you call this API to modify the dumping task quota, because the dumping task quota cannot be reduced.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/connectors/{{connector_id}}/sink-tasks`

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
  --sink_max_tasks
    required    integer    body    Total number of dumping tasks.
```

## Examples

```bash
hcloud Kafka UpdateSinkTaskQuota --cli-profile=profileName --project_id=value --connector_id=value --sink_max_tasks=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
