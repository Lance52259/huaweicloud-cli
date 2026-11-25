# CreateShareCacheGroups

This API is used to configure a shared cache group with a primary domain name to share its cache with other domain names. This improves the cache hit ratio.
- A domain name can be added to a shared cache group only when Query Parameters is set to Ignore all or Retain all in its cache rules.
- An account can have up to 500 shared cache groups.
- A single tenant can call this API five times per second.

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1.0/cdn/configuration/share-cache-groups`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_name
    optional    string    body    **Definition**
    Shared cache group name.
    **Constraints**
    N/A
    **Range**
    - Enter 1 to 128 characters.
    - The following special characters are not supported: %&=?$"<>
    
    **Default Value**
    N/A
  --primary_domain
    optional    string    body    **Definition**
    Primary domain name of the shared cache group, which is used as the core domain name for cache sharing. Other domain names in the group share the cache of the primary domain name.
    **Constraints**
    Only one primary domain name is allowed.
    **Range**
    N/A
    **Default Value**
    N/A
  --share_cache_records.[N].domain_name
    optional    string    body    **Definition**
    Associated domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CDN CreateShareCacheGroups/v2 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
