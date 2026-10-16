# DeleteAutopilotAddonInstance

This API is used to delete an add-on instance.

- Service: CCE (CCE)
- API Version: v3
- Request: `DELETE /autopilot/v3/addons/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    Add-on instance ID
  --cluster_id
    optional    string    query    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
```

## Examples

```bash
hcloud CCE DeleteAutopilotAddonInstance/v3 --cli-profile=profileName --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"success"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
