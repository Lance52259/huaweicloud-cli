# ListShareCacheGroups

This API is used to list shared cache groups.
- A single tenant can call this API five times per second.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/configuration/share-cache-groups`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    **Definition**
    Number of records on each page during pagination query.
    **Constraints**
    N/A
    **Range**
    1 to 1,000.
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Query offset, indicating the number of data records to skip for query.
    **Constraints**
    N/A
    **Range**
    0 to 65,535.
    **Default Value**
    0
```

## Examples

```bash
hcloud CDN ListShareCacheGroups/v2 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "share_cache_groups": [
    {
      "create_time": 1000000000000,
      "group_name": "example",
      "id": "example***********************id",
      "primary_domain": "www.example.com",
      "share_cache_records": [
        {
          "domain_name": "www.example.com"
        },
        {
          "domain_name": "www.example.cn.com"
        }
      ]
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
