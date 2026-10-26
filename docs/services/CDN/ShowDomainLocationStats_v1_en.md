# ShowDomainLocationStats

- You can query data within the past 90 days.
- You can query up to 5 metrics each time.
- You can query up to 20 domain names each time.
- The start time and end time must be timestamps in milliseconds and must be exact time points that match the query interval. For example, if the query interval is 5 minutes, the start time and end time must be exact 5-minute intervals, for example, 0 minutes, 5 minutes, 10 minutes, and 15 minutes. If the time points do not match the query interval, the returned data may not be the expected data. If the start time is **2019-01-24 20:15:00** and the query interval is 5 minutes, the statistics in [20:15:00, 20:20:00) are queried.
- Values of **action** include **location_detail** and **location_summary**.
- Unit: byte for traffic-related metrics, bit/s for bandwidth-related metrics, and number of times for request quantity and status code-related metrics. You can query statistics about specific domain names by specific region, carrier, and metrics.
- A single tenant can call this API 15 times per second.

- Service: CDN (CDN)
- API Version: v1
- Request: `GET /v1.0/cdn/statistics/domain-location-stats`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --action
    required    string    query    - Action name. Possible values: **location_summary** and **location_detail**.
    - **location_summary**: querying summary data.
    - **location_detail**: querying data details.
  --domain_name
    required    string    query    Domain name list. Use commas (,) to separate multiple domain names, for example, **www.test1.com,www.test2.com**. **all** indicates that all domain names are queried. If no data is available for a domain name within the query period, no information about the domain name is returned.
  --end_time
    required    integer    query    - End timestamp of the query. This parameter must be specified together with the start timestamp. The query interval is left-closed and right-open.
    - If the value of **interval** is **300**, set this parameter to a multiple of 5 minutes, for example, **1631243700000**, which means 2021-09-10 10:15:00.
    - If the value of **interval** is **3600**, set this parameter to a multiple of 1 hour, for example, **1631325600000**, which means 2021-09-11 10:00:00.
    - If the value of **interval** is **86400**, set this parameter to a multiple of 1 hour, for example, **1631325600000**, which means 2021-09-11 10:00:00.
  --start_time
    required    integer    query    - Start timestamp of the query. This parameter must be specified together with the end timestamp. The query interval is left-closed and right-open.
    - If the value of **interval** is **300**, set this parameter to a multiple of 5 minutes, for example, **1631240100000**, which means 2021-09-10 10:15:00.
    - If the value of **interval** is **3600**, set this parameter to a multiple of 1 hour, for example, **1631239200000**, which means 2021-09-10 10:00:00.
    - If the value of **interval** is **86400**, set this parameter to a multiple of 1 hour, for example, **1631239200000**, which means 2021-09-10 10:00:00.
  --stat_type
    required    string    query    - Network resource consumption statistics:
      - **bw** (bandwidth)
      - **flux** (traffic)
    - Access statistics:
      - **req_num** (total number of requests)
    - HTTP status code statistics (one or more types can be returned):
      - **http_code_2xx** (status codes 2xx)
      - **http_code_3xx** (status codes 3xx)
      - **http_code_4xx** (status codes 4xx)
      - **http_code_5xx** (status codes 5xx)
      - **status_code_2xx** (details of status code 2*xx*)
      - **status_code_3xx** (details of status code 3*xx*)
      - **status_code_4xx** (details of status code 4*xx*)
      - **status_code_5xx** (details of status code 5*xx*)
  --country
    optional    string    query    Country/Region code. Use commas (,) to separate multiple codes. The value **all** indicates all country/region codes.
  --enterprise_project_id
    optional    string    query    Enterprise project that the resource belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --group_by
    optional    string    query    Data grouping mode. Use commas (,) to separate multiple groups. Available data groups are **domain**, **country**, **province**, and **isp**. By default, data is not grouped.
  --interval
    optional    integer    query    Query interval, in seconds. The value can be **300** (5 minutes), **3600** (1 hour), or **86400** (1 day).
  --isp
    optional    string    query    Carrier code. Use commas (,) to separate multiple codes. The value **all** indicates all carrier codes.
  --province
    optional    string    query    Province code. This parameter is valid when **country** is set to **cn** (China). Use commas (,) to separate multiple codes. The value **all** indicates all provinces.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ShowDomainLocationStats/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowDomainLocationStats/v1 --skeleton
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
hcloud CDN ShowDomainLocationStats/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  group_by
    string    Data grouping mode.
  result.{*}
    object    Data organized according to the specified grouping mode.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_by": "domain,isp",
  "result": {
    "www.test.com": {
      "dianxin": {
        "req_num": [
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100,
          100
        ]
      }
    },
    "www.test2.com": {
      "dianxin": {
        "req_num": [
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000,
          1000
        ]
      }
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
