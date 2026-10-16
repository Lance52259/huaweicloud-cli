# DeletePlugin

This interface is used to delete a specified plugin.

- Service: CSS (CSS)
- API Version: v1
- Request: `DELETE /v1.0/{{projectId}}/clusters/{{clusterId}}/plugin/{{pluginId}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clusterId
    required    string    path    Specify the cluster ID of the cluster whose name is to be changed.
  --pluginId
    required    string    path    Specify the ID of the plugin to be deleted.
  --projectId
    required    string    path    Project ID. For details about how to obtain the project ID and name, see [Obtaining the Project ID and Name](css_03_0071.xml).
```

## Examples

```bash
hcloud CSS DeletePlugin/v1 --cli-profile=profileName --clusterId=value --pluginId=value --projectId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
