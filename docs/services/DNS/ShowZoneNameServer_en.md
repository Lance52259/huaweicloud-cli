# ShowZoneNameServer

This API is used to query the DNS server addresses of a domain name and those provided by Huawei Cloud.

**[Public zones are global resources. Select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. Select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2/public-zones/dns-servers/{{domain_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_name
    required    string    path    **Definition**
    Public zone to be queried.
    **Constraints**
    N/A
    **Value Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud DNS ShowZoneNameServer --cli-profile=profileName --domain_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  all_hw_dns
    boolean    **Definition**
    Check whether all DNS server addresses of the domain name are Huawei Cloud DNS server addresses.
    **Value Range**
    N/A
  include_hw_dns
    boolean    **Definition**
    Check whether a Huawei Cloud DNS server address is included.
    **Value Range**
    N/A
  dns_servers.[N]
    array<string>    **Definition**
    DNS server addresses.
    **Value Range**
    N/A
  expected_dns_servers.[N]
    array<string>    **Definition**
    The expected DNS server addresses.
    **Value Range**
    N/A
  domain_name
    string    **Definition**
    Public zone.
    **Value Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "all_hw_dns": true,
  "dns_servers": [],
  "domain_name": "example.com.",
  "expected_dns_servers": [],
  "include_hw_dns": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
