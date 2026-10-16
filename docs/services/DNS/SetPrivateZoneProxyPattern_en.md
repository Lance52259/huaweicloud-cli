# SetPrivateZoneProxyPattern

This API is used to enable or disable the recursive resolution proxy of subdomains after a private zone is created.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2/zones/{{zone_id}}/actions/set-proxy-pattern`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --zone_id
    required    string    path    **Definition**
    Zone ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --proxy_pattern
    required    string    body    **Definition**
    Status of the recursive resolution proxy mode for subdomain names of private zones
    **Constraints**
    N/A
    **Range**
    - **AUTHORITY**: The recursive resolution proxy is disabled for the zone.
    - **RECURSIVE**: The recursive resolution proxy is enabled for the zone.
    
    **Default Value**
    N/A
```

## Examples

```bash
hcloud DNS SetPrivateZoneProxyPattern --cli-profile=profileName --zone_id=value --proxy_pattern=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
