# SwitchSecondLevelMonitoring

This API is used to enable or disable monitoring by 5s for an instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/monitoring-by-seconds/switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
    To obtain the value, call the API for querying instances and details.
    If no instance is available, call the API for creating an instance to create one.
  --enabled
    required    boolean    body    Whether second-level monitoring is enabled
    - true: enabled
    - false: disabled
```

## Examples

```bash
hcloud GaussDBforNoSQL SwitchSecondLevelMonitoring --cli-profile=profileName --project_id=value --instance_id=value --enabled=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
