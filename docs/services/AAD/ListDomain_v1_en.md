# ListDomain

Querying Domain List

- Service: AAD (AAD)
- API Version: v1
- Request: `GET /v1/aad/protected-domains`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud AAD ListDomain/v1 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    the number of domains
  items.[N].domain_id
    string    domain id
  items.[N].domain_name
    string    domain name
  items.[N].cname
    string    domain cname
  items.[N].protocol.[N]
    array<string>    domain protocol
  items.[N].real_server_type
    integer    the type of real server
  items.[N].real_servers
    string    real servers
  items.[N].waf_status
    integer    WAF status
  items.[N].enterprise_project_id
    string    enterprise project id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "items": [
    {
      "cname": "8bacXXXX73fd.huaweisafedns.cn",
      "domain_id": "0d3eXXXX6c42",
      "domain_name": "www.test2.com",
      "enterprise_project_id": "0",
      "protocol": [
        "HTTP"
      ],
      "real_server_type": 1,
      "real_servers": "*.test2.com",
      "waf_status": 1
    },
    {
      "cname": "1604XXXXc833.huaweisafedns.cn",
      "domain_id": "a115XXXXfafe",
      "domain_name": "test1.com",
      "enterprise_project_id": "51bcXXXX-XXXX-XXXX-XXXX-XXXXa06b",
      "protocol": [
        "HTTPS",
        "HTTP"
      ],
      "real_server_type": 1,
      "real_servers": "test1.com",
      "waf_status": 1
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
