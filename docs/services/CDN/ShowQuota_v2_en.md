# ShowQuota

This API is used to query the quotas for your account, including the quotas of domain names, files and directories to be refreshed, and files to be preheated.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/quota`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud CDN ShowQuota/v2 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  quotas.[N].quota_limit
    integer    **Definition**
    Quota limit.
    **Constraints**
    N/A
    **Range**
    N/A
  quotas.[N].type
    string    Quota type. Possible values:
    - **file_refresh**: file-level purge quota
    - **dir_refresh**: directory-level purge quota
    - **preheat**: prefetch quota
    - **domain**: domain name quota
    - **ip_filter**: IP address blacklist and whitelist quota
    - **browser_cache_rule**: browser cache rule quota
    - **http_response_header**: HTTP response header quota
    - **referer**: referer quota
    - **flexible_origin**: advanced origin quota
    - **flexible_origin_match_value**: content quota for advanced origins
    - **cache_rule**: cache rule quota
    - **custom_cache_key**: custom cache key quota
    - **custom_cache_key_match_value**: content quota for custom cache keys
    - **rule**: rules engine quota
    - **edge_function**: function stage quota
    - **origin_request_url_rewrite**: origin URL rewrite quota
    - **origin_request_header**: origin request header quota
    - **request_url_rewrite**: request URL rewrite quota
    - **access_area_filter**: geo-blocking quota
    - **request_limit_rules**: request rate limit quota
    - **rule_client_ip**: client IP address quota for request rate limiting
    - **user_agent**: user agent quota
  quotas.[N].used
    integer    **Definition**
    Used quota.
    **Constraints**
    N/A
    **Range**
    N/A
  quotas.[N].user_domain_id
    string    **Definition**
    Domain ID of the domain name's owner.
    **Constraints**
    N/A
    **Range**
    N/A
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
