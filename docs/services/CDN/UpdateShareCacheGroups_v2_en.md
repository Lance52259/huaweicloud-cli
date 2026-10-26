# UpdateShareCacheGroups

This API is used to update a shared cache group.
- A single tenant can call this API five times per second.

- Service: CDN (CDN)
- API Version: v2
- Request: `PUT /v1.0/cdn/configuration/share-cache-groups/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    required    string    path    **Definition**
    Shared cache group ID, which can be obtained by calling the API for listing shared cache groups.
    **Constraints**
    N/A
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
hcloud CDN UpdateShareCacheGroups/v2 --cli-profile=profileName --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
