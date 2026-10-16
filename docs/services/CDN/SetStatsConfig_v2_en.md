# SetStatsConfig

This API is used to set an Analytics configuration.

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1/cdn/statistics/stats-configs`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_name
    required    string    body    **Definition**
    Resource name.
    > Account or domain name
    
    **Constraints**
    N/A
    **Range**
    Separate multiple resource names with commas (,).
    **Default Value**
    N/A
  --resource_type
    required    string    body    **Definition**
    Resource type.
    **Constraints**
    N/A
    **Range**
    - **domain**: Domain name. Set **resource_name** to a domain name.
    - **account**: Account. Set **resource_name** to an account.
    **Default Value**
    N/A
  --config_info.ua.enable
    optional    boolean    body    **Definition**
    Configuration status.
    **Constraints**
    N/A
    **Range**
    - **true**: enabled
    - **false**: disabled
    **Default Value**
    N/A
  --config_info.url.enable
    optional    boolean    body    **Definition**
    Configuration status.
    **Constraints**
    N/A
    **Range**
    - **true**: enabled
    - **false**: disabled
    **Default Value**
    N/A
  --config_type
    optional    integer    body    **Definition**
    Configuration type.
    **Constraints**
    N/A
    **Range**
    - **0**: popular content statistics
    - **1**: Cloud Eye reporting
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud CDN SetStatsConfig/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN SetStatsConfig/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "config_info": {
      "ua": {
        "enable": true
      },
      "url": {
        "enable": true
      }
    },
    "config_type": 1,
    "resource_name": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud CDN SetStatsConfig/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP default)

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
