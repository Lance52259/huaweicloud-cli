# CreateExportTask

This API is used to create an asynchronous statistics export task. CDR data and top URL statistics can be exported.

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1/cdn/statistics/export-tasks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --action
    optional    string    body    **Definition**
    Type of the data to be exported.
    **Constraints**
    N/A
    **Range**
    - **reports_detail**: basic CDR data
    - **top_url_detail**: top URL data
    - **top_ua_detail**: top user agent data
    - **top_referer_detail**: top referer data
    - **top_ip_detail**: top IP data
    - **isp_detail**: carrier data
    - **top_path_detail**: top path data
    - **uv**: UV data
    
    **Default Value**
    N/A
  --country
    optional    string    body    **Definition**
    Country and region codes.
    **Constraints**
    - Do not pass this parameter when carrier statistics are queried.
    - Do not pass this parameter when top URL (top_url) statistics are queried.
    - Set this parameter to **cn** (China) when regional statistics are queried.
    
    **Range**
    - Multiple values must be separated with commas (,).
    - **all** indicates all options. For details, see the appendix.
    
    **Default Value**
    N/A
  --domain_name
    optional    string    body    **Definition**
    List of subscribed domain names.
    > Multiple domain names are allowed.
    
    **Constraints**
    N/A
    **Range**
    - Multiple domain names must be separated with commas (,).
    - If this parameter is set to **all**, operations reports are subscribed for all domain names under the account.
    
    **Default Value**
    N/A
  --end_time
    optional    integer    body    **Definition**
    Export end time.
    **Constraints**
    N/A
    **Range**
    The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
    **Default Value**
    N/A
  --group_by
    optional    string    body    **Definition**
    Data grouping method.
    **Constraints**
    N/A
    **Range**
    **domain**: by domain name
    **Default Value**
    Data is not grouped by default.
  --interval
    optional    integer    body    **Definition**
    Query interval.
    **Constraints**
    If the export time range exceeds 90 days, only the 1-hour interval (3600 seconds) is supported.
    **Range**
    - **300**: 5-minute sampling interval, in seconds
    - **3600**: 1-hour sampling interval, in seconds
    
    **Default Value**
    N/A
  --isp
    optional    string    body    **Definition**
    Carrier name.
    > If the IP address location is unknown, **null** is returned for this field.
    
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --language
    optional    string    body    **Definition**
    Language
    **Constraints**
    N/A
    **Range**
    - **zh**: Chinese
    - **en**: English
    
    **Default Value**
    zh
  --province
    optional    string    body    **Definition**
    Province code.
    **Constraints**
    This parameter is valid only when **country** is set to **cn** (China).
    **Range**
    - Use **all** to represent all options. For details, see the appendix.
    
    **Default Value**
    N/A
  --service_area
    optional    string    body    **Definition**
    Service area.
    **Constraints**
    If the service area is the Chinese mainland or global, the acceleration domain name must be licensed by the MIIT.
    **Range**
    - **mainland_china**: Chinese mainland
    - **outside_mainland_china**: outside the Chinese mainland
    - **global**: global
    
    **Default Value**
    - **mainland_china**: Chinese mainland
  --start_time
    optional    integer    body    **Definition**
    Export start time.
    **Constraints**
    N/A
    **Range**
    The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
    **Default Value**
    N/A
  --stat_type
    optional    string    body    **Definition**
    Metric type.
    **Constraints**
    N/A
    **Range**
    - **flux**: traffic
    - **req_num**: number of requests
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN CreateExportTask/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN CreateExportTask/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "reports_detail",
    "country": "cn",
    "domain_name": "doupic.com,cdn-1.com,statistics-design-1.com,statistics-design-2.com",
    "end_time": 1677772800,
    "group_by": "domain",
    "interval": 300,
    "isp": "dianxin",
    "language": "dianxin",
    "province": "beijing,shanxi,neimenggu",
    "service_area": "mainland_china",
    "start_time": 1677600000,
    "stat_type": "flux"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN CreateExportTask/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
