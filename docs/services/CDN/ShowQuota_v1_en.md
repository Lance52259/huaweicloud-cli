# ShowQuota

This API is used to query the quotas for your account, including the quotas of domain names, files and directories to be refreshed, and files to be preheated.

- Service: CDN (CDN)
- API Version: v1
- Request: `GET /v1.0/cdn/quota`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CDN ShowQuota/v1 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.[N].quota_limit
    integer    Specifies the quota.
  quotas.[N].type
    string    Specifies the quota type.
  quotas.[N].used
    integer    Specifies the used amount of the quota.
  quotas.[N].user_domain_id
    string    Specifies the domain ID of the domain name's owner.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": [
    {
      "quota_limit": 2000,
      "type": "file_refresh",
      "used": 0,
      "user_domain_id": "0b672************************ae0"
    },
    {
      "quota_limit": 2000,
      "type": "dir_refresh",
      "used": 0,
      "user_domain_id": "0b672************************ae0"
    },
    {
      "quota_limit": 1000,
      "type": "preheat",
      "used": 0,
      "user_domain_id": "0b672************************ae0"
    },
    {
      "quota_limit": 100,
      "type": "domain",
      "used": 4,
      "user_domain_id": "0b672************************ae0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
