# ShowTagQuota

Querying tag quotas 

- Service: TMS (TMS)
- API Version: v1
- Request: `GET /v1.0/tms/quotas`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud TMS ShowTagQuota --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  quotas.[N].quota_key
    string    Specifies the quota key.
  quotas.[N].quota_limit
    integer    Specifies the quota value.
  quotas.[N].used
    integer    Specifies the quota used.
  quotas.[N].unit
    string    Specifies the unit.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": [
    {
      "quota_key": "predefine_tag",
      "quota_limit": 5000,
      "unit": "count",
      "used": 4
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
