# SwitchSecondLevelMonitoring

Enables or disables second-level monitoring for a specified instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/monitoring-by-seconds/switch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID.
  --enabled
    required    boolean    body    Indicates whether to enable second-level monitoring.
    The value true indicates that the function is enabled, and the value false indicates that the function is disabled.
```

## Examples

```bash
hcloud DDS SwitchSecondLevelMonitoring --cli-profile=profileName --project_id=value --instance_id=value --enabled=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
