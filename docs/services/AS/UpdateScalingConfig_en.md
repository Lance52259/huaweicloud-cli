# UpdateScalingConfig

Modifying AS Configurations

- Service: AS (AS)
- API Version: v1
- Request: `PUT /autoscaling-api/v1/{{project_id}}/scaling_configuration/{{scaling_configuration_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_configuration_id
    required    string    path    -
  --instance_config.imageRef
    required    string    body    imageID
```

## Examples

```bash
hcloud AS UpdateScalingConfig --cli-profile=profileName --project_id=value --scaling_configuration_id=value --instance_config.imageRef=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
