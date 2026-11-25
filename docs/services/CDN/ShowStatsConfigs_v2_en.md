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

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**
    Number of Analytics configurations.
    **Range**
    N/A
  data.[N].config_type
    integer    **Definition**
    Configuration type.
    **Range**
    - **0**: popular content statistics
    - **1**: Cloud Eye reporting
  data.[N].resource_type
    string    **Definition**
    Resource type.
    **Range**
    - **domain**: Domain name. Set **resource_name** to a domain name.
    - **account**: Account. Set **resource_name** to an account.
  data.[N].resource_name
    string    **Definition**
    Resource name.
    > Account or domain name
    
    **Constraints**
    N/A
    **Range**
    Separate domain names with commas (,).
  data.[N].config_info.url.enable
    boolean    **Definition**
    Configuration status.
    **Constraints**
    N/A
    **Range**
    - **true**: enabled
    - **false**: disabled
    
    **Default Value**
    N/A
  data.[N].config_info.url.limit
    integer    **Definition**
    Number of top entries for the specified metric to report in the popular content statistics.
    > For example, **top_url 100** or **top_url 1000**.
    
    **Constraints**
    N/A
    **Range**
    0-2000
    **Default Value**
    N/A
  data.[N].config_info.url.sort_by_code
    boolean    **Definition**
    Whether popular content statistics metrics can be reported broken down by status code.
    **Constraints**
    N/A
    **Range**
    - **true**: Popular content statistics metrics are reported broken down by status code.
    - **false**: Popular content statistics metrics are not reported broken down by status code.
    
    **Default Value**
    N/A
  data.[N].config_info.ua.enable
    boolean    **Definition**
    Configuration status.
    **Constraints**
    N/A
    **Range**
    - **true**: enabled
    - **false**: disabled
    
    **Default Value**
    N/A
```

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
