# ListQuota

This API is used to query resource sharing quotas in the current account.

- Service: RAM (RAM)
- API Version: v1
- Request: `GET /v1/resource-shares/quotas`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
```

## Examples

```bash
hcloud RAM ListQuota --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    Quota type. resource_share indicates the number of resource shares allowed to be created by the current account; resource_association indicates the number of resources allowed to be associated with a resource share; principal_association indicates the number of principals allowed to be associated with a resource share; permission_association indicates the number of permissions allowed to be associated with a resource share; tag_association indicates the number of tags allowed to be associated with a resource share.
  quotas.resources.[N].quota
    integer    Total number of quotas.
  quotas.resources.[N].min
    integer    Minimum quota.
  quotas.resources.[N].max
    integer    Maximum quota.
  quotas.resources.[N].used
    integer    Used quotas.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "max": 1,
        "min": 0,
        "quota": 0,
        "type": "string",
        "used": 0
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
