# ShowDomainQuota

This API is used to query DNS resource quotas of a tenant. The resources include public zones, private zones, record sets, PTR records, custom lines, line groups, inbound endpoints, outbound endpoints, and endpoint rules.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2/quotamg/dns/quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    query    Tenant ID.
```

## Examples

```bash
hcloud DNS ShowDomainQuota --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.[N].quota_key
    string    **Definition**
    Resource type.
    **Range**
    - zone: Public zone quota
    - private_zone: Private zone quota
    - record_set: Record set quota
    - url_record: Explicit/implicit URL record set quota
    - ptr_record: PTR record quota
    - custom_line: Custom line quota
    - line_group: Line group quota
    - inbound_endpoint: Inbound endpoint quota
    - outbound_endpoint: Outbound endpoint quota
    - resolver_rule: Endpoint rule quota
  quotas.[N].quota_limit
    integer    Maximum resource quota.
  quotas.[N].used
    integer    Used resource quota.
  quotas.[N].unit
    string    Quota measurement unit. The value is fixed at **count**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": [
    {
      "quota_key": "zone",
      "quota_limit": 50,
      "unit": "count",
      "used": 30
    },
    {
      "quota_key": "record_set",
      "quota_limit": 500,
      "unit": "count",
      "used": 300
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
