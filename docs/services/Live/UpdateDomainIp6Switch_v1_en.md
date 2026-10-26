# UpdateDomainIp6Switch

Configuring the IPv6 Switch.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/domain/ipv6-switch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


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
