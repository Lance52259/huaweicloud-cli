# ShowStatsConfigs

This API is used to query popular content statistics and Cloud Eye reporting configurations.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1/cdn/statistics/stats-configs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --config_type
    required    integer    query    **Definition**
    Configuration type.
    **Constraints**
    N/A
    **Range**
    - **0**: popular content statistics
    - **1**: Cloud Eye reporting
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records on each page in a pagination query.
    **Constraints**
    N/A
    **Range**
    1–1000
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Query offset.
    > Number of data records to skip for a query.
    
    **Constraints**
    N/A
    **Range**
    0–65535
    **Default Value**
    0
```

## Examples

```bash
hcloud CDN ShowStatsConfigs/v2 --cli-profile=profileName --config_type=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "config_info": {
        "ua": {
          "enable": true
        },
        "url": {
          "enable": true,
          "limit": 1000,
          "sort_by_code": true
        }
      },
      "config_type": 0,
      "resource_name": "all",
      "resource_type": "domain"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP default)

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
