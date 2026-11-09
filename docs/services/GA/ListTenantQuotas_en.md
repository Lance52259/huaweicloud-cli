# ListTenantQuotas

This API is used to query the quota list.

- Service: GA (GA)
- API Version: v1
- Request: `GET /v1/{{domain_id}}/ga/quotas`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    The tenant ID.
```

## Examples

```bash
hcloud GA ListTenantQuotas --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    The quota ID.
  quotas.resources.[N].min
    integer    The minimum quota threshold.
  quotas.resources.[N].max
    integer    The maximum quota threshold.
  quotas.resources.[N].quota
    integer    The quota.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "max": 1,
        "min": 1,
        "quota": 20,
        "type": "accelerator_per_tenant"
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
