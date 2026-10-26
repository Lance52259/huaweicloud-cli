# UpdateDomain

Updating Domain

- Service: AAD (AAD)
- API Version: v1
- Request: `PUT /v1/aad/protected-domains/{{domain_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    domain id
  --real_server_type
    optional    integer    body    the type of real server
  --real_servers
    optional    string    body    real servers
```

## Examples

```bash
hcloud AAD UpdateDomain/v1 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
