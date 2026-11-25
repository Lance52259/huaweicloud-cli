# DownloadRegionCarrierExcel

- This API is used to download a table of statistics by region and carrier.

- You can download metric data generated within the past 90 days.

- The time span cannot exceed 31 days.

- If the start time is 2022-10-24 00:00:00 and end time is 2022-10-25 00:00:00, the statistics in [2022-10-24 00:00:00, 2022-10-25 00:00:00) are obtained.

- The start time and end time must be timestamps in milliseconds. They must be both specified.

- A single tenant can call this API 10 times per minute.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/statistics/region-carrier-excel`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    required    string    query    **Definition**
    Domain name list.
    > If no data is available for a domain name within the query period, no information about the domain name is returned.
    
    **Constraints**
    You can query only domain names that have been added to CDN.
    **Range**
    - **all** indicates that all domain names are queried.
    - Multiple domain names must be separated by commas (,). For example, **www.test1.com,www.test2.com**.
    
    **Default Value**
    N/A
  --end_time
    required    integer    query    **Definition**
    End timestamp of the query.
    **Constraints**
    Both the start time and end time must be specified. The start time is inclusive and the end time is exclusive during query.
    **Range**
    - If **interval** is set to **300** (5 minutes), set **end_time** to a multiple of 5 minutes past the hour, for example, 1631240100000 (2021-09-10 10:15:00).
    - If **interval** is set to **3600** (1 hour), set **end_time** to the top of an hour, for example, 1631239200000 (2021-09-10 10:00:00).
    - If **interval** is set to **86400** (1 day), set **end_time** to 00:00:00 in GMT+08:00, for example, 1631203200000 (2021-09-10 00:00:00).
    
    **Default Value**
    N/A
  --excel_type
    required    string    query    Type of the statistics table. Currently, the following types are supported:
    - **excel_type_usage**: regional utilization statistics.
    - **excel_type_access**: regional access statistics.
    - **excel_type_region**: region distribution statistics.
    - **excel_type_carrier**: statistics by region and carrier.
    - **excel_type_country**: country and region statistics.
    - **excel_type_top_url**: top URL statistics.
  --start_time
    required    integer    query    **Definition**
    Start timestamp of the query.
    **Constraints**
    Both the start time and end time must be specified. The start time is inclusive and the end time is exclusive during query.
    **Range**
    - If **interval** is set to **300** (5 minutes), set **start_time** to a multiple of 5 minutes past the hour, for example, 1631240100000 (2021-09-10 10:15:00).
    - If **interval** is set to **3600** (1 hour), set **start_time** to the top of an hour, for example, 1631239200000 (2021-09-10 10:00:00).
    - If **interval** is set to **86400** (1 day), set **start_time** to 00:00:00 in GMT+08:00, for example, 1631203200000 (2021-09-10 00:00:00).
    
    **Default Value**
    N/A
  --carrier
    optional    string    query    - Carrier code.
    - This parameter cannot be set when region distribution statistics are accessed.
    - This parameter cannot be set when country and region statistics are queried.
    - This parameter cannot be set when top URL statistics are queried.
  --country
    optional    string    query    **Definition**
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
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID.
    > You can obtain the enterprise project ID by calling the **ListEnterpriseProject** API of EPS.
    
    **Constraints**
    - This parameter is valid only when the enterprise project function is enabled. It specifies the enterprise project to which the resource belongs.
    - This parameter is mandatory when you use an IAM user to call this API.
    
    **Range**
    **all**: all projects
    **Default Value**
    N/A
  --excel_language
    optional    string    query    **Definition**
    Language of the table to be created.
    **Constraints**
    N/A
    **Range**
    - **zh**: Chinese
    - **en**: English
    
    **Default Value**
    zh
  --interval
    optional    integer    query    **Definition**
    Query interval.
    **Constraints**
    - If the query time range is within one day, 5-minute and 1-hour intervals are supported.
    - If the query time range is within 7 days, 5-minute, 1-hour, and 1-day intervals are supported.
    - If the query time range is within 31 days, 1-hour and 1-day intervals are supported.
    
    **Range**
    - **300**: 5-minute sampling interval, in seconds
    - **3600**: 1-hour sampling interval, in seconds
    - **86400**: 1-day sampling interval, in seconds
    
    **Default Value**
    By default, the minimum interval supported for the specified query time range is used.
    > The minimum interval is 300 if the query time range is not greater than 7 days, and 3600 if the range is greater than 7 days.
  --region
    optional    string    query    - Region. This parameter is valid only when **country** is set to **cn** (China).
    - This parameter cannot be set when carrier statistics are queried.
    - This parameter cannot be set when country and region statistics are queried.
    - This parameter cannot be set when top URL statistics are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN DownloadRegionCarrierExcel/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN DownloadRegionCarrierExcel/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "carrier": "dianxin",
    "country": "cn",
    "domain_name": "www.test1.com",
    "end_time": 1,
    "enterprise_project_id": "all",
    "excel_language": "zh",
    "excel_type": "excel_type_region",
    "interval": 300,
    "region": "beijing",
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN DownloadRegionCarrierExcel/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
