# ShowAutopilotFeatureGates

This API is used to obtain the feature gate status. 
> The URL for cluster management is in the format of https://Endpoint/uri. uri specifies the resource path for API access.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /autopilot/v3.1/feature-gates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CCE ShowAutopilotFeatureGates/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    **Definition**
    API type.
    **Constraints**
    The value cannot be changed.
    **Range**
    - **Configuration**
    
    **Default Value**
    N/A
  apiVersion
    string    **Definition**
    API version.
    **Constraints**
    The value cannot be changed.
    **Range**
    - **v3.1**
    
    **Default Value**
    N/A
  spec.{*}
    object    **Definition**
    Feature gate details.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v3.1",
  "kind": "Configuration",
  "spec": {
    "enableBilling": true
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
