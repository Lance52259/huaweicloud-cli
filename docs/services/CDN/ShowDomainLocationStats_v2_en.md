# ShowDomainLocationStats

This API is used to query the summary or detailed statistics of a domain name. You can query statistics by domain name, country/region, province, and carrier. You can query metrics such as the bandwidth, traffic, request count, and HTTP status codes of a domain name.
- You can query data within the past 90 days.
- You can query up to five metrics each time.
- You can query up to 20 domain names each time.
- The start time and end time must be both specified in milliseconds. They form a left-closed, right-open range and must align exactly with the specified query interval. For example, if the query interval is 5 minutes, the start time and end time must be exact multiples of 5 minutes, such as 0, 5, 10, and 15 minutes past the hour. If the time points do not match the query interval, the query may return unexpected results. The start time is used to represent a time segment. For example, if the start time 2019-01-24 20:15:00 and the query interval is 5 minutes, the statistics within [20:15:00, 20:20:00) will be covered.
- Traffic metrics are measured in bytes, bandwidth metrics in bit/s, and request and status code metrics in counts. You can query regional, carrier-specific statistics of specific metrics for specific domain names.
- A single tenant can call this API 15 times per second.
- When **action** is set to **location_detail** and **stat_type** is set to **req_num**, you can calculate the QPS based on the returned value of the API. The formula is as follows: QPS = Number of requests within a single query interval/Query interval.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/statistics/domain-location-stats`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --action
    required    string    query    **Definition**
    Type of data to be queried.
    **Constraints**
    N/A
    **Range**
    - **location_summary**: summary data
    - **location_detail**: detailed data
    **Default Value**
    N/A
  --domain_name
    required    string    query    **Definition**
    Domain name list.
    > If no data is available for a domain name within the query period, no information about the domain name is returned.
    
    **Constraints**
    You can query only domain names that have been added to CDN.
    **Range**
    - **all** indicates that all domain names are queried.
    - Use commas (,) to separate multiple domain names, for example, **www.test1.com,www.test2.com**.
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
  --stat_type
    required    string    query    **Definition**
    - Metric type.
    **Constraints**
    N/A
    **Range**
    - Network resource consumption statistics:
      - **bw**: bandwidth
      - **flux**: traffic
    - Access statistics:
      - **req_num**: number of requests
    - HTTP status code statistics (composite metrics):
      - **http_code_2xx**: status codes 2*xx*
      - **http_code_3xx**: status codes 3*xx*
      - **http_code_4xx**: status codes 4*xx*
      - **http_code_5xx**: status codes 5*xx*
      - **status_code_2xx**: details of status codes 2*xx*
      - **status_code_3xx**: details of status codes 3*xx*
      - **status_code_4xx**: details of status codes 4*xx*
      - **status_code_5xx**: details of status codes 5*xx*
    **Default Value**
    N/A
  --country
    optional    string    query    **Definition**
    Country and region codes.
    **Constraints**
    - Do not pass this parameter when carrier statistics are queried.
    - Do not pass this parameter when top URL (top_url) statistics are queried.
    - Set this parameter to **cn** (China) when regional statistics are queried.
    
    **Range**
    - Separate multiple values with commas (,).
    - Use **all** to represent all options. For details, see the appendix.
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
  --group_by
    optional    string    query    **Definition**
    Data grouping method.
    **Constraints**
    N/A
    **Range**
    - Separate multiple values with commas (,).
    - **domain**: by domain name
    - **country**: by country and region
    - **province**: by province
    - **isp**: by carrier
    **Default Value**
    Data is not grouped by default.
  --interval
    optional    integer    query    **Definition**
    Query interval.
    **Constraints**
    - If the query time range is within one day, 5-minute and 1-hour intervals are supported.
    - If the query time range is within 7 days, 5-minute, 1-hour, and 1-day intervals are supported.
    - If the query time range is within 31 days, 1-hour, and 1-day intervals are supported.
    
    **Range**
    - **300**: 5-minute sampling interval, in seconds
    - **3600**: 1-hour sampling interval, in seconds
    - **86400**: 1-day sampling interval, in seconds
    **Default Value**
    By default, the minimum interval supported for the specified query time range is used.
    > The minimum interval is 300 if the query time range is not greater than 7 days, and 3600 if the range is greater than 7 days.
  --ip_version
    optional    string    query    **Definition**
    Client transmission protocol.
    **Constraints**
    Only one protocol can be selected. IPv4 and IPv6 cannot be configured at the same time.
    **Range**
    - IPv4
    - IPv6
    - If this parameter is not specified, all data is queried by default.
    **Default Value**
    N/A
  --isp
    optional    string    query    **Definition**
    Carrier code.
    **Constraints**
    N/A
    **Range**
    - Separate multiple values with commas (,).
    - Use **all** to represent all options. For details, see the appendix.
    **Default Value**
    N/A
  --province
    optional    string    query    **Definition**
    Province code.
    **Constraints**
    This parameter is valid only when **country** is set to **cn** (China).
    **Range**
    - Separate multiple values with commas (,).
    - Use **all** to represent all options. For details, see the appendix.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ShowDomainLocationStats/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowDomainLocationStats/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "action": "value",
    "country": "value",
    "domain_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "group_by": "value",
    "interval": 1,
    "ip_version": "value",
    "isp": "value",
    "province": "value",
    "start_time": 1,
    "stat_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ShowDomainLocationStats/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  group_by
    string    **Definition**
    Data grouping method.
    **Range**
    - **domain**: by domain name
    - **country**: by country and region
    - **province**: by province
    - **isp**: by carrier
  result
    object    **Definition**
    Data organized using the specified grouping method
    **Range**
    N/A
  result.{*}
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_by": "string",
  "result": {
    "{*}": {}
  }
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
