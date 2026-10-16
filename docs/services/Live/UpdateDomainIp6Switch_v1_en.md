# UpdateDomainIp6Switch

Configuring the IPv6 Switch.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/domain/ipv6-switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain
    required    string    body    Domain name.
  --is_ipv6
    optional    boolean    body    Indicates whether to enable IPv6. The options are as follows: true: enabled; false: disabled.
```

## Examples

```bash
hcloud Live UpdateDomainIp6Switch/v1 --cli-profile=profileName --project_id=value --domain=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
