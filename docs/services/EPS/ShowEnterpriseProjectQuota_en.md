# ShowEnterpriseProjectQuota

This API is used to query the enterprise project quota.

- Service: EPS (EPS)
- API Version: v1
- Request: `GET /v1.0/enterprise-projects/quotas`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud EPS ShowEnterpriseProjectQuota --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].quota
    integer    Total quota.
  quotas.resources.[N].type
    string    Resource type.
  quotas.resources.[N].used
    integer    Used quota.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 100,
        "type": "enterprise_project",
        "used": 3
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
